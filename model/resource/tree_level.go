package resource

import (
	"encoding/json"

	"Micro/model"

	"github.com/go-playground/validator"
)

// 服务树层级
type TreeLevel struct {
	ID        int             `json:"id" gorm:"primary_key;not null"`
	Name      string          `json:"name" gorm:"type:varchar(100);not null;default:'';unique" binding:"required"`
	Value     json.RawMessage `json:"value" gorm:"type:jsonb;not null;default:'[]'" binding:"required"`
	IsDefault bool            `json:"is_default" gorm:"type:boolean;not null;default:false"`

	model.BaseModel
}

// Validate the fields.
func (m *TreeLevel) Validate() error {
	validate := validator.New()
	return validate.Struct(m)
}
