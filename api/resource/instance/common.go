package instance

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"reflect"
	"strconv"
	"strings"

	"Micro/plugin/errno"
	"Micro/plugin/logger"
	"Micro/v"
	"cmdb/model"
	"cmdb/model/resource"
	"cmdb/orm"

	"github.com/gin-gonic/gin"
)

type attribute struct {
	FormDesc map[string]struct {
		Field string `json:"field"`
		Label string `json:"label"`
	} `json:"formDesc"`
}

type mapping struct {
	Key   string `json:"key"`
	Field string `json:"field"`
	Label string `json:"label"`
}

// 校验字段数据唯一性
// true：表示唯一
// false：表示不唯一
func ValidateUniqueValue(c *gin.Context) {
	type body struct {
		ModelId int         `json:"model_id" binding:"required"`
		Field   string      `json:"field" binding:"required"`
		Value   interface{} `json:"value"`
	}

	var b body
	if err := c.Bind(&b); err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	var isUnique = true

	// 统计数量，忽略数据库错误
	var where string
	switch vv := b.Value.(type) {
	case []interface{}:
		// 数组类型值处理
		var vvl []string
		for _, v := range vv {
			vvl = append(vvl, fmt.Sprintf("\"%s\"", v))
		}
		where = fmt.Sprintf("model_id = %d and (meta->>'%s')::jsonb = '[%v]'::jsonb", b.ModelId, b.Field, strings.Join(vvl, ","))
	default:
		where = fmt.Sprintf("model_id = %d and meta->>'%s' = '%v'", b.ModelId, b.Field, vv)
	}
	var cnt int
	orm.DB.Model(&resource.Instance{}).Where(where).Count(&cnt)
	if cnt > 0 {
		isUnique = false
	}

	var res = struct {
		Code    int    `json:"code"`
		Data    bool   `json:"data"`
		Message string `json:"message"`
	}{
		Code:    20000,
		Data:    isUnique,
		Message: "OK",
	}

	c.JSON(http.StatusOK, res)
}

// 通过model id获取模型信息
func GetModelInfoById(modelId int, format string) (modelKey string, modelKV map[string]map[string]mapping, modelConfig resource.Model, err error) {
	var m resource.Model
	if err = orm.DB.Where(&resource.Model{ID: modelId}).First(&m).Error; err != nil {
		return
	}
	var mc resource.ModelConfig
	if err = orm.DB.Where(&resource.ModelConfig{ModelId: m.ID, Release: true}).First(&mc).Error; err != nil {
		return
	}
	m.Attribute = mc.Attribute
	m.Label = mc.Label
	m.Filters = mc.Filters
	m.Sources = mc.Sources
	m.Collectors = mc.Collectors

	modelKey = m.Key
	modelKV = make(map[string]map[string]mapping)
	modelKV[modelKey] = make(map[string]mapping)
	modelConfig = m

	var attr attribute
	json.Unmarshal(m.Attribute, &attr)
	if format == "key" {
		for k, v := range attr.FormDesc {
			modelKV[modelKey][k] = mapping{
				Field: v.Field,
				Label: v.Label,
			}
		}
	} else {
		for k, v := range attr.FormDesc {
			modelKV[modelKey][v.Field] = mapping{
				Key:   k,
				Label: v.Label,
			}
		}
	}

	return
}

// 通过model key获取模型信息
func GetModelInfoByKey(modelKey, format string) (modelId int, modelKV map[string]map[string]mapping, modelConfig resource.Model, err error) {
	var m resource.Model
	if err = orm.DB.Where(&resource.Model{Key: modelKey}).First(&m).Error; err != nil {
		return
	}
	var mc resource.ModelConfig
	if err = orm.DB.Where(&resource.ModelConfig{ModelId: m.ID, Release: true}).First(&mc).Error; err != nil {
		return
	}
	m.Attribute = mc.Attribute
	m.Label = mc.Label
	m.Filters = mc.Filters
	m.Sources = mc.Sources
	m.Collectors = mc.Collectors

	modelId = m.ID
	modelKV = make(map[string]map[string]mapping)
	modelKV[modelKey] = make(map[string]mapping)
	modelConfig = m

	var attr attribute
	json.Unmarshal(m.Attribute, &attr)
	if format == "key" {
		for k, v := range attr.FormDesc {
			modelKV[modelKey][k] = mapping{
				Field: v.Field,
				Label: v.Label,
			}
		}
	} else {
		for k, v := range attr.FormDesc {
			modelKV[modelKey][v.Field] = mapping{
				Key:   k,
				Label: v.Label,
			}
		}
	}

	return
}

