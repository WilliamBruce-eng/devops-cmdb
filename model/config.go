package model

import (
	"encoding/json"

	"Micro/model"

	"github.com/go-playground/validator"
)

// 配置
type Config struct {
	ID         int             `json:"id" gorm:"primary_key;not null"`
	Type       string          `json:"type" gorm:"type:varchar(20);not null;default:''" binding:"required"`
	Name       string          `json:"name" gorm:"type:varchar(100);not null;unique;default:''" binding:"required"`
	Categories json.RawMessage `json:"categories" gorm:"type:jsonb;not null;default:'[]'"`
	Filename   string          `json:"filename" gorm:"type:varchar(300);not null;default:''"`
	Content    string          `json:"content" gorm:"type:text;not null;default:''" binding:"required"`
	Params     json.RawMessage `json:"params" gorm:"type:json;not null;default:'[]'"`
	Status     string          `json:"status" gorm:"type:varchar(20);not null;default:''"`

	model.BaseModel
}

// Validate the fields.
func (u *Config) Validate() error {
	validate := validator.New()
	return validate.Struct(u)
}
