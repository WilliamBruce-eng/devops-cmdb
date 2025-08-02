package config

import (
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"Micro/plugin/logger"
	"cmdb/model"
	"cmdb/model/governance"
	"cmdb/model/resource"
	"cmdb/orm"
	"cmdb/utils/secret"
)

var (
	lock sync.Mutex

	// SSH默认端口
	SSHPORT = 22
	// SNMP默认端口和团体名
	SNMPPORT      = 161
	SNMPCOMMUNITY = "public"
)

// Config for the collect.
type CollectConfig struct {
	// 资源模型下采集字段与模型字段关系
	// 格式：map[collectorId][key]FieldConfig
	Mappings map[int]map[string]FieldConfig

	// 资源模型下采集配置
	// 2.阿里云资源
	K8Ss []*Collector
	// 3.阿里云资源
	Aliclouds []*Collector
	// 4.华为云资源
	Huaweiclouds []*Collector
	// 5.常规采集
	Routines []*Collector

	// 默认值
	// 格式：map[key]value
	Defaults map[string]interface{}

	// 关联关系
	Relation Relation

	// 账号信息
	Account map[string]Account
}

type FieldConfig struct {
	Fields       []string
	HasFormat    bool
	FormatConfig struct { // 格式化配置
		Type         string     // 格式化类型：combine组合，regexp正则，array数组取值
		Value        string     // 值
		CombineRules []struct { // 组合规则
			Type   string   // 类型：field字段，text文本
			Fields []string // 字段key，适用于type==field
			Value  string   // 文本值，适用于type==text
		}
	}
}

type Collector struct {
	ID        int                      // 采集器ID
	Name      string                   // 采集器名称
	Way       string                   // 采集方式
	Config    Config                   // 采集器配置
	Scope     string                   // 采集范围
	Input     map[string]InputParams   // 采集器输入参数
	Args      []Arg                    // 脚本/SQL参数，有顺序
	Output    Output                   // 输出格式
	Instances []map[string]interface{} // 对应的要采集的实例列表

	ScriptFile string // 脚本名称（随机生成）
	Driver     string // 数据库驱动
}

// 采集器配置
type Config struct {
	Args    []string `json:"args"`
	Content string   `json:"content"`
}

// 采集器输入参数
type InputParams struct {
	Source string      // 来源
	Value  interface{} // 值
}

// 脚本/SQL参数，有顺序
type Arg struct {
	Key    string      // 参数Key
	Source string      // 来源
	Value  interface{} // 值
}

// 输出格式
type Output struct {
	Type       string // 输出格式类型：object、text
	Delimiter1 string // 键值分隔符
	Delimiter2 string // 键值对分隔符
}

// 账号信息
type Account struct {
	Username        string `json:"username"`
	Password        string `json:"password"`
	PrivateKey      string `json:"private_key"`
	PrivateKeyFile  string `json:"private_key_file"`
	AccessKeyId     string `json:"accessKeyId"`
	AccessKeySecret string `json:"accessKeySecret"`
	Community       string `json:"community"`
}

// 关联关系
type Relation struct {
	RelationId int  // 关联关系ID
	ModelId    int  // 关联模型ID
	IsSource   bool // 当前模型是否为source
}

func Init() *CollectConfig {
	c := &CollectConfig{
		Mappings:     make(map[int]map[string]FieldConfig),
		Aliclouds:    make([]*Collector, 0),
		Huaweiclouds: make([]*Collector, 0),
		Routines:     make([]*Collector, 0),
		Defaults:     make(map[string]interface{}),
		Account:      make(map[string]Account),
	}

	return c
}