// 获取资源模型key、field、label三者之间对应关系
func GetModelKV(m resource.Model, format string) (modelKV map[string]map[string]mapping) {
	modelKV = make(map[string]map[string]mapping)
	modelKV[m.Key] = make(map[string]mapping)

	var attr attribute
	json.Unmarshal(m.Attribute, &attr)
	if format == "key" {
		for k, v := range attr.FormDesc {
			modelKV[m.Key][k] = mapping{
				Field: v.Field,
				Label: v.Label,
			}
		}
	} else {
		for k, v := range attr.FormDesc {
			modelKV[m.Key][v.Field] = mapping{
				Key:   k,
				Label: v.Label,
			}
		}
	}

	return
}

// 获取“高级筛选”字段所有的值
func GetFieldsValues(c *gin.Context) {
	modelId, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		errno.Abort(v.ErrValidation, err, c)
		return
	}

	_, _, m, err := GetModelInfoById(modelId, "key")
	if err != nil {
		errno.Abort(v.ErrDatabase, errors.New("获取高级筛选字段失败："+err.Error()), c)
		return
	}
	m.SetMapping()

	var keys []string
	var limit int = 20
	key := c.DefaultQuery("key", "")
	if key == "" {
		// 高级筛选
		json.Unmarshal(m.Filters, &keys)
	} else {
		keys = strings.Split(key, ",")
		limit = -1
	}

	var items []interface{}
	for _, key := range keys {
		var rows []struct {
			Value interface{} `json:"value"`
		}
		if err := orm.DB.Model(&resource.Instance{}).Select("distinct meta->>? as value", key).
			Where("model_id = ? and meta->>? is not null and meta->>? != ''", modelId, key, key).Limit(limit).Scan(&rows).Error; err != nil {
			errno.Abort(v.ErrDatabase, err, c)
			continue
		}
		var values = make([]interface{}, 0)
		for _, row := range rows {
			values = append(values, row.Value)
		}

		// 字段名称Label
		label, _ := m.Mapping["k2l"][key]

		var item = struct {
			Key     string        `json:"key"`
			Label   string        `json:"label"`
			Values  []interface{} `json:"values"`
			Checked []string      `json:"checked"`
		}{
			Key:     key,
			Label:   label,
			Values:  values,
			Checked: []string{},
		}

		items = append(items, item)
	}

	var res = struct {
		Code    int         `json:"code"`
		Data    interface{} `json:"data"`
		Message string      `json:"message"`
	}{
		Code: 20000,
		Data: struct {
			Items interface{} `json:"items"`
		}{
			Items: items,
		},
		Message: "OK",
	}

	c.JSON(http.StatusOK, res)
}

// 处理url fields参数
func HandleFields(modelKey, fields string) (modelKeys []string, modelFields map[string][]string) {
	modelFields = make(map[string][]string)
	fieldList := strings.Split(fields, ";")
	for _, field := range fieldList {
		mfk := strings.Split(field, ".")
		fieldModel := mfk[0]
		fieldKey := mfk[1]
		if _, ok := modelFields[fieldModel]; !ok && fieldModel != modelKey {
			modelKeys = append(modelKeys, fieldModel)
		}
		if fieldKey == "*" {
			modelFields[fieldModel] = []string{}
		} else {
			if _, ok := modelFields[fieldModel]; !ok {
				modelFields[fieldModel] = []string{fieldKey}
			} else {
				modelFields[fieldModel] = append(modelFields[fieldModel], fieldKey)
			}
		}
	}

	return
}

