package quality

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"Micro/plugin/logger"
	"cmdb/model"
	"cmdb/model/governance"
	"cmdb/model/resource"
	"cmdb/orm"
)

type Job struct {
	EntryId int
}

func (j Job) Run() {
	validateQuality(j.EntryId)
	cleanResultData()
}

// 数据质量检查
func validateQuality(entryId int) {
	var ml []resource.Model
	var sql = `select m.*,mc.attribute from cmdb_models m,cmdb_model_configs mc 
		where m.id = mc.model_id and m.parent_id != -1 and mc.release = true`
	if err := orm.DB.Raw(sql).Scan(&ml).Error; err != nil {
		return
	}

	// 获取后端校验规则配置
	var vl []model.Validator
	if err := orm.DB.Model(&model.Validator{}).Select("id,name,backend").Find(&vl).Error; err != nil {
		return
	}
	// 校验规则id映射
	var vm = make(map[int]model.Validator)
	for _, v := range vl {
		vm[v.ID] = v
	}

	// 先删除当天已有的检查结果（每天可以执行多次数据完整性检查，只保留当天最后一次结果）
	if err := orm.DB.Delete(&governance.QualityResult{}, "date = CURRENT_DATE").Error; err != nil {
		return
	}

	// 检查
	// TODO: 使用事务插入检查结果
	for _, m := range ml {
		var attr struct {
			FormDesc map[string]struct {
				Label          string
				Required       bool
				Unique         bool
				Validators     []int // 与rules对应
				UniqueMultiple []string
				DataSource     struct {
					Method int
				}
			}
			MultUniques [][]string // 联合唯一
		}
		json.Unmarshal(m.Attribute, &attr)

		for key, desc := range attr.FormDesc {
			var field = make(map[string]string)
			field[key] = desc.Label
			fbyte, _ := json.Marshal(field)

			// 必填
			if desc.Required {
				validateRequired(entryId, m.ID, key, fbyte)
			}

			// 唯一
			if desc.Unique {
				validateUnique(entryId, m.ID, key, fbyte)
			}

			// 校验规则
			for _, vid := range desc.Validators {
				var backend struct {
					Type  string
					Rule  string
					Regex string
				}
				json.Unmarshal(vm[vid].Backend, &backend)
				switch backend.Rule {
				case "unique":
					// 唯一

				}
			}
		}

		// 联合唯一
		if len(attr.MultUniques) > 1 {
			validateMultUnique(entryId, m.ID, attr.MultUniques)
		}
	}

	// 关联关系检查
	validateRelation(entryId)
}

// 必填检查
func validateRequired(entryId, modelId int, key string, field []byte) (err error) {
	var sql = fmt.Sprintf(`select id from cmdb_instances 
		where model_id = %d and (meta->>'%s' is null or meta->>'%s' = '')`, modelId, key, key)
	var rows []struct {
		ID int `json:"id"`
	}
	if err = orm.DB.Raw(sql).Scan(&rows).Error; err != nil {
		return
	}

	for _, row := range rows {
		var ri = governance.QualityResult{
			EntryId:    entryId,
			ModelId:    modelId,
			InstanceId: row.ID,
			Detail:     field,
			Rule:       "必填",
		}
		orm.DB.Create(&ri)
	}

	return nil
}

// 唯一检查
func validateUnique(entryId, modelId int, key string, field []byte) (err error) {
	var sql = fmt.Sprintf(`select array_to_string(array_agg(id), ',') as ids, meta->>'%s' as %s
		from cmdb_instances where model_id = %d group by %s having count(id) > 1`,
		key, key, modelId, key)
	var rows []struct {
		IDs string `json:"ids"`
	}
	if err = orm.DB.Raw(sql).Scan(&rows).Error; err != nil {
		return
	}

	if len(rows) > 0 {
		for _, re := range rows {
			ids := strings.Split(re.IDs, ",")
			for _, id := range ids {
				int, _ := strconv.Atoi(id)
				var ri = governance.QualityResult{
					EntryId:    entryId,
					ModelId:    modelId,
					InstanceId: int,
					Detail:     field,
					Rule:       "唯一",
					Message:    re.IDs,
				}
				orm.DB.Create(&ri)
			}
		}
	}

	return nil
}

