package model

import "encoding/json"

type JmsSync struct {
	ID         int             `json:"id" gorm:"primary_key;not null"`
	Type       string          `json:"type" gorm:"type:varchar(100);not null;default:''"`    // 类型
	InstanceId int             `json:"instance_id" gorm:"type:integer;not null;default:0"`   // 实例ID
	NodeId     string          `json:"node_id" gorm:"type:varchar(100);not null;default:''"` // jumpserver节点ID
	Name       string          `json:"name" gorm:"type:varchar(100);not null;default:''"`    // jumpserver节点名称
	IP         string          `json:"ip" gorm:"type:varchar(50);not null;default:''"`       // IP地址
	Port       string          `json:"port" gorm:"type:varchar(10);not null;default:''"`     // 端口
	OS         string          `json:"os" gorm:"type:varchar(50);not null;default:''"`       // 操作系统
	Message    json.RawMessage `json:"message" gorm:"type:jsonb;not null;default:'{}'"`      // 错误信息
}
