package resource

import (
	"Micro/model"
	"encoding/json"

	"github.com/go-playground/validator"
)

// 资源模型关系
type ModelRelation struct {
	ID      int             `json:"id" gorm:"primary_key;not null"`
	Source  int             `json:"source" gorm:"type:integer;not null;default:0;unique_index:uni_m_s_t" binding:"required"` // 源资源模型ID
	Target  int             `json:"target" gorm:"type:integer;not null;default:0;unique_index:uni_m_s_t" binding:"required"` // 目标资源模型ID
	Mapping int             `json:"mapping" gorm:"type:integer;not null;default:0" binding:"required"`                       // 关联方向：1 一对一，2 一对多，3 多对一，4 多对多
	Rules   json.RawMessage `json:"rules" gorm:"type:jsonb;not null;default:'[]'"`                                           // 关联规则
	Quality bool            `json:"quality" gorm:"type:boolean;not null;default:true"`                                       // 数据质量检查（避免出现孤儿资源）

	model.BaseModel
}

// Validate the fields.
func (m *ModelRelation) Validate() error {
	validate := validator.New()
	return validate.Struct(m)
}