// 联合唯一检查
func validateMultUnique(entryId, modelId int, uqKeys [][]string) (err error) {
	var columns []string
	for _, f := range uqKeys {
		columns = append(columns, fmt.Sprintf("meta->>'%s' as %s", f, f))
	}
	fmt.Println("uqKeys", uqKeys)
	/* var sql = fmt.Sprintf(`select array_to_string(array_agg(id), ',') as ids, %s
		from cmdb_instances where model_id = %d group by %s having count(id) > 1`,
		strings.Join(columns, ", "), modelId, strings.Join(uqKeys, ", "))
	var rows []struct {
		IDs string `json:"ids"`
	}
	if err = orm.DB.Raw(sql).Scan(&rows).Error; err != nil {
		return
	}

	if len(rows) > 0 {
		for _, re := range rows {
			ids := strings.Split(re.IDs, ",")
			for _, id := range ids {
				int, _ := strconv.Atoi(id)
				fbyte, _ := json.Marshal(uqFields)
				var ri = governance.QualityResult{
					EntryId:    entryId,
					ModelId:    modelId,
					InstanceId: int,
					Detail:     fbyte,
					Rule:       "联合唯一",
					Message:    re.IDs,
				}
				orm.DB.Create(&ri)
			}
		}
	} */

	return nil
}

// 关联关系检查（避免出现“孤儿资源”）
func validateRelation(entryId int) (err error) {
	// 1.未配置关系，未建立关系
	// 2.重复（1对1，1对多，多对1）

	var ml []resource.ModelRelation
	if err = orm.DB.Where(&resource.ModelRelation{Quality: true}).Find(&ml).Error; err != nil {
		return
	}

	var sids []int
	var tids []int
	for _, m := range ml {
		sids = append(sids, m.Source)
		tids = append(tids, m.Target)
	}

	type row struct {
		ID       int    `json:"id"`
		ModelId  int    `json:"model_id"`
		Relation int    `json:"relation"`
		Mapping  int    `json:"mapping"`
		Sum      int    `json:"sum"`
		IDs      string `json:"ids"`
	}

	// source
	go func() {
		var sql = `select i.id, i.model_id, mr.id as relation, mr.mapping,
			sum(case when ir.source is null then 0 else 1 end), array_to_string(array_agg(ir.target), ',') as ids
			from cmdb_instances i 
			left join cmdb_model_relations mr on i.model_id = mr.source
			left join cmdb_instance_relations ir on mr.id = ir.relation and i.id = ir.source
			where i.model_id in (?)
			group by i.id,i.model_id,mr.id,mr.mapping order by model_id`
		var sl []row
		if err = orm.DB.Raw(sql, sids).Scan(&sl).Error; err != nil {
			return
		}

		for _, s := range sl {
			var rule string
			if s.Sum == 0 {
				rule = "未建立关系"
			} else if s.Sum > 1 {
				switch s.Mapping {
				case 1, 3:
					rule = "关系重复"
				}
			}

			if rule != "" {
				detail := map[string]int{"relation": s.Relation}
				b, _ := json.Marshal(detail)
				var ri = governance.QualityResult{
					EntryId:    entryId,
					ModelId:    s.ModelId,
					InstanceId: s.ID,
					Detail:     b,
					Rule:       rule,
					Message:    s.IDs,
				}
				orm.DB.Create(&ri)
			}
		}
	}()

	// target
	go func() {
		var sql = `select i.id, i.model_id, mr.id as relation, mr.mapping,
		sum(case when ir.target is null then 0 else 1 end), array_to_string(array_agg(ir.source), ',') as ids
		from cmdb_instances i 
		left join cmdb_model_relations mr on i.model_id = mr.target 
		left join cmdb_instance_relations ir on mr.id = ir.relation and i.id = ir.target
		where i.model_id in (?)
		group by i.id,i.model_id,mr.id,mr.mapping order by i.model_id`
		var tl []row
		if err = orm.DB.Raw(sql, tids).Scan(&tl).Error; err != nil {
			return
		}

		for _, t := range tl {
			var rule string
			if t.Sum == 0 {
				rule = "未建立关系"
			} else if t.Sum > 1 {
				switch t.Mapping {
				case 1, 2:
					rule = "关系重复"
				}
			}

			if rule != "" {
				detail := map[string]int{"relation": t.Relation}
				b, _ := json.Marshal(detail)
				var ri = governance.QualityResult{
					EntryId:    entryId,
					ModelId:    t.ModelId,
					InstanceId: t.ID,
					Detail:     b,
					Rule:       rule,
					Message:    t.IDs,
				}
				orm.DB.Create(&ri)
			}
		}
	}()

	return
}

// 历史数据清理
func cleanResultData() {
	var m governance.QualitySetting
	if err := orm.DB.First(&m).Error; err != nil {
		logger.Error("获取数据质量配置出错：" + err.Error())
		return
	}

	// 清理数据
	sql := "delete from cmdb_quality_results where date <= ?"
	cleanTime := time.Now().AddDate(0, 0, -m.Retention)
	if err := orm.DB.Exec(sql, cleanTime).Error; err != nil {
		logger.Error("清理数据质量历史数据出错：" + err.Error())
	}
}