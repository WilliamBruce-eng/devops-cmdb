package api

import (
	"encoding/json"
	"net/http"
	"strings"

	"Micro/plugin/errno"
	"Micro/v"
	"cmdb/model/resource"
	"cmdb/orm"

	"github.com/gin-gonic/gin"
)

type category struct {
	ID        int             `json:"id" gorm:"primary_key;not null"`
	TypeID    int             `json:"type_id" gorm:"type:int;not null;default:-1" binding:"required"`             // 模型分类ID
	Key       string          `json:"key" gorm:"type:varchar(20);not null;default:''"`                            // 模型Key
	Name      string          `json:"name" gorm:"type:varchar(50);not null;default:'';unique" binding:"required"` // 模型名称
	Icon      string          `json:"icon" gorm:"type:varchar(20);not null;default:''" binding:"required"`        // 图标
	Attribute json.RawMessage `json:"attribute" gorm:"type:jsonb;not null;default:'{}'"`                          // 属性
	Label     json.RawMessage `json:"label" gorm:"type:jsonb;not null;default:'{}'"`                              // 唯一性标识字段
	Plugin    json.RawMessage `json:"plugin" gorm:"type:jsonb;not null;default:'{}'"`                             // 功能插件
	Topos     json.RawMessage `json:"topos" gorm:"type:jsonb;not null;default:'[]'"`                              // 拓扑对象
	Precises  json.RawMessage `json:"precises" gorm:"type:jsonb;not nnull;default:'[]'"`                          // 高级筛选字段
	Sort      int             `json:"sort" gorm:"type:integer;not null;default:0"`                                // 排序
}

type desc struct {
	Name       string                 `json:"name"`
	Type       string                 `json:"type"`
	Field      string                 `json:"field"`
	Label      string                 `json:"label"`
	Rules      []string               `json:"rules"`
	Layout     int                    `json:"layout"`
	Default    interface{}            `json:"default"`
	Required   bool                   `json:"required"`
	DataSource map[string]int         `json:"dataSource"`
	Validators []string               `json:"validators"`
	Attrs      map[string]interface{} `json:"attrs"`
}

type desc2 struct {
	Name                 string                 `json:"name"`
	Type                 string                 `json:"type"`
	Field                string                 `json:"field"`
	Label                string                 `json:"label"`
	Rules                []string               `json:"rules"`
	Layout               int                    `json:"layout"`
	Default              interface{}            `json:"default"`
	Required             bool                   `json:"required"`
	DataSource           map[string]int         `json:"dataSource"`
	Validators           []string               `json:"validators"`
	Attrs                map[string]bool        `json:"attrs"`
	Options              interface{}            `json:"options"`
	IsOptions            bool                   `json:"isOptions"`
	OptionsConfig        map[string]interface{} `json:"optionsConfig"`
	OptionsLinkageFields []string               `json:"optionsLinkageFields"`
}

