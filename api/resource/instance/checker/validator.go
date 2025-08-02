package checker

import (
	"bytes"
	"encoding/json"
	"fmt"

	"cmdb/model"
	"cmdb/orm"

	"github.com/go-playground/validator"
)

/* 数据校验
data: 待校验的实例数据
unique2update: true表示不唯一时只更新isUnique而不写入invalids
ignoreRequired: true表示忽略必填校验（数据采集时使用）
*/
func (c *Config) Validate(data map[string]interface{}, unique2update, ignoreRequired bool) (isUnique bool, ids, invalids []string, err error) {
	// isUnique默认值为true（当未配置唯一校验字段时，均视作唯一）
	isUnique = true

	// 单字段唯一
	if len(c.Uniques) > 0 {
		if ids1, invalids1, err := c.validateUnique(data); err != nil {
			invalids = append(invalids, "唯一校验异常："+err.Error())
		} else if unique2update {
			if len(invalids1) > 0 { // 不唯一
				isUnique = false
				ids = append(ids, ids1...)
			} else {
				isUnique = true
			}
		} else {
			invalids = append(invalids, invalids1...)
		}
	}

	// 联合唯一
	if len(c.Attr.MultUniques) > 0 {
		if ids2, invalids2, err := c.validateMultUnique(data); err != nil {
			invalids = append(invalids, "联合唯一校验异常："+err.Error())
		} else if unique2update {
			if len(invalids2) > 0 { // 不唯一
				isUnique = false
				for _, id2 := range ids2 {
					if stringIndexOf(ids, id2) == -1 {
						ids = append(ids, id2)
					}
				}
			} else {
				isUnique = true
			}
		} else {
			invalids = append(invalids, invalids2...)
		}
	}

	// [其他]校验规则
	if len(c.Rules) > 0 {
		for _, v := range c.Rules {
			key := v.Key
			value := data[key]

			// 当值为空时，校验必填
			if value == nil || value == "" {
				// 必填校验
				if v.Required && !ignoreRequired {
					invalids = append(invalids, fmt.Sprintf("字段“%s(%s)”必填", v.Label, key))
				}
				continue
			} else {
				switch vv := value.(type) {
				case []interface{}:
					if len(vv) == 0 {
						// 必填校验
						if v.Required && !ignoreRequired {
							invalids = append(invalids, fmt.Sprintf("字段“%s(%s)”必填", v.Label, key))
						}
						continue
					}
				}
			}

			// 校验规则轮询校验
			for _, validator := range v.Validators {
				if validator.Tag == "dictContains" {
					value = map[string]interface{}{
						"key":   key,
						"value": value,
					}
				}
				if err := c.Checker.Var(value, validator.Tag); err != nil {
					invalids = append(invalids, fmt.Sprintf("字段“%s(%s: %s)”未通过“%s”校验：%s", v.Label, key, value, validator.Name, validator.Message))
				}
			}
		}
	}

	return
}

// 数据字典校验
func dictValidationFunc(fl validator.FieldLevel) bool {
	field := fl.Field().Interface().(map[string]interface{})
	value, _ := FieldKey2DictKey.Load(field["key"].(string))
	dictKey := value.(string)
	if dictType, ok := DictKeyType.Load(dictKey); !ok {
		if dictType, err := getDictValues(dictKey); err != nil {
			return false
		} else if dictType == "enum" {
			values, _ := DictKeyValues.Load(dictKey)
			return enumContains(values.([]interface{}), field["value"])
		}
	} else if dictType == "enum" {
		values, _ := DictKeyValues.Load(dictKey)
		return enumContains(values.([]interface{}), field["value"])
	}

	return false
}

// 获取字典值
func getDictValues(key string) (dictType string, err error) {
	var m model.Dict
	if err = orm.DB.Select("config").Where(&model.Dict{Key: key}).First(&m).Error; err != nil {
		return
	}

	var config struct {
		Type    string `json:"type"`
		Options []struct {
			Label string      `json:"label"`
			Value interface{} `json:"value"`
		}
	}
	if err = json.Unmarshal(m.Config, &config); err != nil {
		return
	}

	dictType = config.Type
	DictKeyType.Store(key, dictType)
	if dictType == "enum" {
		var values []interface{}
		for _, v := range config.Options {
			values = append(values, v.Value)
		}
		DictKeyValues.Store(key, values)
	}

	return
}

func enumContains(values []interface{}, value interface{}) bool {
	switch vv := value.(type) {
	case string, int, float64:
		index := interfaceIndexOf(values, vv)
		return index > -1

	case []interface{}:
		for _, v := range vv {
			if index := interfaceIndexOf(values, v); index == -1 {
				return false
			}
		}
		return true
	}

	return false
}

func interfaceIndexOf(values []interface{}, value interface{}) int {
	for idx, val := range values {
		v1, _ := json.Marshal(val)
		v2, _ := json.Marshal(value)
		if bytes.Equal(v1, v2) {
			return idx
		}
	}

	return -1
}

func stringIndexOf(values []string, value string) int {
	for index, val := range values {
		if val == value {
			return index
		}
	}

	return -1
}
