package checker

import (
	"encoding/json"
	"errors"
	"regexp"
	"strconv"
	"sync"

	"Micro/plugin/logger"
	"cmdb/model"
	"cmdb/model/resource"
	"cmdb/orm"

	"github.com/go-playground/validator"
)

var (
	FieldKey2DictKey = sync.Map{} // 资源模型字段key与数据字典key映射关系：map[string]string
	DictKeyValues    = sync.Map{} // 字典值：map[string][]interface{} - key:[]value
	DictKeyType      = sync.Map{} // 字典类型：map[string]string - key:enum|api
	ValidatorInfo    = sync.Map{} // 校验规则信息：map[string]Validator - key:{tag,name,message}
)

type Config struct {
	RelationModelId    int // 关联资源模型ID（来源于自动采集 - 关联资源）
	RelationInstanceId int // 关联资源实例ID（来源于自动采集 - 关联资源）

	ModelId    int                    // 当前资源模型ID
	InstanceId int                    // 当前资源实例ID
	Data       map[string]interface{} // 当前实例数据
	Attr       struct {               // 当前资源属性
		FormDesc map[string]struct {
			Required      bool     // 必填
			Unique        bool     // 唯一
			Validators    []string // 校验规则
			IsOptions     bool     // 是否为Options
			OptionsConfig struct {
				Type    string // Options类型
				DictKey string // 数据字典Key
			} // Options配置
		}
		MultUniques [][]string // 联合唯一字段列表
	}
	K2L map[string]string // Key:Label

	Checker *validator.Validate // 校验函数初始化
	Uniques []string            // 单字段唯一列表
	Rules   []Rule              // 校验规则列表（解析后）
}

type Rule struct {
	Key        string      // 字段Key
	Label      string      // 字段Label
	Validators []Validator // Validator信息
	Required   bool        // 是否必填
}

type Validator struct {
	Tag     string // Validator标签
	Name    string // 名称
	Message string // 提示信息
}

func (c *Config) New() (err error) {
	c.Checker, err = Init()
	if err != nil {
		return
	}

	var m resource.Model
	if err = orm.DB.Where(&resource.Model{ID: c.ModelId}).First(&m).Error; err != nil {
		err = errors.New("获取资源模型失败：" + err.Error())
		return
	}
	var mc resource.ModelConfig
	if err = orm.DB.Where(&resource.ModelConfig{ModelId: m.ID, Release: true}).First(&mc).Error; err != nil {
		err = errors.New("获取资源模型配置失败：" + err.Error())
		return
	}
	m.Attribute = mc.Attribute
	m.Label = mc.Label
	m.Sources = mc.Sources
	m.Collectors = mc.Collectors
	if err = json.Unmarshal(m.Attribute, &c.Attr); err != nil {
		err = errors.New("解析资源模型attribute数据失败：" + err.Error())
		return
	}
	// key与label映射关系
	m.SetMapping()
	c.K2L = m.Mapping["k2l"]

	for k, v := range c.Attr.FormDesc {
		var tags []Validator
		// 唯一
		if v.Unique {
			c.Uniques = append(c.Uniques, k)
		}
		// 校验规则
		if len(v.Validators) > 0 {
			for _, key := range v.Validators {
				if validator, ok := ValidatorInfo.Load(key); ok {
					tags = append(tags, validator.(Validator))
				}
			}
		}
		// 数据字典校验
		if v.IsOptions && v.OptionsConfig.Type == "dict" {
			FieldKey2DictKey.Store(k, v.OptionsConfig.DictKey)
			tags = append(tags, Validator{
				Tag:     "dictContains",
				Name:    "数据字典校验",
				Message: "不在可选值中",
			})
		}

		if len(tags) > 0 {
			c.Rules = append(c.Rules, Rule{
				Key:        k,
				Label:      c.K2L[k],
				Validators: tags,
				Required:   v.Required,
			})
		}
	}

	return
}

func Init() (validate *validator.Validate, err error) {
	// 获取并注册校验规则
	var ml []model.Validator
	if err = orm.DB.Find(&ml).Error; err != nil {
		err = errors.New("获取校验规则列表失败：" + err.Error())
		return
	}

	validate = validator.New()

	if len(ml) > 0 {
		for _, m := range ml {
			var backend struct {
				Type      string `json:"type"`      // inbuilt-内置，regexp-正则匹配，custom-自定义
				Rule      string `json:"rule"`      // type=inbuilt
				Regexp    string `json:"regexp"`    // type=regexp
				Validator string `json:"validator"` // type=custom
			}
			json.Unmarshal(m.Backend, &backend)

			switch backend.Type {
			case "inbuilt":
				ValidatorInfo.Store(m.Key, Validator{
					Tag:     backend.Rule,
					Name:    m.Name,
					Message: m.Message,
				})

			case "regexp":
				if backend.Type == "regexp" {
					ValidatorInfo.Store(m.Key, Validator{
						Tag:     m.Key,
						Name:    m.Name,
						Message: m.Message,
					})
					// 注册自定义验证规则
					var tagFunc validator.Func = func(fl validator.FieldLevel) bool {
						var matched bool
						var err error

						// BUGFIX: 正则匹配中反引号``和转义字符不能共存问题
						reg, _ := strconv.Unquote(`"` + backend.Regexp + `"`)
						switch vv := fl.Field().Interface().(type) {
						case string:
							// 待优化：当数字为字符串形式时，也会通过校验
							matched, err = regexp.MatchString(reg, vv)
						case int, float64:
							value, _ := json.Marshal(vv)
							matched, err = regexp.Match(reg, value)
						}
						if err != nil {
							logger.Error("正则匹配校验出错：" + err.Error())
							return false
						}
						return matched
					}
					validate.RegisterValidation(m.Key, tagFunc)
				}

			case "custom":
				ValidatorInfo.Store(m.Key, Validator{
					Tag:     backend.Validator,
					Name:    m.Name,
					Message: m.Message,
				})
				switch backend.Validator {
				default:
					// todo
				}
			}
		}
	}

	// 初始化字典
	DictKeyType = sync.Map{}
	// 注册数据字典校验规则
	validate.RegisterValidation("dictContains", dictValidationFunc)

	return
}