// 获取关联实例ID列表(trace)和模型信息
func GetRelationInfo(modelId int, modelKeys []string, modelKV map[string]map[string]mapping) (trace []int,
	relModelIds []int, relModelIdKey map[int]string, relModelAttr map[string]resource.Model, err error) {
	// 获取关联模型ID列表
	var ml []resource.Model
	var sql = `select m.*,mc.attribute,mc.label,mc.filters,mc.sources,mc.collectors 
		from cmdb_models m,cmdb_model_configs mc 
		where m.id = mc.model_id and m.key in (?) and mc.release = true`
	if err = orm.DB.Raw(sql, modelKeys).Scan(&ml).Error; err != nil {
		err = errors.New("获取关联资源模型失败：" + err.Error())
		return
	}

	relModelIdKey = make(map[int]string)
	relModelAttr = make(map[string]resource.Model)
	for _, m := range ml {
		relModelIds = append(relModelIds, m.ID)
		relModelIdKey[m.ID] = m.Key
		m.SetMapping()
		relModelAttr[m.Key] = m

		var attr attribute
		json.Unmarshal(m.Attribute, &attr)
		for k, v := range attr.FormDesc {
			if _, ok := modelKV[m.Key]; !ok {
				modelKV[m.Key] = make(map[string]mapping)
			}
			modelKV[m.Key][k] = mapping{
				Field: v.Field,
				Label: v.Label,
			}
		}
	}

	// 获取关联资源模型ID列表
	var rows []struct {
		ID int `json:"id"`
	}
	sql = `select distinct unnest(trace) as id from (with recursive 
		targetstream as
		(
				select 1 as lvl, r.source, r.target, array[]::int[] || r.source || r.target as trace 
						from cmdb_model_relations r 
				where r.source = ?
				union all
				select ts.lvl +1, r.source, r.target, ts.trace || r.target
						from cmdb_model_relations r , targetstream ts 
				where r.source = ts.target
						and not r.target = any(ts.trace)
		),
		sourcestream as
		(
				select 1 as lvl, r.source, r.target, array[]::int[] || r.source || r.target as trace 
						from cmdb_model_relations r 
				where r.target = ?
				union all
				select ss.lvl +1, r.source, r.target, r.source || ss.trace 
						from cmdb_model_relations r , sourcestream ss 
				where r.target = ss.source
						and not r.source = any(ss.trace)
		)
		select ss.lvl, ss.trace from sourcestream ss
		where ss.trace @> array[?]::int[]
				union all
		select ts.lvl, ts.trace from targetstream ts
		where ts.trace @> array[?]::int[]
		) t`
	allModelIds := append(relModelIds, modelId)
	if err = orm.DB.Raw(sql, modelId, modelId, allModelIds, allModelIds).Scan(&rows).Error; err != nil {
		if err.Error() == "record not found" {
			err = nil
		} else {
			err = errors.New("获取关联模型ID列表失败：" + err.Error())
		}
	} else {
		for _, row := range rows {
			trace = append(trace, row.ID)
		}
	}

	return
}

