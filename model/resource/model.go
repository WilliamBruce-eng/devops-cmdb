package resource

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"Micro/model"
	"cmdb/model/governance"
	"cmdb/utils/util"

	"github.com/go-playground/validator"
	"github.com/jinzhu/gorm"
	"github.com/lib/pq"
)

// 资源模型
type Model struct {
	ID            int             `json:"id" gorm:"primary_key;not null"`
	ParentId      int             `json:"parent_id" gorm:"type:int;not null;default:-1" binding:"required"`           // 父节点
	Key           string          `json:"key" gorm:"type:varchar(20);not null;default:'';unique" binding:"required"`  // 模型Key
	Name          string          `json:"name" gorm:"type:varchar(50);not null;default:'';unique" binding:"required"` // 模型名称
	Icon          string          `json:"icon" gorm:"type:varchar(20);not null;default:''" binding:"required"`        // 图标
	Ports         pq.StringArray  `json:"ports" gorm:"type:varchar[];not null;default:array[]::varchar[]"`            // 资源对应的端口，用于资源扫描
	Sort          int             `json:"sort" gorm:"type:integer;not null;default:0"`                                // 排序（树）
	Relationships pq.Int64Array   `json:"relationships" gorm:"type:integer[];not null;default:array[]::integer[]"`    // 关联资源（用于资源管理页面）
	Plugin        json.RawMessage `json:"plugin" gorm:"type:jsonb;not null;default:'{}'"`                             // 功能插件
	Owner         string          `json:"owner" gorm:"type:varchar(50);not null;default:''"`                          // 模型Owner

	// 模型属性相关配置
	Attribute  json.RawMessage `json:"attribute" gorm:"-"`  // 属性定义
	Label      json.RawMessage `json:"label" gorm:"-"`      // 唯一标识字段配置
	Filters    json.RawMessage `json:"filters" gorm:"-"`    // 高级筛选字段
	Sources    int             `json:"sources" gorm:"-"`    // 数据来源数量（每个模型可以有多个数据来源，如MySQL实例有RDS、DRDS等来源）
	Collectors json.RawMessage `json:"collectors" gorm:"-"` // 自动采集配置
	Versions   []int           `json:"versions" gorm:"-"`   // 所有版本列表
	Release    int             `json:"release" gorm:"-"`    // 发布版本
	Version    int             `json:"version" gorm:"-"`    // 最大版本
	Comment    string          `json:"comment" gorm:"-"`    // 修改原因

	// Attribute已存在的key列表，用于检查唯一性
	ExistedKeys []string `json:"-" gorm:"-"`

	// 处理后数据
	ParentKey      string                       `json:"parent_key" gorm:"-"`      // 父节点Key
	ParentName     string                       `json:"parent_name" gorm:"-"`     // 父节点名称（资源分类）
	Children       []*Model                     `json:"children" gorm:"-"`        // 子节点
	CollectorItems []map[string]interface{}     `json:"collector_items" gorm:"-"` // 模型对应的采集器
	Relations      []map[string]interface{}     `json:"relations" gorm:"-"`       // 关联资源信息
	Mapping        map[string]map[string]string `json:"mapping" gorm:"-"`         // 映射：{k2f: 'key->field', f2k: 'field->key', k2l: 'key->label'}

	model.BaseModel
}

// 模型属性相关配置（有版本概念）
type ModelConfig struct {
	ID         int             `json:"id" gorm:"primary_key;not null"`
	ModelId    int             `json:"model_id" gorm:"type:int;not null;default:0" binding:"required"`       // 资源模型ID
	Attribute  json.RawMessage `json:"attribute" gorm:"type:jsonb;not null;default:'{}'" binding:"required"` // 属性定义
	Label      json.RawMessage `json:"label" gorm:"type:jsonb;not null;default:'{}'" binding:"required"`     // 唯一标识字段配置
	Filters    json.RawMessage `json:"filters" gorm:"type:jsonb;not null;default:'[]'"`                      // 高级筛选字段
	Sources    int             `json:"sources" gorm:"type:smallint;not null;default:1"`                      // 数据来源数量（每个模型可以有多个数据来源，如MySQL实例有RDS、DRDS等来源）
	Collectors json.RawMessage `json:"collectors" gorm:"type:jsonb;not null;default:'[]'"`                   // 自动采集配置
	Version    int             `json:"version" gorm:"type:smallint;not null;default:1"`                      // 版本
	Comment    string          `json:"comment" gorm:"type:varchar(500);not null;default:''"`                 // 备注说明
	Release    bool            `json:"release" gorm:"type:boolean;not null;default:false"`                   // 是否发布

	model.BaseModel
}

// Validate the fields.
func (m *Model) Validate() error {
	validate := validator.New()
	return validate.Struct(m)
}

