package model

import (
	"Micro/model"

	"github.com/go-playground/validator"
	"github.com/lib/pq"
)

// 前端应用编译参数
type WebBuild struct {
	ID       int            `json:"id" gorm:"primary_key;not null"`
	Customer string         `json:"customer" gorm:"type:varchar(20);not null;default:'';unique_index:uni_cmdb_web_builds" binding:"required"`           // 客户
	Envs     pq.StringArray `json:"envs" gorm:"type:varchar[];not null;default:array[]::varchar[];unique_index:uni_cmdb_web_builds" binding:"required"` // 环境
	Params   string         `json:"params" gorm:"type:varchar(5000);not null;default:''" binding:"required"`                                            // 编译参数

	model.BaseModel
}

// Validate the fields.
func (m *WebBuild) Validate() error {
	validate := validator.New()
	return validate.Struct(m)
}
