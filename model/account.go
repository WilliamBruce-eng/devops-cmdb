package model

import (
	"Micro/model"

	"github.com/go-playground/validator"
)

// 资源账号
type Account struct {
	ID     int    `json:"id" gorm:"primary_key;not null"`
	Key    string `json:"key" gorm:"type:varchar(30);not null;default:'';unique" binding:"required"`  // Key，唯一标识
	Name   string `json:"name" gorm:"type:varchar(50);not null;default:'';unique" binding:"required"` // 名称
	Type   string `json:"type" gorm:"type:varchar(20);not null;default:''" binding:"required"`        // 类型
	Config string `json:"config" gorm:"type:text;not null;default:''" binding:"required"`             // 配置，加密存储

	model.BaseModel
}

// Validate the fields.
func (m *Account) Validate() error {
	validate := validator.New()
	return validate.Struct(m)
}
