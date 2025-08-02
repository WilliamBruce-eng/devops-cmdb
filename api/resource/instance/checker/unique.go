package checker

import (
	"Micro/plugin/logger"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"cmdb/model/resource"
	"cmdb/orm"
)

// 单字段唯一校验
func (c *Config) validateUnique(data map[string]interface{}) (ids, invalids []string, err error) {
	// 当instanceId不为0时，说明是更新操作
	var updateWhere string
	if c.InstanceId > 0 {
		updateWhere = fmt.Sprintf("id <> %d", c.InstanceId)
	}

	for _, key := range c.Uniques {
		var where string
		// 判断属性值类型
		switch vv := data[key].(type) {
		case []interface{}:
			// 数组类型值处理
			var vvl []string
			for _, v := range vv {
				vvl = append(vvl, fmt.Sprintf("\"%s\"", v))
			}
			where = fmt.Sprintf("model_id = %d and (meta->>'%s')::jsonb = '[%v]'::jsonb", c.ModelId, key, strings.Join(vvl, ","))
		default:
			where = fmt.Sprintf("model_id = %d and meta->>'%s' = '%v'", c.ModelId, key, vv)
		}
		var ml []resource.Instance
		if err = orm.DB.Select("id").Where(updateWhere).Where(where).Find(&ml).Error; err != nil {
			invalids = append(invalids, fmt.Sprintf("唯一字段“%s(%s)”校验时出错：%s", c.K2L[key], key, err.Error()))
		} else if len(ml) > 0 {
			for _, m := range ml {
				ids = append(ids, strconv.Itoa(m.ID))
			}
			invalids = append(invalids, fmt.Sprintf("唯一字段“%s(%s)”当前值“%v”已存在，实例ID为%s", c.K2L[key], key, data[key], strings.Join(ids, ",")))
		}
	}

	return
}