// 生成模型树
func GenerateModelTree(ml []*Model) []*Model {
	var routes = make([]*Model, 0)
	// 根节点（parent_id=-1）
	for _, m := range ml {
		if m.ParentId == -1 {
			treeNode := m
			// 递归获取子节点
			recursiveModelChildren(m.ID, ml, treeNode)

			// 可以存在多个一级节点
			routes = append(routes, treeNode)
		}
	}

	return routes
}

// 递归获取子节点
func recursiveModelChildren(pId int, ml []*Model, treeNode *Model) {
	// 根据父节点pId查询，获取相应的子节点信息
	for _, m := range ml {
		if m.ParentId == pId {
			m.ParentKey = treeNode.Key
			m.ParentName = treeNode.Name
			child := m
			treeNode.Children = append(treeNode.Children, child)
			// 递归
			recursiveModelChildren(m.ID, ml, child)
		}
	}
}

// 获取key/field映射关系
func (m *Model) SetMapping() {
	var k2f = make(map[string]string)
	var k2l = make(map[string]string)
	var f2k = make(map[string]string)
	var mapping = make(map[string]map[string]string)
	var attr struct {
		FormDesc map[string]struct {
			Field string `json:"field"`
			Label string `json:"label"`
		} `json:"formDesc"`
	}

	json.Unmarshal(m.Attribute, &attr)
	for k, v := range attr.FormDesc {
		k2f[k] = v.Field
		k2l[k] = v.Label
		f2k[v.Field] = k
	}
	mapping["k2f"] = k2f
	mapping["k2l"] = k2l
	mapping["f2k"] = f2k
	m.Mapping = mapping
}

// 获取模型对应的所有采集器
func (m *Model) GetCollectors(tx *gorm.DB) error {
	// 采集器ID列表
	var ids []int
	var attr struct {
		FormDesc map[string]struct {
			DataSource struct {
				Method    int `json:"method"`
				Collector struct {
					ID int `json:"id"`
				} `json:"collector"`
			} `json:"dataSource"`
		} `json:"formDesc"`
	}

	json.Unmarshal(m.Attribute, &attr)
	for _, v := range attr.FormDesc {
		if v.DataSource.Method == 3 {
			ids = append(ids, v.DataSource.Collector.ID)
		}
	}

	// 获取采集器列表
	if len(ids) > 0 {
		var cil []governance.Collector
		if err := tx.Model(&governance.Collector{}).Where("id in (?)", ids).Find(&cil).Error; err != nil {
			return errors.New("获取模型对应的采集器出错：" + err.Error())
		}
		for _, ci := range cil {
			m.CollectorItems = append(m.CollectorItems, map[string]interface{}{
				"id":   ci.ID,
				"name": ci.Name,
			})
		}
	}

	return nil
}

// 检查attribute key是否有重复
// 若有则减10年后再次判断，直到不重复为止，确保key唯一
func (m *Model) CheckKeys(tx *gorm.DB) (err error) {
	var attr struct {
		FormDesc      map[string]interface{} `json:"formDesc"`
		Inline        bool                   `json:"inline"`
		LabelPosition string                 `json:"labelPosition"`
		LabelWidth    int                    `json:"labelWidth"`
		MultUniques   []interface{}          `json:"multUniques"`
		Order         []string               `json:"order"`
	}
	if err = json.Unmarshal(m.Attribute, &attr); err != nil {
		err = errors.New("解析attribute失败：" + err.Error())
		return
	}

	var newKeys []string
	if len(m.ExistedKeys) > 0 {
		var arr = util.String{Array: m.ExistedKeys}
		for _, key := range attr.Order {
			if index := arr.IndexOf(key); index == -1 {
				newKeys = append(newKeys, key)
			}
		}
	} else {
		newKeys = attr.Order
	}

	for index, key := range newKeys {
		newKey, err1 := checkAndGetUniqueKey(tx, key)
		if err1 != nil {
			err = errors.New("检查key唯一性失败：" + err1.Error())
			return
		}

		if key != newKey {
			attr.FormDesc[newKey] = attr.FormDesc[key]
			delete(attr.FormDesc, key)
			attr.Order[index] = newKey
		}
	}
	m.Attribute, err = json.Marshal(attr)

	return
}

// 检查key唯一性
func checkAndGetUniqueKey(tx *gorm.DB, key string) (string, error) {
	var cnt int
	var where = fmt.Sprintf("(attribute->>'order')::jsonb @> '[\"%s\"]'", key)
	if err := tx.Model(&ModelConfig{}).Where(where).Count(&cnt).Error; err != nil {
		return key, err
	}

	if cnt > 0 {
		time.Sleep(1 * time.Microsecond)
		newKey := fmt.Sprintf("key_%d", time.Now().UnixNano()/1e6-10*365*24*3600*1000)
		checkAndGetUniqueKey(tx, newKey)
	}

	return key, nil
}

// 校验跨资源联合唯一配置合规性
func ValidateMultUniquesConfig() {
	// TODO
}
