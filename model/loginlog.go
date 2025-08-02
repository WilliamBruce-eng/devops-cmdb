package model

import (
	"time"

	"github.com/go-playground/validator"
	"github.com/jinzhu/gorm"
)

// 登录日志
type Loginlog struct {
	ID       int       `json:"id" gorm:"primary_key;not null"`                        // 主键
	Username string    `json:"username" gorm:"type:varchar(128);not null;default:''"` // 用户名
	Ipaddr   string    `json:"ipaddr" gorm:"type:varchar(255);not null;default:''"`   // IP地址
	Location string    `json:"location" gorm:"type:varchar(255);not null;default:''"` // 归属地
	Browser  string    `json:"browser" gorm:"type:varchar(255);not null;default:''"`  // 浏览器
	OS       string    `json:"os" gorm:"type:varchar(255);not null;default:''"`       // 系统
	Platform string    `json:"platform" gorm:"type:varchar(255);not null;default:''"` // 固件
	Remark   string    `json:"remark" gorm:"type:varchar(255);not null;default:''"`   // 备注
	Message  string    `json:"message" gorm:"type:varchar(255);not null;default:''"`  // 操作信息
	Status   string    `json:"status" gorm:"type:varchar(10);not null;default:'N'"`   // 状态：Y正常/N异常
	LoginAt  time.Time `json:"login_at" gorm:"type:timestamp;not null;default:now()"` // 登录时间

	DataScope string `json:"dataScope" gorm:"-"` // 数据
	Params    string `json:"params" gorm:"-"`    // 参数
}

// Validate the fields.
func (m *Loginlog) Validate() error {
	validate := validator.New()
	return validate.Struct(m)
}

// 记录登录日志
func (m *Loginlog) Create(tx *gorm.DB) (err error) {
	err = tx.Create(m).Error
	return
}