// 加载资源账号信息
func LoadAccount(key string) (account Account, kv map[string]string, err error) {
	var m model.Account
	if err = orm.DB.Where(&model.Account{Key: key}).First(&m).Error; err != nil {
		logger.Error(fmt.Sprintf("获取资源账号(key:%s)信息失败：%s", key, err.Error()))
		return
	}

	// 解密
	m.Config = secret.Decrypt(m.Config)
	json.Unmarshal([]byte(m.Config), &account)
	json.Unmarshal([]byte(m.Config), &kv)

	// 私钥本地文件
	if account.PrivateKey != "" {
		account.PrivateKeyFile = ".ssh_keys/" + key
		f, err := os.Create(account.PrivateKeyFile)
		defer f.Close()
		if err != nil {
			logger.Error("创建Private Key文件出错：" + err.Error())
		} else {
			f.Write([]byte(account.PrivateKey))
			os.Chmod(account.PrivateKeyFile, 0600)
		}
	}

	return
}

func (c *CollectConfig) LoadStrategy(strategyId int) (modelId int, modelName string, err error) {
	var cs governance.CollectStrategy
	if err = orm.DB.Where(&governance.CollectStrategy{ID: strategyId}).First(&cs).Error; err != nil {
		return
	}

	modelId = cs.ModelId
	collectConfig, defaultValue, modelName, relationModelId, isSource, relationId, err := GetModelCollectConfig(modelId)
	if err != nil {
		return
	}

	c.Mappings = collectConfig
	c.Defaults = defaultValue
	c.Relation = Relation{
		RelationId: relationId,
		ModelId:    relationModelId,
		IsSource:   isSource,
	}

	return
}

// 获取模型字段采集配置
func GetModelCollectConfig(modelId int) (collectConfig map[int]map[string]FieldConfig,
	defaultValue map[string]interface{}, modelName string, relationModelId int, isSource bool, relationId int, err error) {
	var rm resource.Model
	if err = orm.DB.Select("name").Where(&resource.Model{ID: modelId}).First(&rm).Error; err != nil {
		return
	}
	var rmc resource.ModelConfig
	if err = orm.DB.Where(&resource.ModelConfig{ModelId: modelId, Release: true}).First(&rmc).Error; err != nil {
		return
	}
	rm.Attribute = rmc.Attribute
	rm.Collectors = rmc.Collectors
	rm.SetMapping()

	// 获取并设置模型和采集配置关系
	type attribute struct {
		FormDesc map[string]map[string]interface{} // 字段数据来源配置
	}
	type dataSource struct {
		Method    int // 数据采集方式ID，等于3表示自动采集
		Collector struct {
			ID     int      // 采集器ID
			Fields []string // 采集器字段
			IDs    []int    // 关联采集器
		}
		HasFormat    bool     // 是否需要格式化
		FormatConfig struct { // 格式化配置
			Type         string     // 格式化类型：combine组合，regexp正则，array数组取值
			Value        string     // 值
			CombineRules []struct { // 组合规则
				Type   string   // 类型：field字段，text文本
				Fields []string // 字段key，适用于type==field
				Value  string   // 文本值，适用于type==text
			}
		}
		AutoMediate bool // 自动调和
	}
	var attr attribute
	if err = json.Unmarshal(rm.Attribute, &attr); err != nil {
		return
	}

	collectConfig = make(map[int]map[string]FieldConfig)
	defaultValue = make(map[string]interface{})
	for k, v := range attr.FormDesc {
		defaultValue[k] = v["default"]
		for k1, v1 := range v {
			if strings.Contains(k1, "dataSource") {
				var ds dataSource
				vb, _ := json.Marshal(v1)
				json.Unmarshal(vb, &ds)
				if ds.Method == 3 { // 自动采集
					if _, ok := collectConfig[ds.Collector.ID]; !ok {
						collectConfig[ds.Collector.ID] = make(map[string]FieldConfig)
					}

					// 采集器字段
					key := fmt.Sprintf("%d:%s:%v", modelId, k, ds.AutoMediate)
					collectConfig[ds.Collector.ID][key] = FieldConfig{
						Fields:       ds.Collector.Fields,
						HasFormat:    ds.HasFormat,
						FormatConfig: ds.FormatConfig,
					}
				}
			}
		}
	}

	// 获取关联资源模型，判断是否有基于当前模型的关联采集器
	relationModelIds, err := getRelationModelIds(modelId)
	if err != nil {
		return
	}
	if len(relationModelIds) > 0 {
		var ml []resource.Model
		var sql = `select m.id,mc.attribute from cmdb_models m,cmdb_model_configis mc 
			where m.id = mc.model_id and mc.release = true and m.id in (?)`
		if err = orm.DB.Raw(sql, relationModelIds).Scan(&ml).Error; err != nil {
			return
		}
		for _, m := range ml {
			var mattr attribute
			json.Unmarshal(m.Attribute, &mattr)
			for k, v := range mattr.FormDesc {
				defaultValue[k] = v["default"]
				for k1, v1 := range v {
					if strings.Contains(k1, "dataSource") {
						var ds dataSource
						vb, _ := json.Marshal(v1)
						json.Unmarshal(vb, &ds)
						if ds.Method == 4 && ds.Collector.IDs[0] == modelId { // 关联采集
							if _, ok := collectConfig[ds.Collector.IDs[1]]; ok {
								// 采集器字段
								key := fmt.Sprintf("%d:%s:%v", m.ID, k, ds.AutoMediate)
								collectConfig[ds.Collector.IDs[1]][key] = FieldConfig{
									Fields:       ds.Collector.Fields,
									HasFormat:    ds.HasFormat,
									FormatConfig: ds.FormatConfig,
								}
							}
						}
					}
				}
			}
		}
	}

	// 资源模型名称
	modelName = rm.Name

	// 判断采集器是否为关联资源获取
	var ccfg []struct {
		ID     int    // 采集器ID
		Name   string // 采集器名称
		Params []struct {
			Source   string        // 数据来源：field、constant、account
			Resource string        // 资源对象：itself、relation
			Fields   []interface{} // 值（适用于resource==relation）: [modelId, fieldKey]
		} // 参数配置
	}
	if err = json.Unmarshal(rm.Collectors, &ccfg); err != nil {
		return
	}
	for _, cfg := range ccfg {
		for _, param := range cfg.Params {
			if param.Source == "field" && param.Resource == "relation" && relationId == 0 {
				relationModelId = int(param.Fields[0].(float64))
				isSource, relationId, err = GetRelation(modelId, relationModelId)
			}
		}
	}

	return
}