func ImportModels(c *gin.Context) {
	var mcl []category
	if err := orm.DB.Find(&mcl).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	for index, mc := range mcl {
		var attr struct {
			Desc map[string]struct {
				Default  interface{} `json:"default"`
				Required bool        `json:"required"`
				Key      string      `json:"key"`
				Type     string      `json:"type"`
				Label    string      `json:"label"`
				Options  interface{} `json:"options"`
			} `json:"desc"`
		}
		json.Unmarshal(mc.Attribute, &attr)

		var mcLabel struct {
			Fields    []string `json:"fields"`
			Delimiter string   `json:"delimiter"`
		}
		json.Unmarshal(mc.Label, &mcLabel)

		var mcPrecises []string
		json.Unmarshal(mc.Precises, &mcPrecises)

		var fields []string
		var precises []string
		var order []string
		var formDesc = make(map[string]interface{})
		for k, v := range attr.Desc {
			var key = "key_" + strings.Split(v.Key, "_")[1]
			for _, field := range mcLabel.Fields {
				if field == k {
					fields = append(fields, key)
				}
			}
			for _, field := range mcPrecises {
				if field == k {
					precises = append(precises, key)
				}
			}
			order = append(order, key)
			var typ = v.Type
			switch v.Type {
			case "date":
				typ = "date-picker"
				formDesc[key] = desc{
					Name:     "日期时间&范围",
					Type:     typ,
					Field:    k,
					Label:    v.Label,
					Rules:    []string{},
					Layout:   12,
					Default:  v.Default,
					Required: v.Required,
					DataSource: map[string]int{
						"method": 1,
					},
					Validators: []string{},
					Attrs: map[string]interface{}{
						"type": "date",
					},
				}
			case "textarea":
				typ = "input"
				formDesc[key] = desc{
					Name:     "输入框",
					Type:     typ,
					Field:    k,
					Label:    v.Label,
					Rules:    []string{},
					Layout:   12,
					Default:  v.Default,
					Required: v.Required,
					DataSource: map[string]int{
						"method": 1,
					},
					Validators: []string{},
					Attrs: map[string]interface{}{
						"type": "textarea",
					},
				}
			case "originSearch", "selectSearch", "checkbox":
				typ = "select"
				formDesc[key] = desc2{
					Name:     "下拉选择器",
					Type:     typ,
					Field:    k,
					Label:    v.Label,
					Rules:    []string{},
					Layout:   12,
					Default:  v.Default,
					Required: v.Required,
					DataSource: map[string]int{
						"method": 1,
					},
					Validators: []string{},
					Attrs: map[string]bool{
						"remote":     false,
						"multiple":   false,
						"clearable":  true,
						"filterable": true,
					},
					Options:   v.Options,
					IsOptions: true,
					OptionsConfig: map[string]interface{}{
						"type":   "static",
						"dictId": nil,
					},
					OptionsLinkageFields: []string{},
				}
			case "number":
				formDesc[key] = desc{
					Name:     "数字",
					Type:     typ,
					Field:    k,
					Label:    v.Label,
					Rules:    []string{},
					Layout:   12,
					Default:  v.Default,
					Required: v.Required,
					DataSource: map[string]int{
						"method": 1,
					},
					Validators: []string{},
					Attrs:      map[string]interface{}{},
				}
			default:
				formDesc[key] = desc{
					Name:     "输入框",
					Type:     typ,
					Field:    k,
					Label:    v.Label,
					Rules:    []string{},
					Layout:   12,
					Default:  v.Default,
					Required: v.Required,
					DataSource: map[string]int{
						"method": 1,
					},
					Validators: []string{},
					Attrs:      map[string]interface{}{},
				}
			}
		}

		var newAttr = struct {
			Order         []string               `json:"order"`
			Inline        bool                   `json:"inline"`
			FormDesc      map[string]interface{} `json:"formDesc"`
			Constraint    []string               `json:"constraint"`
			LabelWidth    int                    `json:"labelWidth"`
			MultUniques   []string               `json:"multUniques"`
			LabelPosition string                 `json:"labelPosition"`
		}{
			Order:         order,
			Inline:        true,
			FormDesc:      formDesc,
			Constraint:    []string{},
			LabelWidth:    100,
			MultUniques:   []string{},
			LabelPosition: "right",
		}
		attrb, _ := json.Marshal(newAttr)

		var plugin = struct {
			Tree      []string               `json:"tree"`
			Addition  map[string]interface{} `json:"addition"`
			Warehouse []string               `json:"warehouse"`
		}{
			Tree:      []string{"resource"},
			Addition:  map[string]interface{}{},
			Warehouse: []string{"instance"},
		}
		pluginb, _ := json.Marshal(plugin)

		var label = struct {
			Fields    []string `json:"fields"`
			Delimiter string   `json:"delimiter"`
		}{
			Fields:    fields,
			Delimiter: mcLabel.Delimiter,
		}
		labelb, _ := json.Marshal(label)

		precisesb, _ := json.Marshal(precises)

		var rm = resource.Model{
			ParentId:  mc.TypeID,
			Key:       mc.Key,
			Name:      mc.Name,
			Icon:      mc.Icon,
			Label:     labelb,
			Attribute: attrb,
			Plugin:    pluginb,
			Filters:   precisesb,
			Sort:      index,
		}
		if err := orm.DB.Create(&rm).Error; err != nil {
			errno.Abort(v.ErrDatabase, err, c)
			return
		}
	}

	c.String(http.StatusOK, "OK")
}
