package model

import (
	"encoding/json"

	"Micro/model"

	"github.com/go-playground/validator"
)

// 校验规则
type Validator struct {
	ID      int             `json:"id" gorm:"primary_key;not null"`
	Key     string          `json:"key" gorm:"type:varchar(20);not null;default:'';unique" validate:"min=1,max=20"`                   // Key
	Name    string          `json:"name" gorm:"type:varchar(20);not null;default:'';unique" validate:"min=1,max=20"`                  // 名称
	Message string          `json:"message" gorm:"type:varchar(300);not null;default:''" binding:"required" validate:"min=1,max=300"` // 错误提示信息
	Front   json.RawMessage `json:"front" gorm:"type:jsonb;not null;default:'{}'" binding:"required"`                                 // 前端校验配置
	Backend json.RawMessage `json:"backend" gorm:"type:jsonb;not null;default:'{}'" binding:"required"`                               // 后端校验配置

	model.BaseModel
}

// Validate the fields.
func (m *Validator) Validate() error {
	validate := validator.New()
	return validate.Struct(m)
}
