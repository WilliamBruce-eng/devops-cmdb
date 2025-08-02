package model

import (
	"Micro/model"

	"github.com/go-playground/validator"
	"github.com/lib/pq"
)

// 网段
type NetCidr struct {
	ID       int           `json:"id" gorm:"primary_key;not null"`
	Name     string        `json:"name" gorm:"type:varchar(20);not null;default:'';unique" binding:"required"`             // 网段名称
	Area     string        `json:"area" gorm:"type:varchar(20);not null;default:''" binding:"required"`                    // 所属区域
	Env      string        `json:"env" gorm:"type:varchar(20);not null;default:''" binding:"required"`                     // 所属环境
	Classify string        `json:"classify" gorm:"type:varchar(20);not null;default:''" binding:"required"`                // 业务类别
	ModelIds pq.Int64Array `json:"model_ids" gorm:"type:integer[];not null;default:array[]::integer[]" binding:"required"` // 适用资源（资源模型ID列表）

	SubnetData struct {
		Create   bool     `json:"create"`
		Name     string   `json:"name"`
		Vlan     string   `json:"vlan"`
		Reserves []string `json:"reserves"`
	} `json:"subnetData" gorm:"-"` // 子网信息

	model.BaseModel
}

// 子网
type NetSubnet struct {
	ID     int    `json:"id" gorm:"primary_key;not null"`
	CidrId int    `json:"cidr_id" gorm:"type:integer;not null;default:0" binding:"required"`         // 网段ID
	Name   string `json:"name" gorm:"type:varchar(20);not null;default:''unique" binding:"required"` // 子网名称
	Vlan   string `json:"vlan" gorm:"type:varchar(20);not null;default:''"`                          // VLAN或vSwitch

	Reserves []string `json:"reserves" gorm:"-"` // 保留地址

	model.BaseModel
}

// IP
type NetIp struct {
	ID       int    `json:"id" gorm:"primary_key;not null"`
	SubnetId int    `json:"subnet_id" gorm:"type:integer;not null;default:0" binding:"required"`                    // 子网ID
	Address  string `json:"address" gorm:"type:varchar(15);not null;default:'127.0.0.1';unique" binding:"required"` // IP地址
	Reserve  bool   `json:"reserve" gorm:"type:boolean;not null;default:false"`                                     // 保留地址
	State    string `json:"state" gorm:"type:varchar(20);not null;default:'unused'"`                                // IP使用状态：unused未使用、userd已使用、...

	InstanceIds []int `json:"instance_ids" gorm:"-"` // 关联资源实例ID列表
}

// IP使用记录
type NetIpUsage struct {
	ID         int `json:"id" gorm:"primary_key;not null"`
	IpId       int `json:"ip_id" gorm:"type:integer;not null;default:0;unique_index:uni_ip_usage"`       // IP ID
	InstanceId int `json:"instance_id" gorm:"type:integer;not null;default:0;unique_index:uni_ip_usage"` // 关联的资源实例ID
}

// Validate the fields.
func (m *NetCidr) Validate() error {
	validate := validator.New()
	return validate.Struct(m)
}

func (m *NetSubnet) Validate() error {
	validate := validator.New()
	return validate.Struct(m)
}

// Validate the fields.
func (m *NetIp) Validate() error {
	validate := validator.New()
	return validate.Struct(m)
}
