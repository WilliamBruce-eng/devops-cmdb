package compare

import (
	"bytes"
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"sync"

	"Micro/plugin/logger"
	"cmdb/api/resource/instance/checker"
	"cmdb/model/governance"
	"cmdb/model/resource"
	"cmdb/orm"

	"github.com/gin-gonic/gin"
)

type CompareInstance struct {
	InstancesData sync.Map // 已存在的实例数据：map[int]map[string]interface{} - instanceId:{key:value}
	IpKeys        sync.Map // IP地址对应的Key：map[int][]string - modelId:[]key
	Defaults      sync.Map // 默认值：map[int]map[string]interface{} - modelId:{key:value}
	StatsData     sync.Map // 比对结果统计：map[strin]int - map[modelId:mode]:count
}

// 比对后差异数据
type ComparedData struct {
	Key         string      `json:"key"`          // 属性Key
	Old         interface{} `json:"old"`          // 原值
	New         interface{} `json:"new"`          // 采集值
	AutoMediate bool        `json:"auto_mediate"` // 自动调和
	IsDefault   bool        `json:"is_default"`   // 值为默认值
	Mode        string      `json:"mode"`         // 调和方式：old，new
}

// 定时比对任务
func cronCompare() {

}

// 手动执行比对任务
func ManualCompare(c *gin.Context) {
	var res = struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	}{
		Code:    20000,
		Message: "OK",
	}

	c.JSON(http.StatusOK, res)
}