// 联合唯一校验
// 区分单一资源和跨资源
func (c *Config) validateMultUnique(data map[string]interface{}) (ids, invalids []string, err error) {
	var itselfKeys []string
	var relationKeys []string
	var relationId int
	var relationType string // source|target
	for _, keys := range c.Attr.MultUniques {
		if keys[0] == "itself" {
			// 当前资源
			itselfKeys = append(itselfKeys, keys[1])
		} else {
			// 关联资源
			arr := strings.Split(keys[0], ":") // relationId:relationModelId:relationType
			if len(arr) != 3 {
				err = errors.New("联合唯一配置错误")
				return
			}
			relationId, _ = strconv.Atoi(arr[0])
			relationType = arr[2]
			relationKeys = append(relationKeys, keys[1])
		}
	}

	if len(itselfKeys) == 0 {
		err = errors.New("未包含当前资源属性")
		return
	}

	if len(relationKeys) > 0 {
		//【跨资源联合唯一】
		// fix: 跳过关联实例为空的情况
		if c.RelationInstanceId < 1 {
			return
		}
		// 1.获取关联资源数据
		var m resource.Instance
		if err = orm.DB.Where(&resource.Instance{ID: c.RelationInstanceId}).Find(&m).Error; err != nil {
			err = errors.New(fmt.Sprintf("获取关联资源（id:%d）数据失败【%s】", c.RelationInstanceId, err.Error()))
			return
		}
		var meta map[string]interface{}
		json.Unmarshal(m.Meta, &meta)

		// 2.拼接SQL
		// var wheres = []string{"t1.model_id = %d", "t2.model_id = %d"}
		var wheres = []string{"t2.id = %d"}
		var valueList = []interface{}{relationId, c.RelationInstanceId}

		for _, key := range itselfKeys {
			// 判断属性值类型，对数组类型特殊处理
			switch vv := data[key].(type) {
			case []interface{}:
				var vvl []string
				for _, v := range vv {
					vvl = append(vvl, fmt.Sprintf("\"%s\"", v))
				}
				wheres = append(wheres, "(t1.meta->>'%s')::jsonb = '[%v]'::jsonb")
				valueList = append(valueList, key, strings.Join(vvl, ","))
			case []string:
				var vvl []string
				for _, v := range vv {
					vvl = append(vvl, fmt.Sprintf("\"%s\"", v))
				}
				wheres = append(wheres, "(t1.meta->>'%s')::jsonb = '[%v]'::jsonb")
				valueList = append(valueList, key, strings.Join(vvl, ","))
			default:
				wheres = append(wheres, "t1.meta->>'%s' = '%v'")
				valueList = append(valueList, key, vv)
			}
		}

		// 以下注释代码待删除 @2021-11-24
		// 直接通过RelationInstanceId筛选，而不再需要通过key=value匹配
		/* for _, key := range relationKeys {
			// 判断属性值类型，对数组类型特殊处理
			switch vv := meta[key].(type) {
			case []interface{}:
				var vvl []string
				for _, v := range vv {
					vvl = append(vvl, fmt.Sprintf("\"%s\"", v))
				}
				wheres = append(wheres, "(t2.meta->>'%s')::jsonb = '[%v]'::jsonb")
				valueList = append(valueList, key, strings.Join(vvl, ","))
			case []string:
				var vvl []string
				for _, v := range vv {
					vvl = append(vvl, fmt.Sprintf("\"%s\"", v))
				}
				wheres = append(wheres, "(t2.meta->>'%s')::jsonb = '[%v]'::jsonb")
				valueList = append(valueList, key, strings.Join(vvl, ","))
			default:
				wheres = append(wheres, "t2.meta->>'%s' = '%v'")
				valueList = append(valueList, key, vv)
			}
		} */

		var ml []resource.Instance
		var sql string
		if relationType == "source" {
			sql = fmt.Sprintf(`select t1.id from cmdb_instances t1,cmdb_instance_relations r,cmdb_instances t2 
				where r.relation = %d and t1.id = r.source and r.target = t2.id and `+strings.Join(wheres, " and "), valueList...)
		} else {
			sql = fmt.Sprintf(`select t1.id from cmdb_instances t1,cmdb_instance_relations r,cmdb_instances t2 
				where r.relation = %d and t1.id = r.target and r.source = t2.id and `+strings.Join(wheres, " and "), valueList...)
		}
		if err = orm.DB.Raw(sql).Find(&ml).Error; err != nil {
			invalids = append(invalids, fmt.Sprintf("联合唯一校验时出错：%s", err.Error()))
			logger.Error(fmt.Sprintf("联合唯一校验时出错：%s", err.Error()))
		} else if len(ml) > 0 {
			for _, m := range ml {
				ids = append(ids, strconv.Itoa(m.ID))
			}
			invalids = append(invalids, fmt.Sprintf("联合唯一冲突，实例ID为%s", strings.Join(ids, ",")))
			logger.Error(fmt.Sprintf("联合唯一冲突，实例ID为%s", strings.Join(ids, ",")))
		}

	} else {
		//【当前资源联合唯一】
		var labels []string
		var values []interface{}
		var wheres []string

		for _, key := range itselfKeys {
			labels = append(labels, c.K2L[key])
			values = append(values, data[key])
			// 判断属性值类型，对数组类型特殊处理
			switch vv := data[key].(type) {
			case []interface{}:
				var vvl []string
				for _, v := range vv {
					vvl = append(vvl, fmt.Sprintf("\"%s\"", v))
				}
				wheres = append(wheres, fmt.Sprintf("(meta->>'%s')::jsonb = '[%v]'::jsonb", key, strings.Join(vvl, ",")))
			case []string:
				var vvl []string
				for _, v := range vv {
					vvl = append(vvl, fmt.Sprintf("\"%s\"", v))
				}
				wheres = append(wheres, fmt.Sprintf("(meta->>'%s')::jsonb = '[%v]'::jsonb", key, strings.Join(vvl, ",")))
			default:
				wheres = append(wheres, fmt.Sprintf("meta->>'%s' = '%v'", key, vv))
			}
		}

		if len(wheres) > 0 {
			// 当instanceId不为0时，说明是更新操作
			var updateWhere string
			if c.InstanceId > 0 {
				updateWhere = fmt.Sprintf("id <> %d", c.InstanceId)
			}
			var ml []resource.Instance
			var where = fmt.Sprintf("model_id = %d and "+strings.Join(wheres, " and "), c.ModelId)
			if err = orm.DB.Select("id").Where(updateWhere).Where(where).Find(&ml).Error; err != nil {
				invalids = append(invalids, fmt.Sprintf("联合唯一“%s”校验时出错：%s", spliceLabelValue(labels, values), err.Error()))
				logger.Error(fmt.Sprintf("联合唯一“%s”校验时出错：%s", spliceLabelValue(labels, values), err.Error()))
			} else if len(ml) > 0 {
				for _, m := range ml {
					ids = append(ids, strconv.Itoa(m.ID))
				}
				invalids = append(invalids, fmt.Sprintf("联合唯一“%s”当前值“%v”已存在，实例ID为%s", spliceLabelValue(labels, values), values, strings.Join(ids, ",")))
				logger.Error(fmt.Sprintf("联合唯一“%s”当前值“%v”已存在，实例ID为%s", spliceLabelValue(labels, values), values, strings.Join(ids, ",")))
			}
		}
	}

	return
}

// 拼接labels和values
func spliceLabelValue(labels []string, values []interface{}) string {
	var lvs []string
	for index, label := range labels {
		lvs = append(lvs, fmt.Sprintf("%s(%v)", label, values[index]))
	}

	return strings.Join(lvs, "&")
}
