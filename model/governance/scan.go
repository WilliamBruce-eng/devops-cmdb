package governance

import (
	"encoding/json"

	"Micro/model"

	"github.com/go-playground/validator"
	"github.com/lib/pq"
)

// 扫描任务
type ScanTask struct {
	ID       int             `json:"id" gorm:"primary_key;not null"`
	Name     string          `json:"name" gorm:"type:varchar(50);not null;default:''" binding:"required"`                  // 任务名称
	Targets  pq.StringArray  `json:"targets" gorm:"type:varchar[];not null;default:array[]::varchar[]" binding:"required"` // 扫描范围
	Ports    pq.StringArray  `json:"ports" gorm:"type:varchar[];not null;default:array[]::varchar[]" binding:"required"`   // 扫描端口
	Protocol string          `json:"protocol" gorm:"type:varchar(10);not null;default:'TCP'"`                              // 扫描协议
	Progress json.RawMessage `json:"progress" gorm:"type:jsonb;not null;default:'{}'"`                                     // 扫描进度，格式为：{"percent":65.34,"eta":{"hours":0,"mins":0,"seconds":53},"syn":{"sent":128466,"total":196605,"remaining":68139},"found":7}
	Duration string          `json:"duration" gorm:"type:varchar(100);not null;default:''"`                                // 扫描时间，time.Duration
	State    string          `json:"state" gorm:"type:varchar(20);not null;default:'scanning'"`                            // 扫描状态：sanning扫描中、done扫描完成、cancel取消扫描

	Stats       interface{} `json:"stats" gorm:"-"`        // 扫描结果统计：{ Oracle: { ports: [1521], count: 10 }}
	HandleState interface{} `json:"handle_state" gorm:"-"` // 处理情况统计：{ pending: 10, imported: 20, ignored: 5 }

	model.BaseModel
}

// 扫描和处理结果
type ScanResult struct {
	ID            int    `json:"id" gorm:"primary_key;not null"`
	ScanTaskId    int    `json:"scan_task_id" gorm:"type:integer;not null;default:0" binding:"required"`    // 任务ID
	IP            string `json:"ip" gorm:"type:varchar(15);not null;default:''" binding:"required"`         // IP地址
	Port          int64  `json:"port" gorm:"type:integer;not null;default:0" binding:"required"`            // 端口号
	ModelId       int    `json:"model_id" gorm:"type:integer;not null;default:0"`                           // import资源模型ID
	CollectTaskId int    `json:"collect_task_id" gorm:"type:integer;not null;default:0" binding:"required"` // import任务ID
	Message       string `json:"message" gorm:"type:varchar(1000);not null;default:''"`                     // import报错信息
	State         string `json:"state" gorm:"type:varchar(20);not null;default:'pending'"`                  // 处理状态：pending待处理、importing正在导入、imported已导入、whiten（白名单）、failed导入失败

	Models []map[string]interface{} `json:"models" gorm:"-"` // 资源列表（一个端口有可能对应多个资源）：{ id: 1, name: '主机', icon: 'server' }
	Stats  interface{}              `json:"stats" gorm:"-"`  // 录入结果统计
}

// 已录入CMDB记录（每次扫描结果排除已经录入的IP和端口）
type ImportResult struct {
	ID      int    `json:"id" gorm:"primary_key;not null"`
	IP      string `json:"ip" gorm:"type:varchar(15);not null;default:''"`  // IP地址
	Port    int64  `json:"port" gorm:"type:integer;not null;default:0"`     // 端口号
	ModelId int    `json:"model_id" gorm:"type:integer;not null;default:0"` // import资源模型ID

	model.BaseModel
}

// Validate the fields.
func (m *ScanTask) Validate() error {
	validate := validator.New()
	return validate.Struct(m)
}
