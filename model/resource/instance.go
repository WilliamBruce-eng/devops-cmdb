package resource

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strings"

	"Micro/model"
	cm "cmdb/model"

	"github.com/go-playground/validator"
	"github.com/jinzhu/gorm"
	"github.com/lib/pq"
)

// 资源实例
type Instance struct {
	ID      int             `json:"id" gorm:"primary_key;not null"`
	ModelId int             `json:"model_id" gorm:"type:int;not null;default:0" binding:"required"` // 资源模型ID
	Meta    json.RawMessage `json:"meta" gorm:"type:jsonb;not null;default:'{}'"`                   // 实例数据：{key:value}

	Data        map[string]interface{} `json:"data" gorm:"-"`         // key转换为field后的数据
	IP          string                 `json:"ip" gorm:"-"`           // ChatOps查询用
	RelationIds pq.Int64Array          `json:"relation_ids" gorm:"-"` // 关联实例ID列表

	// 附加信息
	Additional map[string]interface{} `json:"additional" gorm:"-"` // 存放实例关联数据

	model.BaseModel
}

// Validate the fields.
func (m *Instance) Validate() error {
	validate := validator.New()
	return validate.Struct(m)
}

func (m *Instance) FormatMeta(db *gorm.DB, format string, rm Model) {
	var attr struct {
		FormDesc map[string]struct {
			Field        string `json:"field"`
			IsCombine    bool   `json:"isCombine"`
			CombineRules []struct {
				Type   string   `json:"type"`
				Fields []string `json:"fields"` // type == 'relation'
				Left   string   `json:"left"`   // type == 'isNil'
				Right  string   `json:"right"`  // type == 'isNil'
				Value  string   `json:"value"`  // type == 'itself' || 'text'
			} `json:"combineRules"`
		}
	}
	var meta map[string]interface{}

	json.Unmarshal(rm.Attribute, &attr)
	json.Unmarshal(m.Meta, &meta)

	data := make(map[string]interface{})
	for k, v := range attr.FormDesc {
		// 判断是否为组合字段
		if v.IsCombine {
			var values []string
			for _, rule := range v.CombineRules {
				switch rule.Type {
				case "itself":
					value := handleValue(meta[rule.Value])
					values = append(values, value)

				case "relation":
					ids := strings.Split(rule.Fields[0], ":")
					key := rule.Fields[1]

					// 获取关联资源ID
					var mr ModelRelation
					if err := db.Where("id = ?", ids[0]).First(&mr).Error; err != nil {
						continue
					}
					var instanceId int
					var ir InstanceRelation
					if rm.ID == mr.Source {
						if err := db.Where(&InstanceRelation{Relation: mr.ID, Source: m.ID}).First(&ir).Error; err != nil {
							continue
						}
						instanceId = ir.Target
					} else {
						if err := db.Where(&InstanceRelation{Relation: mr.ID, Target: m.ID}).First(&ir).Error; err != nil {
							continue
						}
						instanceId = ir.Source
					}
					var meta struct {
						Value interface{} `json:"value"`
					}
					if err := db.Raw("select meta->>? as value from cmdb_instances where id = ?", key, instanceId).Scan(&meta).Error; err != nil {
						continue
					}
					value := handleValue(meta.Value)
					values = append(values, value)

				case "isNil":
					value := handleValue(meta[rule.Left])
					if value == "<nil>" || value == "" {
						value = handleValue(meta[rule.Right])
					}
					values = append(values, value)

				case "text":
					values = append(values, rule.Value)
				}
			}
			if format == "key" {
				data[k] = strings.Join(values, "")
			} else {
				// 转换meta（key <=> field）
				data[v.Field] = strings.Join(values, "")
			}
		} else {
			if format == "key" {
				data[k] = meta[k]
			} else {
				// 转换meta（key <=> field）
				data[v.Field] = meta[k]
			}
		}
	}

	// 新增不在key_xxxxxx中的字段
	for k := range meta {
		var isHas bool
		for kk := range attr.FormDesc {
			if kk == k {
				isHas = true
				break
			}
		}
		if !isHas {
			data[k] = meta[k]
		}
	}

	data["id"] = m.ID
	data["model_id"] = rm.ID
	data["model_key"] = rm.Key
	data["model_name"] = rm.Name
	data["created_at"] = m.CreatedAt
	data["created_by"] = m.CreatedBy
	data["updated_at"] = m.UpdatedAt
	data["updated_by"] = m.UpdatedBy

	// 唯一标识（实例名__label__）
	data["__label__"] = GetInstanceLabel(db, rm.ID, m.ID, rm.Label, m.Meta)

	// 赋值
	m.Data = data
}

