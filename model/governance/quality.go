package governance

import (
	"Micro/model"
	"encoding/json"
	"time"

	"github.com/go-playground/validator"
)

// 检查周期
type QualitySetting struct {
	ID        int    `json:"id" gorm:"primary_key;not null"`
	Retention int    `json:"retention" gorm:"type:integer;not null;default:30" binding:"required"`              // 数据保留时间（单位：天）
	CheckTime string `json:"check_time" gorm:"type:varchar(20);not null;default:'06:00:00'" binding:"required"` // 检查时间（每天）
	EntryId   int    `json:"entry_id" gorm:"type:integer;not null;default:0"`                             			// 定时任务ID

	model.BaseModel
}

// 检查结果
type QualityResult struct {
	ID         int             `json:"id" gorm:"primary_key;not null"`
	EntryId    int             `json:"entry_id" gorm:"type:integer;not null;default:0"`                       // Cron定时任务EntryId
	ModelId    int             `json:"model_id" gorm:"type:integer;not null;default:0"`                       // 资源模型ID
	InstanceId int             `json:"instance_id" gorm:"type:integer;not null;default:0"`                    // 实例ID
	Detail     json.RawMessage `json:"detail" gorm:"type:jsonb;not null;default:'{}'"`                        // 结果信息：{key:label}
	Rule       string          `json:"rule" gorm:"type:varchar(100);not null;default:''"`                     // 规则名称，如必填、唯一等
	Message    string          `json:"message" gorm:"type:varchar(10000);not null;default:''"`                // 补充信息
	Date       time.Time       `json:"date" gorm:"type:date;not null;default:current_date;index:"`            // 检查日期
	Time       time.Time       `json:"time" gorm:"type:time without time zone;not null;default:current_time"` // 检查时间
}

// Validate the fields.
func (m *QualitySetting) Validate() error {
	validate := validator.New()
	return validate.Struct(m)
}