// 比对任务采集的数据并入库
func CompareResult(row governance.CollectResult, m *CompareInstance) (err error) {
	switch row.Type {
	case "object": // 输出格式为字典
		// 是否有当前资源
		var hasItself = false
		var hasRelation = false
		var hasConstant = false
		itself := make(map[string]interface{})
		relation := make(map[string]map[string]interface{})
		constant := make(map[string]map[string]interface{})

		var data map[string]interface{}
		json.Unmarshal(row.Data, &data)
		for k, v := range data {
			keys := strings.SplitN(k, ":", 2)
			if len(keys) != 2 {
				logger.Debug("key格式错误：" + k)
				continue
			}

			if row.InstanceId > 0 {
				//【***数据源1***】当前资源
				// 1)数据比对
				if keys[0] == strconv.Itoa(row.ModelId) { //【自动采集】当前模型
					hasItself = true
					itself[keys[1]] = v
				} else { //【关联采集】关联模型
					hasRelation = true
					modelId, _ := strconv.Atoi(keys[0])
					key := fmt.Sprintf("%d:%d:%d", modelId, row.ModelId, row.InstanceId) // modelId:relModelId:relInstanceId
					if _, ok1 := relation[key]; ok1 {
						relation[key][keys[1]] = v
					} else {
						relation[key] = map[string]interface{}{
							keys[1]: v,
						}
					}
				}

			} else if row.RelationInstanceId > 0 {
				//【***数据源2***】关联资源 <需要包含唯一键>
				// 1)唯一性校验（关联校验）；2)数据比对
				hasRelation = true
				key := fmt.Sprintf("%s:%d:%d", keys[0], row.RelationModelId, row.RelationInstanceId) // modelId:relModelId:relInstanceId
				if _, ok1 := relation[key]; ok1 {
					relation[key][keys[1]] = v
				} else {
					relation[key] = map[string]interface{}{
						keys[1]: v,
					}
				}

			} else {
				//【***数据源3***】固定值 <需要包含唯一键>
				// 1)唯一性校验；2)数据比对
				hasConstant = true
				var constantKey string
				modelId, _ := strconv.Atoi(keys[0])
				if modelId == row.ModelId { //【自动采集】当前模型
					constantKey = fmt.Sprintf("%d:%d", modelId, 0)
				} else { //【关联采集】关联模型
					constantKey = fmt.Sprintf("%d:%d", modelId, row.ModelId)
				}
				if _, ok1 := constant[constantKey]; ok1 {
					constant[constantKey][keys[1]] = v
				} else {
					constant[constantKey] = map[string]interface{}{
						keys[1]: v,
					}
				}
			}
		}

		if hasItself {
			// 数据比对并入库
			if err = m.compareData(row.CollectorId, row.ModelId, row.InstanceId, row.RelationModelId, row.RelationInstanceId, itself); err != nil {
				logger.Error(err.Error())
			}
		}
		if hasRelation {
			for k, v := range relation {
				keys := strings.Split(k, ":")
				modelId, _ := strconv.Atoi(keys[0])
				relationModelId, _ := strconv.Atoi(keys[1])
				relationInstanceId, _ := strconv.Atoi(keys[2])
				if err := m.validateData(row.CollectorId, modelId, relationModelId, relationInstanceId, v); err != nil {
					logger.Error(err.Error())
				}
			}
		}
		if hasConstant {
			for k, v := range constant {
				keys := strings.Split(k, ":")
				modelId, _ := strconv.Atoi(keys[0])
				relationModelId, _ := strconv.Atoi(keys[1])
				if err := m.validateData(row.CollectorId, modelId, relationModelId, -1, v); err != nil {
					logger.Error(err.Error())
				}
			}
		}

	case "array": // 输出格式为数组
		var itselfs []map[string]interface{}
		var relations []map[string]map[string]interface{}
		var constants []map[string]map[string]interface{}

		var arr []map[string]interface{}
		json.Unmarshal(row.Data, &arr)
		for _, data := range arr {
			// 是否有当前资源
			var hasItself = false
			var hasRelation = false
			var hasConstant = false
			itself := make(map[string]interface{})
			relation := make(map[string]map[string]interface{})
			constant := make(map[string]map[string]interface{})

			// 采集数据转换
			for k, v := range data {
				keys := strings.SplitN(k, ":", 2)
				if len(keys) != 2 {
					logger.Debug("key格式错误：" + k)
					continue
				}

				if row.InstanceId > 0 { // 属性值-当前资源
					if keys[0] == strconv.Itoa(row.ModelId) { //【自动采集】当前模型
						hasItself = true
						itself[keys[1]] = v
					} else { //【关联采集】关联模型
						hasRelation = true
						key := fmt.Sprintf("%s:%d:%d", keys[0], row.ModelId, row.InstanceId) // modelId:relModelId:relInstanceId
						if _, ok1 := relation[key]; ok1 {
							relation[key][keys[1]] = v
						} else {
							relation[key] = map[string]interface{}{
								keys[1]: v,
							}
						}
					}

				} else if row.RelationInstanceId > 0 { // 属性值-关联资源
					hasRelation = true
					var key string
					if keys[0] == strconv.Itoa(row.ModelId) { //【自动采集】当前模型
						key = fmt.Sprintf("%s:%d:%d", keys[0], row.RelationModelId, row.RelationInstanceId) // modelId:relModelId:relInstanceId
					} else { //【关联采集】关联模型
						// TODO：目前还未实现在关联资源采集模式下，关联采集关系的建立
						key = fmt.Sprintf("%s:%d:%d", keys[0], row.ModelId, 0) // modelId:relModelId:relInstanceId
					}
					if _, ok1 := relation[key]; ok1 {
						relation[key][keys[1]] = v
					} else {
						relation[key] = map[string]interface{}{
							keys[1]: v,
						}
					}

				} else { // 固定值
					hasConstant = true
					var constantKey string
					modelId, _ := strconv.Atoi(keys[0])
					if modelId == row.ModelId { //【自动采集】当前模型
						constantKey = fmt.Sprintf("%d:%d", modelId, 0)
					} else { //【关联采集】关联模型
						constantKey = fmt.Sprintf("%d:%d", modelId, row.ModelId)
					}
					if _, ok1 := constant[constantKey]; ok1 {
						constant[constantKey][keys[1]] = v
					} else {
						constant[constantKey] = map[string]interface{}{
							keys[1]: v,
						}
					}
				}
			}

			if hasItself {
				itselfs = append(itselfs, itself)
			}
			if hasRelation {
				relations = append(relations, relation)
			}
			if hasConstant {
				constants = append(constants, constant)
			}
		}

		// 当前资源
		if len(itselfs) > 0 {
			for _, result := range itselfs {
				if err := m.validateData(row.CollectorId, row.ModelId, row.RelationModelId, row.RelationInstanceId, result); err != nil {
					logger.Error(err.Error())
					continue
				}
			}
		}
		// 关联资源
		if len(relations) > 0 {
			for _, relation := range relations {
				for k, v := range relation {
					keys := strings.Split(k, ":")
					modelId, _ := strconv.Atoi(keys[0])
					relationModelId, _ := strconv.Atoi(keys[1])
					relationInstanceId, _ := strconv.Atoi(keys[2])
					if err := m.validateData(row.CollectorId, modelId, relationModelId, relationInstanceId, v); err != nil {
						logger.Error(err.Error())
						continue
					}
				}
			}
		}
		// 固定值
		if len(constants) > 0 {
			for _, constant := range constants {
				for k, v := range constant {
					keys := strings.Split(k, ":")
					modelId, _ := strconv.Atoi(keys[0])
					relationModelId, _ := strconv.Atoi(keys[1])
					if err := m.validateData(row.CollectorId, modelId, relationModelId, -1, v); err != nil {
						logger.Error(err.Error())
						continue
					}
				}
			}
		}
	}

	return
}

