package resource

import (
	"Micro/model"

	"github.com/go-playground/validator"
)

// 资源实例关联关系
type InstanceRelation struct {
	ID       int `json:"id" gorm:"primary_key;not null"`
	Relation int `json:"relation" gorm:"type:integer;not null;default:0;unique_index:uni_i_r_s_t" binding:"required"` // model_relation_id
	Source   int `json:"source" gorm:"type:integer;not null;default:0;unique_index:uni_i_r_s_t" binding:"required"`   // 源实例ID
	Target   int `json:"target" gorm:"type:integer;not null;default:0;unique_index:uni_i_r_s_t" binding:"required"`   // 目标实例ID
	Origin   int `json:"origin" gorm:"type:integer;not null;default:1"`                                               // 来源于：1自动关联(数据采集)、2人为认定、3关联规则

	model.BaseModel
}

// Validate the fields.
func (m *InstanceRelation) Validate() error {
	validate := validator.New()
	return validate.Struct(m)
}