// 获取实例名(__label__)
func GetInstanceLabel(db *gorm.DB, modelId, instanceId int, labelRaw, metaRaw json.RawMessage) string {
	var label struct {
		Rules []struct {
			Type   string   `json:"type"`
			Value  string   `json:"value"`
			Fields []string `json:"fields"`
		} `json:"rules"`
		Value string `json:"value"`
	}
	var meta map[string]interface{}
	json.Unmarshal(labelRaw, &label)
	json.Unmarshal(metaRaw, &meta)

	var values []string
	for _, rule := range label.Rules {
		switch rule.Type {
		case "itself":
			value := handleValue(meta[rule.Value])
			values = append(values, value)

		case "relation":
			ids := strings.Split(rule.Fields[0], ":")
			key := rule.Fields[1]

			// 获取关联资源ID
			var mr ModelRelation
			if err := db.Where("id = ?", ids[0]).First(&mr).Error; err != nil {
				continue
			}
			var relInstanceId int
			var ir InstanceRelation
			if mr.Source == modelId {
				if err := db.Where(&InstanceRelation{Relation: mr.ID, Source: instanceId}).First(&ir).Error; err != nil {
					continue
				}
				relInstanceId = ir.Target
			} else {
				if err := db.Where(&InstanceRelation{Relation: mr.ID, Target: instanceId}).First(&ir).Error; err != nil {
					continue
				}
				relInstanceId = ir.Source
			}
			var meta struct {
				Value interface{} `json:"value"`
			}
			if err := db.Raw("select meta->>? as value from cmdb_instances where id = ?", key, relInstanceId).Scan(&meta).Error; err != nil {
				continue
			}
			value := handleValue(meta.Value)
			values = append(values, value)

		case "text":
			values = append(values, rule.Value)
		}
	}

	return strings.Join(values, "")
}

// 实例属性值处理（array数组值处理为“v1,v2”string类型）
func handleValue(value interface{}) (result string) {
	if value == nil {
		return "<nil>"
	}

	if reflect.TypeOf(value).Kind() == reflect.Slice {
		values := value.([]interface{})
		var results []string
		for _, vv := range values {
			results = append(results, fmt.Sprintf("%v", vv))
		}
		result = strings.Join(results, ",")
	} else {
		result = fmt.Sprint(value)
	}

	return
}

func (m *Instance) HandleInstanceIp(tx *gorm.DB, ddl string, rm Model) error {
	if ddl == "delete" {
		// 释放实例下所有IP
		/* if err := tx.Model(&model.NetIpUsage{}).Delete(&model.NetIpUsage{}, &model.NetIpUsage{InstanceId: m.ID}).Error; err != nil {
			return errors.New("释放实例下所有IP时出错：" + err.Error())
		}
		return nil */
	}

	var d cm.Dict
	if err := tx.Where(&cm.Dict{Key: "ip_type"}).First(&d).Error; err != nil {
		return err
	}
	var config struct {
		Options []struct {
			Value string `json:"value"`
			Label string `json:"label"`
		}
	}
	json.Unmarshal(d.Config, &config)

	var meta map[string]interface{}
	json.Unmarshal(m.Meta, &meta)

	// key-field对应关系
	rm.SetMapping()

	var ips []string
	for _, option := range config.Options {
		var key = rm.Mapping["f2k"][option.Value]
		if value, ok := meta[key]; ok {
			ips = append(ips, value.(string))
		}
	}

	/* var il []NetIpUsage
	switch ddl {
	case "create":
		// 判断IP地址是否被占用
		if err := tx.Model(&NetIpUsage{}).Where("address in (?) and state = 2", ips).Find(&il).Error; err != nil {
			return errors.New("判断IP地址是否被占用时出错：" + err.Error())
		}
		fmt.Println(il)
		if len(il) > 0 {
			var used string
			for _, ip := range il {
				used += ip.Address
			}
			fmt.Println("used", used)
			return errors.New("IP已被占用：" + used)
		}

		// 更新IP使用关系和状态
		if err := tx.Model(&NetIpUsage{}).Where("address in (?)", ips).
			Updates(map[string]interface{}{"instance_id": m.ID, "state": 2}).Error; err != nil {
			return errors.New("更新IP使用关系和状态时出错：" + err.Error())
		}

	case "update":
		// 判断IP地址是否被占用
		if err := tx.Model(&NetIpUsage{}).Where("address in (?) and instance_id <> ? and state = 2", ips, m.ID).Find(&il).Error; err != nil {
			return errors.New("判断IP地址是否被占用时出错：" + err.Error())
		}
		if len(il) > 0 {
			var used string
			for _, ip := range il {
				used += ip.Address
			}
			return errors.New("IP已被占用：" + used)
		}

		// 获取实例所有IP地址
		if err := tx.Model(&NetIpUsage{}).Where(&NetIpUsage{InstanceId: m.ID}).Find(&il).Error; err != nil {
			return errors.New("获取实例所有IP地址时出错：" + err.Error())
		}
		var useds []string
		for _, ip := range il {
			useds = append(useds, ip.Address)
		}

		// 更新IP使用关系和状态
		if err := tx.Model(&NetIpUsage{}).Where("address in (?) and state = 1", ips).
			Updates(map[string]interface{}{"instance_id": m.ID, "state": 2}).Error; err != nil {
			return errors.New("更新IP使用关系和状态时出错：" + err.Error())
		}
		if err := tx.Model(&NetIpUsage{}).Where("address not in (?) and address in (?)", ips, useds).
			Updates(map[string]interface{}{"instance_id": 0, "state": 1}).Error; err != nil {
			return errors.New("更新IP使用关系和状态时出错：" + err.Error())
		}
	} */

	return nil
}
