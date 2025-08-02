package model

import (
	"encoding/json"

	"Micro/model"

	"github.com/go-playground/validator"
)

// 数据字典
type Dict struct {
	ID          int             `json:"id" gorm:"primary_key;not null"`
	Key         string          `json:"key" gorm:"type:varchar(30);not null;default:'';unique" binding:"required"`  // Key
	Name        string          `json:"name" gorm:"type:varchar(50);not null;default:'';unique" binding:"required"` // 名称
	Description string          `json:"description" gorm:"type:varchar(500);not null;default:''"`                   // 描述
	Inbuilt     bool            `json:"inbuilt" gorm:"type:boolean;not null;default:false"`                         // 系统内置（不允许修改name和field、删除）
	Config      json.RawMessage `json:"config" gorm:"type:json;not null;default:'{}'"`                              // 数据项配置

	model.BaseModel
}

// Validate the fields.
func (m *Dict) Validate() error {
	validate := validator.New()
	return validate.Struct(m)
}