// 校验
func (m *CompareInstance) validateData(collectorId, modelId, relationModelId, relationInstanceId int, result map[string]interface{}) (err error) {
	// 获取实例数据
	if modelId > 0 {
		if _, ok := m.Defaults.Load(modelId); !ok {
			if err = m.getInstancesData(modelId); err != nil {
				return
			}
		}
	}
	if relationModelId > 0 {
		if _, ok := m.Defaults.Load(relationModelId); !ok {
			if err = m.getInstancesData(relationModelId); err != nil {
				return
			}
		}
	}

	// 数据校验
	ck := checker.Config{
		ModelId:            modelId,
		RelationModelId:    relationModelId,
		RelationInstanceId: relationInstanceId,
	}
	if err = ck.New(); err != nil {
		err = errors.New("数据校验初始化失败：" + err.Error())
		return
	}
	// 格式化数据 key:false:value -> key:value
	data := make(map[string]interface{})
	for k, v := range result {
		fk := strings.Split(k, ":")[0] // model field key
		// IP地址格式处理
		ipKeys, _ := m.IpKeys.Load(modelId)
		if stringIndexOf(ipKeys.([]string), fk) > -1 {
			switch vv := v.(type) {
			case string:
				v = []string{vv}
			}
		}
		data[fk] = v
	}
	isUnique, ids, invalids, err := ck.Validate(data, true, true)
	if err != nil {
		err = errors.New("数据校验失败：" + err.Error())
		return
	}
	if len(invalids) > 0 {
		err = errors.New(strings.Join(invalids, "</b>"))
		return
	}

	if isUnique {
		// 唯一，新增
		// feat: 新增实例时，对空值字段进行默认值赋值
		var md = make(map[string]ComparedData)
		for k1, v1 := range result {
			keys := strings.Split(k1, ":")
			key := keys[0]
			// IP地址格式处理
			ipKeys, _ := m.IpKeys.Load(modelId)
			if stringIndexOf(ipKeys.([]string), key) > -1 {
				switch vv := v1.(type) {
				case string:
					v1 = []string{vv}
				}
			}
			md[key] = ComparedData{
				Key:         key,
				New:         v1,
				AutoMediate: keys[1] == "true",
				Mode:        "new",
			}
		}
		if value, ok := m.Defaults.Load(modelId); ok {
			for defK, defV := range value.(map[string]interface{}) {
				if _, ok := md[defK]; !ok {
					md[defK] = ComparedData{
						Key:       defK,
						New:       defV,
						IsDefault: true,
						Mode:      "new",
					}
				}
			}
		}
		mdb, _ := json.Marshal(md)
		var cr = governance.CompareInstanceResult{
			CollectorId:        collectorId,
			ModelId:            modelId,
			RelationModelId:    relationModelId,
			RelationInstanceId: relationInstanceId,
			Data:               mdb,
			Type:               "create",
		}
		cr.MD5 = md5V(cr)

		// 比对结果入库
		if err := orm.DB.Create(&cr).Error; err != nil {
			logger.Debug("记录数据比对结果出错：" + err.Error())
		} else {
			tk := fmt.Sprintf("%d:T", modelId)
			ck := fmt.Sprintf("%d:C", modelId)
			uk := fmt.Sprintf("%d:U", modelId)
			dk := fmt.Sprintf("%d:D", modelId)
			if value, ok := m.StatsData.Load(tk); !ok {
				m.StatsData.Store(tk, 0)
				m.StatsData.Store(ck, 0)
				m.StatsData.Store(uk, 0)
				m.StatsData.Store(dk, 0)
			} else {
				m.StatsData.Store(tk, value.(int)+1)
				m.StatsData.Store(ck, value.(int)+1)
			}
		}
	} else {
		// 不唯一，检查更新
		for _, id := range ids {
			curInstanceId, _ := strconv.Atoi(id)
			err = m.compareData(collectorId, modelId, curInstanceId, relationModelId, relationInstanceId, result)
		}
	}

	return
}