// 获取实例信息（指定fields情况下）
func GetInstanceWithFields(data map[string]interface{}, modelKey string, modelFields map[string][]string, trace []int, relModelIds []int,
	relModelIdKey map[int]string, relModelAttr map[string]resource.Model, format string) (instance map[string]interface{}, err error) {
	// 当前实例数据处理：判断是否只需要fields指定字段值
	instance = make(map[string]interface{})
	if fields, ok := modelFields[modelKey]; ok && len(fields) > 0 {
		instance["id"] = data["id"]
		for _, field := range fields {
			instance[field] = data[field]
		}
	} else {
		instance = data
	}

	var rels []struct {
		Source  int `json:"source"`  // 源实例ID
		Target  int `json:"target"`  // 目标实例ID
		Msource int `json:"msource"` // 源模型ID
		Mtarget int `json:"mtarget"` // 目标模型ID
	}
	var sql = `with recursive 
	targetstream as
	(
			select 1 as lvl, r.source, r.target, m.source as msource, m.target as mtarget,
				array[]::int[] || r.source || r.target as trace, array[]::int[] || m.source || m.target as mtrace 
					from cmdb_instance_relations r, cmdb_model_relations m
			where r.relation = m.id and r.source = ?
			union all
			select ts.lvl +1, r.source, r.target, m.source as msource, m.target as mtarget, ts.trace || r.target, ts.mtrace || m.target
					from cmdb_instance_relations r, cmdb_model_relations m , targetstream ts 
			where r.relation = m.id and r.source = ts.target
					and not r.target = any(ts.trace)
					and m.target = any(array[?]::int[])
	),
	sourcestream as
	(
			select 1 as lvl, r.source, r.target, m.source as msource, m.target as mtarget,
				array[]::int[] || r.source || r.target as trace, array[]::int[] || m.source || m.target as mtrace 
					from cmdb_instance_relations r, cmdb_model_relations m
			where r.relation = m.id and r.target = ?
			union all
			select ss.lvl +1, r.source, r.target, m.source as msource, m.target as mtarget, r.source || ss.trace, m.source || ss.mtrace
					from cmdb_instance_relations r, cmdb_model_relations m , sourcestream ss 
			where r.relation = m.id and r.target = ss.source
					and not r.source = any(ss.trace)
					and m.source = any(array[?]::int[])
	)
	select ss.* from sourcestream ss 
			union all
	select ts.* from targetstream ts`
	if err = orm.DB.Raw(sql, data["id"], trace, data["id"], trace).Scan(&rels).Error; err != nil {
		if err.Error() == "record not found" {
			err = nil
		} else {
			err = errors.New("获取关联资源实例列表失败：" + err.Error())
			return
		}
	}

	if len(rels) > 0 {
		var instanceIds = make(map[int][]int)
		var idExists = make(map[int]bool)
		for _, rel := range rels {
			if indexOf(relModelIds, rel.Msource) > -1 {
				if _, found := idExists[rel.Source]; found {
					continue
				}
				if _, ok := instanceIds[rel.Msource]; !ok {
					instanceIds[rel.Msource] = []int{rel.Source}
				} else {
					instanceIds[rel.Msource] = append(instanceIds[rel.Msource], rel.Source)
				}
				idExists[rel.Source] = true
			} else if indexOf(relModelIds, rel.Mtarget) > -1 {
				if _, found := idExists[rel.Target]; found {
					continue
				}
				if _, ok := instanceIds[rel.Mtarget]; !ok {
					instanceIds[rel.Mtarget] = []int{rel.Target}
				} else {
					instanceIds[rel.Mtarget] = append(instanceIds[rel.Mtarget], rel.Target)
				}
				idExists[rel.Target] = true
			}
		}

		for mid, ids := range instanceIds {
			// 获取关联资源实例信息
			var insl []resource.Instance
			if err = orm.DB.Where("id in (?)", ids).Find(&insl).Error; err != nil && err.Error() != "record not found" {
				logger.Error("获取关联资源实例数据失败：" + err.Error())
				continue
			}

			mkey := relModelIdKey[mid]
			items := make([]interface{}, 0)
			for _, ins := range insl {
				ins.FormatMeta(orm.DB, format, relModelAttr[mkey])
				var item = make(map[string]interface{})
				if fields, ok := modelFields[mkey]; ok && len(fields) > 0 {
					// 基础字段
					item["id"] = ins.Data["id"]
					item["__label__"] = ins.Data["__label__"]
					item["model_id"] = ins.Data["model_id"]
					item["model_key"] = ins.Data["model_key"]
					item["model_name"] = ins.Data["model_name"]
					// 需返回的fields字段
					if format == "key" {
						for _, field := range fields {
							item[field] = ins.Data[field]
						}
					} else {
						for _, field := range fields {
							fd := relModelAttr[mkey].Mapping["k2f"][field]
							item[fd] = ins.Data[fd]
						}
					}
				} else {
					item = ins.Data
				}
				items = append(items, item)
			}
			instance[mkey] = items
		}
	} else {
		// 赋默认值
		for _, key := range relModelIdKey {
			instance[key] = []interface{}{}
		}
	}

	return
}

