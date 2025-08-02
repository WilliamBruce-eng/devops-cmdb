package model

import (
	"encoding/json"

	"Micro/model"

	"github.com/go-playground/validator"
)

// 应用配置
type Acm struct {
	ID          int             `json:"id" gorm:"primary_key;not null"`
	AppId       int    					`json:"app_id" gorm:"type:integer;not null;default:0;unique_index:uni_cmdb_acms" binding:"required"` 		// 应用ID
	Name        string          `json:"name" gorm:"type:varchar(50);not null;default:'';unique_index:uni_cmdb_acms" binding:"required"` // 名称
	Description string          `json:"description" gorm:"type:varchar(500);not null;default:''"`                   										// 描述
	Path 				string 					`json:"path" gorm:"type:varchar(100);not null;default:''" binding:"required"`       										// 配置文件路径
	Filename 		string 					`json:"filename" gorm:"type:varchar(100);not null;default:''" binding:"required"` 											// 配置文件名
	Type		 		string 					`json:"type" gorm:"type:varchar(10);not null;default:'yaml'" binding:"required"` 												// 配置格式
	Content 		string 					`json:"content" gorm:"type:varchar(65535);not null;default:''" binding:"required"` 											// 配置内容
	Params      json.RawMessage `json:"params" gorm:"type:jsonb;not null;default:'[]'"`                             										// 配置参数

	model.BaseModel
}

// Validate the fields.
func (m *Acm) Validate() error {
	validate := validator.New()
	return validate.Struct(m)
}