// 比对数据并入库
func (m *CompareInstance) compareData(collectorId, modelId, instanceId, relationModelId, relationInstanceId int, data map[string]interface{}) (err error) {
	// 获取原实例数据
	if modelId > 0 {
		if _, ok := m.Defaults.Load(modelId); !ok {
			if err = m.getInstancesData(modelId); err != nil {
				return
			}
		}
	}
	if relationModelId > 0 {
		if _, ok := m.Defaults.Load(relationModelId); !ok {
			if err = m.getInstancesData(relationModelId); err != nil {
				return
			}
		}
	}

	var hasChanged = false
	var md = make(map[string]ComparedData)
	var mediateSets []string
	instanceData, ok := m.InstancesData.Load(instanceId)
	logger.Info(fmt.Sprintf("实例(%d)原始数据：%v 采集数据：%v", instanceId, instanceData, data))
	if ok {
		for k, v := range data {
			keys := strings.Split(k, ":")
			key := keys[0]
			autoMediate := keys[1] == "true"
			if v != nil { // bugfix: <panic: runtime error: invalid memory address or nil pointer dereference>
				// IP地址格式处理
				ipKeys, _ := m.IpKeys.Load(modelId)
				if stringIndexOf(ipKeys.([]string), key) > -1 {
					switch vv := v.(type) {
					case string:
						v = []string{vv}
					}
				}

				// 获取key的当前值
				old, exist := instanceData.(map[string]interface{})[key]
				logger.Info(fmt.Sprintf("实例(%d)属性(%s)的当前值：%v；采集值：%v", instanceId, key, old, v))
				if exist {
					// 属性key存在
					// fix: 值为string类型且当前值和采集值分别为nil和空时，不计为变更
					if old == nil {
						switch vv := v.(type) {
						case string:
							if vv == "" {
								continue
							}
						}
					}

					n, _ := json.Marshal(v)
					o, _ := json.Marshal(old)
					if !bytes.Equal(n, o) {
						hasChanged = true
						md[key] = ComparedData{
							Key:         key,
							Old:         old,
							New:         v,
							AutoMediate: autoMediate,
							Mode:        "new",
						}
						if autoMediate {
							sets := getAutoMediateSets(key, v)
							mediateSets = append(mediateSets, sets...)
						}
					}

				} else {
					// 属性key不存在
					hasChanged = true
					md[key] = ComparedData{
						Key:         key,
						Old:         old,
						New:         v,
						AutoMediate: autoMediate,
						Mode:        "new",
					}
					if autoMediate {
						sets := getAutoMediateSets(key, v)
						mediateSets = append(mediateSets, sets...)
					}
				}
			}
		}
	}

	if hasChanged {
		mdb, _ := json.Marshal(md)
		var cr = governance.CompareInstanceResult{
			CollectorId:        collectorId,
			ModelId:            modelId,
			InstanceId:         instanceId,
			RelationModelId:    relationModelId,
			RelationInstanceId: relationInstanceId,
			Data:               mdb,
			Type:               "update",
		}
		cr.MD5 = md5V(cr)

		// 比对结果入库
		if err := orm.DB.Create(&cr).Error; err != nil {
			logger.Debug("记录数据比对结果出错：" + err.Error())
		} else {
			tk := fmt.Sprintf("%d:T", modelId)
			ck := fmt.Sprintf("%d:C", modelId)
			uk := fmt.Sprintf("%d:U", modelId)
			dk := fmt.Sprintf("%d:D", modelId)
			if value, ok := m.StatsData.Load(tk); !ok {
				m.StatsData.Store(tk, 0)
				m.StatsData.Store(ck, 0)
				m.StatsData.Store(uk, 0)
				m.StatsData.Store(dk, 0)
			} else {
				m.StatsData.Store(tk, value.(int)+1)
				m.StatsData.Store(ck, value.(int)+1)
			}
		}
	}

	// 自动调和
	logger.Info(fmt.Sprintf("实例(%d)自动调和数据：%v", instanceId, mediateSets))
	if len(mediateSets) > 0 {
		var sql = fmt.Sprintf("update cmdb_instances set meta = meta || '{%s}'::jsonb where id = %d", strings.Join(mediateSets, ","), instanceId)
		if err := orm.DB.Exec(sql).Error; err != nil {
			err = errors.New("自动调和失败：" + err.Error())
		}
	}

	return
}