// 获取自动采集器参数配置
func (c *CollectConfig) LoadCollectors(modelId int, collectorIds, instanceIds []int, instances []map[string]interface{}, scope string, isScan bool) (err error) {
	var mc resource.ModelConfig
	if err = orm.DB.Select("collectors").Where(&resource.ModelConfig{ModelId: modelId, Release: true}).First(&mc).Error; err != nil {
		return
	}

	// 采集器参数
	var ccfg []struct {
		ID    int    // 采集器ID
		Name  string // 采集器名称
		Scope struct {
			Type     string // 范围类型：all全部、custom自定义
			Relation string // 规则组合方式：and、or
			Rules    []struct {
				Key   []interface{} // 字段
				Expr  string        // 表达式：=等于、!=不等于、in在列表中、not in不在列表中
				Value interface{}   // 值
			} // 自定义范围规则
		}
		Params []struct {
			Key      string        // 参数
			Type     string        // 类型：input、args
			Source   string        // 来源：field、constant、account
			Resource string        // 资源对象：itself、relation
			Value    interface{}   // 值（适用于resource==itself，source==constant）
			Fields   []interface{} // 值（适用于resource==relation）: [modelId, fieldKey]
		} // 参数配置
	}
	if err = json.Unmarshal(mc.Collectors, &ccfg); err != nil {
		return
	}

	for _, cc := range ccfg {
		if len(collectorIds) > 0 && indexOf(collectorIds, cc.ID) == -1 {
			continue
		}

		var collector governance.Collector
		if err = orm.DB.Where(&governance.Collector{ID: cc.ID}).First(&collector).Error; err != nil {
			return
		}

		// 关联资源模型ID
		var relationModelId = 0
		// 采集器输入参数input
		var input = make(map[string]InputParams)
		// 脚本/SQL参数args
		var args []Arg
		// 字段key列表
		var keys []string

		// 采集器范围
		var scopes []string
		if scope != "" {
			scopes = append(scopes, scope)
		}
		// 解析采集器的默认范围（来自于资源模型-采集器配置）
		if cc.Scope.Type == "custom" {
			var rules []string
			for _, rule := range cc.Scope.Rules {
				var value string
				switch vv := rule.Value.(type) {
				case string:
					value = vv
				case []interface{}:
					var values []string
					for _, v := range vv {
						values = append(values, v.(string))
					}
					value = strings.Join(values, "','")
				}

				switch rule.Expr {
				case "=", "!=":
					rules = append(rules, fmt.Sprintf("meta->>'%s' %s '%s'", rule.Key[1], rule.Expr, value))
				case "in", "not in":
					rules = append(rules, fmt.Sprintf("meta->>'%s' %s ('%s')", rule.Key[1], rule.Expr, value))
				}
			}
			scopes = append(scopes, strings.Join(rules, fmt.Sprintf(" %s ", cc.Scope.Relation)))
		}

		for _, param := range cc.Params {
			var value interface{}
			switch param.Source {
			case "field":
				value = param.Value
				if param.Resource == "relation" {
					relationModelId = int(param.Fields[0].(float64))
					value = param.Fields[1]
				}
				keys = append(keys, value.(string))

			case "constant":
				value = param.Value

			case "account":
				if param.Type == "input" {
					// 获取账号信息
					if param.Value == nil || param.Value == "" {
						err = errors.New("账号Key不能为空")
						return
					}
					var account Account
					if account, _, err = LoadAccount(param.Value.(string)); err != nil {
						return
					} else {
						accountKey := fmt.Sprintf("%d:%d", modelId, collector.ID)
						c.Account[accountKey] = account
					}
				} else {
					switch vv := param.Value.(type) {
					case []string:
						if len(vv) == 2 {
							// 获取账号信息
							if _, account, err1 := LoadAccount(vv[0]); err1 != nil {
								return err1
							} else {
								value = account[vv[1]]
							}
						} else {
							err = errors.New("账号库参数配置错误")
							logger.Error(err)
							return
						}
					default:
						err = errors.New("账号库参数配置错误")
						logger.Error(err)
						return
					}
				}
			}

			key := strings.Split(param.Key, "::")[1]
			if param.Type == "input" { // 采集器参数
				input[key] = InputParams{
					Source: param.Source,
					Value:  value,
				}
			} else if param.Type == "args" { // 脚本、SQL参数
				args = append(args, Arg{
					Key:    key,
					Source: param.Source,
					Value:  value,
				})
			}
		}

		var cfg = &Collector{
			ID:         collector.ID,
			Name:       collector.Name,
			Scope:      strings.Join(scopes, " AND "),
			Input:      input,
			Args:       args,
			ScriptFile: ".script/" + md5V(collector.Name+strconv.FormatInt(time.Now().Unix(), 10)),
		}

		// 采集配置
		json.Unmarshal(collector.Config, &cfg.Config)
		// 输出格式
		json.Unmarshal(collector.Output, &cfg.Output)

		// 获取要采集的实例列表
		if isScan {
			cfg.Instances = instances
		} else {
			if len(keys) > 0 {
				// 字段值
				if cfg.Instances, err = getInstances(modelId, relationModelId, keys, instanceIds, cfg.Scope); err != nil {
					return
				}
			} else {
				// 固定值：创建1个实例
				cfg.Instances = append(cfg.Instances, map[string]interface{}{
					"id":   0,
					"riid": 0,
					"rmid": 0,
				})
			}
		}

		// 采集方式
		var ways []string
		json.Unmarshal(collector.Way, &ways)
		cfg.Way = ways[0]

		switch cfg.Way {
		case "inbuilt":
			switch ways[1] {
			case "k8s":
				cfg.Way = ways[2]
				c.K8Ss = append(c.K8Ss, cfg)
			case "alicloud":
				cfg.Way = ways[2]
				c.Aliclouds = append(c.Aliclouds, cfg)
			case "huaweicloud":
				cfg.Way = ways[2]
				c.Huaweiclouds = append(c.Huaweiclouds, cfg)
			case "facts":
				cfg.Way = ways[1]
				c.Routines = append(c.Routines, cfg)
			}

		case "jdbc":
			cfg.Driver = ways[1]
			c.Routines = append(c.Routines, cfg)

		default:
			c.Routines = append(c.Routines, cfg)
		}
	}

	return
}