// 获取实例公共基础属性：所属区域、所属环境
func GetIpPublicInfo(instanceId int, data map[string]interface{}, ipKeys []string) (infos []map[string]interface{}, err error) {
	if len(ipKeys) > 0 {
		// 当前资源具有IP地址属性
		var ips []string
		for _, key := range ipKeys {
			value := data[key]
			if value == nil || value == "" {
				continue
			}
			switch reflect.TypeOf(value).Kind() {
			case reflect.Slice:
				for _, ip := range value.([]interface{}) {
					ips = append(ips, fmt.Sprintf("%v", ip))
				}
			default:
				ips = append(ips, fmt.Sprintf("%v", value))
			}
		}
		if len(ips) == 0 {
			err = errors.New("实例IP列表为空")
			return
		}

		var ml []model.NetCidr
		var sql = `select distinct c.area, c.env from cmdb_net_cidrs c, cmdb_net_subnets s, 
			cmdb_net_ips i where c.id = s.cidr_id and s.id = i.subnet_id and i.address in (?)`
		if err = orm.DB.Raw(sql, ips).Find(&ml).Error; err != nil {
			return
		}

		for _, m := range ml {
			infos = append(infos, map[string]interface{}{
				"area": m.Area,
				"env":  m.Env,
			})
		}
	} else {
		// 当前资源没有IP地址属性，通过公共属性定义的模型按顺序获取
		var p resource.Public
		if err = orm.DB.Select("source").Where("source->>'type' = 'ip'").First(&p).Error; err != nil {
			return
		}
		var source struct {
			Type     string `json:"type"`
			ModelIds []int  `json:"modelIds"`
		}
		json.Unmarshal(p.Source, &source)
		infos, err = getPublicInfoByRelation(instanceId, source.ModelIds)
	}

	return
}

// 通过关联资源获取实例公共属性
func getPublicInfoByRelation(instanceId int, relModelIds []int) (infos []map[string]interface{}, err error) {
	// 获取关联模型ID列表
	var ml []resource.Model
	if err = orm.DB.Where("id in (?)", relModelIds).Find(&ml).Error; err != nil {
		err = errors.New("获取关联资源模型失败：" + err.Error())
		return
	}

	modelIpKeys := make(map[int][]string)
	for _, m := range ml {
		var attr struct {
			FormDesc map[string]struct {
				Name string `json:"name"`
			} `json:"formDesc"`
		}
		json.Unmarshal(m.Attribute, &attr)
		for k, v := range attr.FormDesc {
			if v.Name == "IP地址" {
				if _, ok := modelIpKeys[m.ID]; !ok {
					modelIpKeys[m.ID] = []string{k}
				} else {
					modelIpKeys[m.ID] = append(modelIpKeys[m.ID], k)
				}
			}
		}
	}

	// 获取关联资源模型ID列表
	var rels []struct {
		Source  int `json:"source"`  // 源实例ID
		Target  int `json:"target"`  // 目标实例ID
		Msource int `json:"msource"` // 源模型ID
		Mtarget int `json:"mtarget"` // 目标模型ID
	}
	var sql = `with recursive 
		targetstream as
		(
				select 1 as lvl, r.source, r.target, m.source as msource, m.target as mtarget,
					array[]::int[] || r.source || r.target as trace, array[]::int[] || m.source || m.target as mtrace 
						from cmdb_instance_relations r, cmdb_model_relations m
				where r.relation = m.id and r.source = ?
				union all
				select ts.lvl +1, r.source, r.target, m.source as msource, m.target as mtarget, ts.trace || r.target, ts.mtrace || m.target
						from cmdb_instance_relations r, cmdb_model_relations m , targetstream ts 
				where r.relation = m.id and r.source = ts.target
						and not r.target = any(ts.trace)
						and m.target = any(array[?]::int[])
		),
		sourcestream as
		(
				select 1 as lvl, r.source, r.target, m.source as msource, m.target as mtarget,
					array[]::int[] || r.source || r.target as trace, array[]::int[] || m.source || m.target as mtrace 
						from cmdb_instance_relations r, cmdb_model_relations m
				where r.relation = m.id and r.target = ?
				union all
				select ss.lvl +1, r.source, r.target, m.source as msource, m.target as mtarget, r.source || ss.trace, m.source || ss.mtrace
						from cmdb_instance_relations r, cmdb_model_relations m , sourcestream ss 
				where r.relation = m.id and r.target = ss.source
						and not r.source = any(ss.trace)
						and m.source = any(array[?]::int[])
		)
		select ss.* from sourcestream ss 
				union all
		select ts.* from targetstream ts`
	if err = orm.DB.Raw(sql, instanceId, relModelIds, instanceId, relModelIds).Scan(&rels).Error; err != nil {
		if err.Error() == "record not found" {
			err = nil
		} else {
			err = errors.New("获取关联模型ID列表失败：" + err.Error())
		}
	} else {
		for _, rel := range rels {
			var relModelId int
			var relInstanceId int
			if indexOf(relModelIds, rel.Msource) > -1 {
				relModelId = rel.Msource
				relInstanceId = rel.Source
			} else if indexOf(relModelIds, rel.Mtarget) > -1 {
				relModelId = rel.Mtarget
				relInstanceId = rel.Target
			}

			if relInstanceId > 0 {
				// 获取实例数据
				var ri resource.Instance
				if err := orm.DB.Where(&resource.Instance{ID: relInstanceId}).First(&ri).Error; err != nil {
					continue
				}
				var meta map[string]interface{}
				json.Unmarshal(ri.Meta, &meta)
				infos, err = GetIpPublicInfo(relInstanceId, meta, modelIpKeys[relModelId])
				if len(infos) > 0 {
					break
				}
			}
		}
	}

	return
}