func getAutoMediateSets(key string, value interface{}) (sets []string) {
	switch vv := value.(type) {
	case int, float64:
		sets = append(sets, fmt.Sprintf("\"%s\": %v", key, vv))
	case []string:
		var str string
		if len(vv) > 0 {
			str = fmt.Sprintf("\"%s\"", strings.Join(vv, "\",\""))
		}
		sets = append(sets, fmt.Sprintf("\"%s\": [%s]", key, str))
	case []int, []float64:
		str := strings.Replace(strings.Trim(fmt.Sprint(vv), "[]"), " ", ",", -1)
		sets = append(sets, fmt.Sprintf("\"%s\": [%s]", key, str))
	default:
		sets = append(sets, fmt.Sprintf("\"%s\": \"%v\"", key, vv))
	}

	return
}

// 获取已存在的实例信息
func (m *CompareInstance) getInstancesData(modelId int) (err error) {
	var insl []resource.Instance
	if err = orm.DB.Where(&resource.Instance{ModelId: modelId}).Find(&insl).Error; err != nil {
		err = errors.New(fmt.Sprintf("获取资源模型(id:%d)已存在的实例数据列表失败：%s", modelId, err.Error()))
		return
	}

	for _, ins := range insl {
		var meta map[string]interface{}
		json.Unmarshal(ins.Meta, &meta)
		meta["model_id"] = modelId
		m.InstancesData.Store(ins.ID, meta)
	}

	// 获取资源模型中IP地址对应的key列表和属性默认值
	if keys, defaults, err1 := getModelData(modelId); err1 != nil {
		err = errors.New("获取资源模型中IP地址对应的key列表失败：" + err1.Error())
		return
	} else {
		m.IpKeys.Store(modelId, keys)
		m.Defaults.Store(modelId, defaults)
	}

	return
}

// 获取模型IP字段key列表和属性默认值
func getModelData(modelId int) (keys []string, defaults map[string]interface{}, err error) {
	var m resource.Model
	if err = orm.DB.Where(&resource.Model{ID: modelId}).Find(&m).Error; err != nil {
		err = errors.New("获取资源模型数据失败：" + err.Error())
		return
	}

	var attr struct {
		FormDesc map[string]struct {
			Name    string      `json:"name"`
			Default interface{} `json:"default"`
		} `json:"formDesc"`
	}
	if err = json.Unmarshal(m.Attribute, &attr); err != nil {
		return
	}

	defaults = make(map[string]interface{})
	for k, v := range attr.FormDesc {
		defaults[k] = v.Default
		if v.Name == "IP地址" {
			keys = append(keys, k)
		}
	}

	return
}

// 删除collectorId对应的历史比对数据
func deleteComparedResult(deleteFlag map[string]bool, collectorId, modelId int) (err error) {
	flag := fmt.Sprintf("%d:%d", collectorId, modelId)
	if _, ok := deleteFlag[flag]; !ok {
		if err = orm.DB.Where(&governance.CompareInstanceResult{CollectorId: collectorId, ModelId: modelId}).Delete(&governance.CompareInstanceResult{}).Error; err != nil {
			err = errors.New(fmt.Sprintf("删除比对历史数据(collector_id:%d,model_id:%d)失败：%s", collectorId, modelId, err.Error()))
			return
		}
		deleteFlag[flag] = true
	}

	return
}

func md5V(res governance.CompareInstanceResult) string {
	b, _ := json.Marshal(res)
	h := md5.New()
	h.Write(b)
	return hex.EncodeToString(h.Sum(nil))
}

func stringIndexOf(values []string, value string) int {
	for index, val := range values {
		if val == value {
			return index
		}
	}

	return -1
}