// 获取关联信息（是否为source，关联关系ID）
func GetRelation(modelId, relatedModelId int) (isSource bool, relatoinId int, err error) {
	var m resource.ModelRelation
	if err = orm.DB.Where(&resource.ModelRelation{Source: modelId,
		Target: relatedModelId}).First(&m).Error; err == nil {
		return true, m.ID, nil
	}

	if err = orm.DB.Where(&resource.ModelRelation{Target: modelId,
		Source: relatedModelId}).First(&m).Error; err == nil {
		return false, m.ID, nil
	}

	return
}

// 获取关联模型ID列表
func getRelationModelIds(modelId int) (ids []int, err error) {
	var m1 []resource.ModelRelation
	var m2 []resource.ModelRelation
	if err = orm.DB.Select("target").Where(&resource.ModelRelation{Source: modelId}).Find(&m1).Error; err != nil {
		return
	}
	for _, m := range m1 {
		ids = append(ids, m.Target)
	}
	if err = orm.DB.Select("source").Where(&resource.ModelRelation{Target: modelId}).Find(&m2).Error; err != nil {
		return
	}
	for _, m := range m2 {
		ids = append(ids, m.Source)
	}

	return
}

// 获取要采集的实例列表
func getInstances(modelId, relationModelId int, keys []string, instanceIds []int, scope string) (instances []map[string]interface{}, err error) {
	// 当relationModelId不为0时，说明是通过关联资源采集
	var id = modelId
	if relationModelId != 0 {
		id = relationModelId
		// 取消范围筛选（只针对当前资源）
		// scope = ""
	}

	var ml []resource.Instance
	if len(instanceIds) > 0 {
		if err = orm.DB.Select("id,meta").Where(&resource.Instance{ModelId: id}).Where("id in (?)", instanceIds).
			Where(scope).Find(&ml).Error; err != nil {
			return
		}
	} else {
		if err = orm.DB.Select("id,meta").Where(&resource.Instance{ModelId: id}).Where(scope).Find(&ml).Error; err != nil {
			return
		}
	}

	for _, m := range ml {
		instance := map[string]interface{}{
			"id":   0,
			"riid": 0,
			"rmid": 0,
		}
		if relationModelId != 0 {
			instance["riid"] = m.ID
			instance["rmid"] = relationModelId
		} else {
			instance["id"] = m.ID
		}
		// 要获取的字段
		var meta map[string]interface{}
		json.Unmarshal(m.Meta, &meta)
		for _, key := range keys {
			instance[key] = meta[key]
		}
		instances = append(instances, instance)
	}

	return
}

