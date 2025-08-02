package resource

import (
	"Micro/model"
	"encoding/json"

	"github.com/go-playground/validator"
)

// 公共属性
type Public struct {
	ID     int             `json:"id" gorm:"primary_key;not null"`
	Source json.RawMessage `json:"source" gorm:"type:jsonb;not null;default:'{}'" binding:"required"` // 数据源
	Metas  json.RawMessage `json:"metas" gorm:"type:jsonb;not null;default:'[]'" binding:"required"`  // 公共属性内容：[{key:env,name:所属环境}]

	model.BaseModel
}

// Validate the fields.
func (m *Public) Validate() error {
	validate := validator.New()
	return validate.Struct(m)
}
