package model

import (
	"encoding/json"
	"time"

	"Micro/model"

	"github.com/go-playground/validator"
	"github.com/lib/pq"
)

// Vault策略
type VaultPolicy struct {
	ID    int    `json:"id" gorm:"primary_key;not null"`
	Name  string `json:"name" gorm:"type:varchar(100);not null;default:'';unique" binding:"required"` // 名称
	Rules string `json:"rules" gorm:"type:varchar(5000);not null;default:''" binding:"required"`      // 规则

	model.BaseModel
}

// 个人密码箱
type VaultPersonalSecret struct {
	ID          int             `json:"id" gorm:"primary_key;not null"`
	Title       string          `json:"title" gorm:"type:varchar(100);not null;default:'';index:uni_vault_personal_secrets" binding:"required"` // 标题
	Type        string          `json:"type" gorm:"type:varchar(20);not null;default:'';index:uni_vault_personal_secrets" binding:"required"`   // 类别
	Data        json.RawMessage `json:"data" gorm:"-" binding:"required"`                                                                       // 私密信息（不存数据库）
	Keys        pq.StringArray  `json:"keys" gorm:"type:varchar[];not null;default:array[]::varchar[]"`                                         // 私密信息key值列表
	Description string          `json:"description" gorm:"type:varchar(100);not null;default:''"`                                               // 备注
	Tags        pq.StringArray  `json:"tags" gorm:"type:varchar[];not null;default:array[]::varchar[]"`                                         // 标签
	Version     int             `json:"version" gorm:"type:integer;not null;default:1"`                                                         // 版本
	CreatedAt   time.Time       `json:"created_at" gorm:"type:timestamp without time zone;not null;default:now()"`                              // 创建时间
	CreatedBy   string          `json:"created_by" gorm:"type:varchar(50);not null;default:''"`                                                 // 创建人
}

// 项目方账号
type VaultCustomerAccount struct {
	ID          int             `json:"id" gorm:"primary_key;not null"`
	Customer    string          `json:"customer" gorm:"type:varchar(50);not null;default:''" binding:"required"` // 客户名称
	Name        string          `json:"name" gorm:"type:varchar(50);not null;default:''" binding:"required"`     // 系统名称
	Type        string          `json:"type" gorm:"type:varchar(20);not null;default:''" binding:"required"`     // 账号类别
	Data        json.RawMessage `json:"data" gorm:"-" binding:"required"`                                        // 账号信息（不存数据库）
	Keys        pq.StringArray  `json:"keys" gorm:"type:varchar[];not null;default:array[]::varchar[]"`          // 账号key值列表
	Description string          `json:"description" gorm:"type:varchar(100);not null;default:''"`                // 备注
	Admin       string          `json:"admin" gorm:"type:varchar(50);not null;default:''"`                       // 管理员

	Tokens int `json:"tokens" gorm:"-"` // Token数量

	model.BaseModel
}

// 项目方账号Token
type VaultCustomerToken struct {
	ID            int       `json:"id" gorm:"primary_key;not null"`
	AccountId     int       `json:"account_id" gorm:"type:integer;not null;default:0" binding:"required"`                   // 账号ID
	DisplayName   string    `json:"display_name" gorm:"type:varchar(100);not null;default:''"`                              // DisplayName
	ClientToken   string    `json:"client_token" gorm:"type:varchar(200);not null;default:''"`                              // Token
	Accessor      string    `json:"accessor" gorm:"type:varchar(100);not null;default:''"`                                  // Accessor
	LeaseDuration int       `json:"lease_duration" gorm:"type:integer;not null;default:300"`                                // LeaseDuration，单位：秒
	ExpiredAt     time.Time `json:"expired_at" gorm:"type:timestamp without time zone;not null;default:now()"`              // Token过期时间
	UsedAt        time.Time `json:"used_at" gorm:"type:timestamp without time zone;not null;default:'1970-01-01 00:00:00'"` // Token使用时间（只能使用一次）
}

// 数据库连接
type VaultDatabaseConnection struct {
	ID       int    `json:"id" gorm:"primary_key;not null"`
	Customer string `json:"customer" gorm:"type:varchar(20);not null;default:''" binding:"required"` // 项目（客户）
	Env      string `json:"env" gorm:"type:varchar(10);not null;default:''" binding:"required"`      // 环境
	Type     string `json:"type" gorm:"type:varchar(20);not null;default:''" binding:"required"`     // 数据库类型
	Host     string `json:"host" gorm:"type:varchar(50);not null;default:''" binding:"required"`     // host
	Port     int    `json:"port" gorm:"type:integer;not null;default:0" binding:"required"`          // port
	DbName   string `json:"db_name" gorm:"type:varchar(50);not null;default:''" binding:"required"`  // DB名称
	Username string `json:"username" gorm:"type:varchar(50);not null;default:''" binding:"required"` // 用户名
	Password string `json:"password" gorm:"type:varchar(50);not null;default:''" binding:"required"` // 密码

	model.BaseModel
}

// 数据库角色
type VaultDatabaseRole struct {
	ID                 int    `json:"id" gorm:"primary_key;not null"`
	ConnectionId       int    `json:"connection_id" gorm:"type:integer;not null;default:0" binding:"required"`             // 数据库连接ID
	Name               string `json:"name" gorm:"type:varchar(50);not null;default:''" binding:"required"`                 // 角色名称
	Type               string `json:"type" gorm:"type:varchar(10);not null;default:''" binding:"required"`                 // 类型: static、dynamic
	CreationStatements string `json:"creation_statements" gorm:"type:varchar(500);not null;default:''" binding:"required"` // 创建账号语句
	RevocationSql      string `json:"revocation_sql" gorm:"type:varchar(500);not null;default:''" binding:"required"`      // 回收账号语句
	DefaultTTL         string `json:"default_ttl" gorm:"type:varchar(50);not null;default:''" binding:"required"`          // 默认TTL
	MaxTTL             string `json:"max_ttl" gorm:"type:varchar(50);not null;default:''" binding:"required"`              // 最大TTL

	// 辅助信息
	DbName string `json:"db_name" gorm:"-" binding:"required"` // DB名称

	model.BaseModel
}

// 数据库账号
type VaultDatabaseAccount struct {
	ID            int    `json:"id" gorm:"primary_key;not null"`
	Username      string `json:"username" gorm:"type:varchar(100);not null;default:''" binding:"required"`      // 用户名
	Password      string `json:"password" gorm:"type:varchar(50);not null;default:''" binding:"required"`       // 密码
	LeaseID       string `json:"lease_id" gorm:"type:varchar(100);not null;default:''" binding:"requierd"`      // Lease ID
	LeaseDuration string `json:"lease_duration" gorm:"type:varchar(50);not null;default:''" binding:"required"` // Lease Duration

	model.BaseModel
}

// Validate the fields.
func (m *VaultPolicy) Validate() error {
	validate := validator.New()
	return validate.Struct(m)
}

func (m *VaultPersonalSecret) Validate() error {
	validate := validator.New()
	return validate.Struct(m)
}

func (m *VaultCustomerAccount) Validate() error {
	validate := validator.New()
	return validate.Struct(m)
}

func (m *VaultCustomerToken) Validate() error {
	validate := validator.New()
	return validate.Struct(m)
}

func (m *VaultDatabaseConnection) Validate() error {
	validate := validator.New()
	return validate.Struct(m)
}

func (m *VaultDatabaseRole) Validate() error {
	validate := validator.New()
	return validate.Struct(m)
}

func (m *VaultDatabaseAccount) Validate() error {
	validate := validator.New()
	return validate.Struct(m)
}