// 采集值处理
func ValueFormatter(data map[string]interface{}, key string, v FieldConfig, rs map[string]interface{}) {
	if v.HasFormat { // 格式化字段
		if v.FormatConfig.Type == "combine" {
			var values []string
			for _, rule := range v.FormatConfig.CombineRules {
				if rule.Type == "field" {
					if value, ok := data[rule.Fields[0]]; ok {
						for i := 1; i < len(rule.Fields); i++ {
							var obj map[string]interface{}
							b, _ := json.Marshal(value)
							json.Unmarshal(b, &obj)
							value = obj[rule.Fields[i]]
						}
						values = append(values, fmt.Sprintf("%v", value))
					}
				} else {
					values = append(values, rule.Value)
				}
			}
			rs[key] = strings.Join(values, "")

		} else {
			if value, ok := data[v.Fields[0]]; ok {
				for i := 1; i < len(v.Fields); i++ {
					var obj map[string]interface{}
					b, _ := json.Marshal(value)
					json.Unmarshal(b, &obj)
					value = obj[v.Fields[i]]
				}

				var isArrayValue bool = false
				switch value.(type) {
				case []interface{}:
					isArrayValue = true
				}

				switch v.FormatConfig.Type {
				case "join":
					if isArrayValue {
						var values []string
						for _, item := range value.([]interface{}) {
							values = append(values, fmt.Sprintf("%v", item))
						}
						rs[key] = strings.Join(values, v.FormatConfig.Value)
					} else {
						logger.Error("值类型不是数组（列表）")
					}

				case "array", "subArray":
					if isArrayValue {
						if index, err := strconv.Atoi(v.FormatConfig.Value); err == nil {
							if index > -1 && index < len(value.([]interface{})) {
								if v.FormatConfig.Type == "array" {
									rs[key] = value.([]interface{})[index]
								} else {
									rs[key] = []interface{}{value.([]interface{})[index]}
								}
							} else {
								logger.Error("字段格式化配置参数值（数组下标index）范围错误：" + v.FormatConfig.Value)
							}
						} else {
							logger.Error("字段格式化配置参数值（数组下标index）错误")
						}
					} else {
						logger.Error("值类型不是数组（列表）")
					}

				case "parseTime":
					if isArrayValue {
						logger.Error("值类型是数组（列表）")
					} else {
						fmt.Println(value)
						var t time.Time
						var err error
						layout := "2006-01-02 15:04:05"
						switch tv := value.(type) {
						case string:
							t, err = time.Parse(layout, tv)
							if err != nil {
								fmt.Println(err)
							}
						case int64:
							t = time.Unix(tv, 0)
						case float64:
							t = time.Unix(int64(tv), 0)
						}
						rs[key] = t.Format(layout)
					}

				case "toLower":
					if isArrayValue {
						logger.Error("值类型是数组（列表）")
					} else {
						rs[key] = strings.ToLower(fmt.Sprintf("%v", value))
					}

				case "toUpper":
					if isArrayValue {
						logger.Error("值类型是数组（列表）")
					} else {
						rs[key] = strings.ToUpper(fmt.Sprintf("%v", value))
					}

				case "regexp":
					if isArrayValue {
						logger.Error("值类型是数组（列表）")
					} else {
						reg := regexp.MustCompile(v.FormatConfig.Value)
						rs[key] = reg.FindString(fmt.Sprintf("%v", value))
					}

				case "trim":
					if isArrayValue {
						logger.Error("值类型是数组（列表）")
					} else {
						rs[key] = strings.Trim(fmt.Sprintf("%v", value), v.FormatConfig.Value)
					}

				case "trimSpace":
					if isArrayValue {
						logger.Error("值类型是数组（列表）")
					} else {
						rs[key] = strings.TrimSpace(fmt.Sprintf("%v", value))
					}

				case "trimPrefix":
					if isArrayValue {
						logger.Error("值类型是数组（列表）")
					} else {
						rs[key] = strings.TrimPrefix(fmt.Sprintf("%v", value), v.FormatConfig.Value)
					}

				case "trimSuffix":
					if isArrayValue {
						logger.Error("值类型是数组（列表）")
					} else {
						rs[key] = strings.TrimSuffix(fmt.Sprintf("%v", value), v.FormatConfig.Value)
					}
				}

			} else {
				logger.Error(fmt.Sprintf("%s对应的值不存在", v.Fields[0]))
			}
		}

	} else {
		if value, ok := data[v.Fields[0]]; ok {
			for i := 1; i < len(v.Fields); i++ {
				var obj map[string]interface{}
				b, _ := json.Marshal(value)
				json.Unmarshal(b, &obj)
				value = obj[v.Fields[i]]
			}
			rs[key] = value
		}
	}
}

func md5V(str string) string {
	h := md5.New()
	h.Write([]byte(str))
	return hex.EncodeToString(h.Sum(nil))
}

func indexOf(arr []int, key int) (index int) {
	index = -1
	for idx, val := range arr {
		if val == key {
			index = idx
			return
		}
	}
	return
}