// 获取模型IP字段key列表
func getIPKeys(m resource.Model) (keys []string, err error) {
	var attr struct {
		FormDesc map[string]struct {
			Name string `json:"name"`
		} `json:"formDesc"`
	}
	if err = json.Unmarshal(m.Attribute, &attr); err != nil {
		return
	}

	for k, v := range attr.FormDesc {
		if v.Name == "IP地址" {
			keys = append(keys, k)
		}
	}

	return
}

// 获取网段对应的适用资源
func judgeModelInCidr(modelId int, ips []string) (inCidr bool, errIPs []string, err error) {
	var ml []model.NetCidr
	if err = orm.DB.Where("? = ANY(model_ids)", modelId).Find(&ml).Error; err != nil {
		return
	}

	if len(ml) > 0 {
		inCidr = true

		var modelIds []int
		for _, m := range ml {
			modelIds = append(modelIds, m.ID)
		}
		var rows []struct {
			Address string `json:"address"`
		}
		var sql = `select i.address from cmdb_net_ips i, cmdb_net_subnets s 
			where i.subnet_id = s.id and i.address in (?) and s.cidr_id not in (?)`
		if err = orm.DB.Raw(sql, ips, modelIds).Scan(&rows).Error; err != nil {
			return
		}
		if len(rows) > 0 {
			for _, row := range rows {
				errIPs = append(errIPs, row.Address)
			}
		}
	}

	return
}

// 获取已使用IP地址
func getUsedIps(ips []string) (usedIPs []string, err error) {
	var ml []model.NetIp
	if err = orm.DB.Where("address in (?)", ips).Where(&model.NetIp{State: "used"}).Find(&ml).Error; err != nil {
		return
	}

	if len(ml) > 0 {
		for _, m := range ml {
			usedIPs = append(usedIPs, m.Address)
		}
	}

	return
}

// IP地址格式化：字符串或空值转化为数组
func formatIpValue(data map[string]interface{}, ipKeys []string) (ips []string) {
	for _, key := range ipKeys {
		if value, ok := data[key]; ok {
			if value == nil {
				data[key] = []interface{}{}
			} else {
				switch vv := value.(type) {
				case string:
					if vv == "" || vv == "null" || vv == "nil" {
						data[key] = []interface{}{}
					} else {
						data[key] = []interface{}{vv}
						ips = append(ips, vv)
					}
				case []interface{}:
					for _, v := range vv {
						if v == nil || v == "" {
							continue
						}
						ips = append(ips, v.(string))
					}
				}
			}
		} else {
			data[key] = []interface{}{}
		}
	}

	return
}

func indexOf(arr interface{}, item interface{}) (index int) {
	index = -1
	switch vv := arr.(type) {
	case []int:
		for i, v := range vv {
			if v == item {
				index = i
			}
		}
	case []string:
		for i, v := range vv {
			if v == item {
				index = i
			}
		}
	}

	return
}
