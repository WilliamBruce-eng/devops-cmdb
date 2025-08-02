package cmdb_src

import (
	"encoding/json"
	"time"
)

type ReID struct {
	ID          int `json:"id"`
	Application int `json:"application"`
	AppRelation int `json:"app_relation"`
}
type Info struct {
	ID          int        `json:"id"`
	Application []Relation `json:"application"`
	ToRelation  []Relation `json:"toRelation"`
}
type Relation struct {
	ID              int             `json:"id" gorm:"type:bigint;primary_key;not null"`
	Name            string          `json:"name" gorm:"type:varchar(128)"`
	ShortName       string          `json:"short_name" gorm:"not null"`
	CreateTime      time.Time       `json:"createTime" gorm:"column:createTime;type:timestamp"`
	Appcode         string          `json:"appcode" gorm:"column:app_code"`
	Level           int             `json:"level" gorm:"column:app_level"`
	Description     string          `json:"description"`
	Repository      string          `json:"repository"`
	SecurityLevel   int             `json:"security_level"`
	Deploytype      string          `json:"deploytype" gorm:"column:deploy_type"`
	Apptype         string          `json:"apptype" gorm:"column:app_type"`
	Uuid            string          `json:"uuid"`
	Status          string          `json:"status"`
	AppDeployName   string          `json:"appDeployName" gorm:"column:app_deploy_name"`
	ProjectManager  int             `json:"projectManager" gorm:"column:project_manager"`
	ServiceOwner    int             `json:"serviceOwner" gorm:"column:service_owner"`
	BusinessDomain  int             `json:"businessDomain" gorm:"column:business_domain"`
	Product         json.RawMessage `json:"product"`
	DevelopUser     json.RawMessage `json:"developUser" gorm:"column:developUser"`
	TestUser        json.RawMessage `json:"testUser" gorm:"column:testUser"`
	MaintainUser    json.RawMessage `json:"maintainUser" gorm:"column:maintainUser"`
	ProjectUser     json.RawMessage `json:"projectUser" gorm:"column:projectUser"`
	ProjectEngineer json.RawMessage `json:"projectEngineer" gorm:"column:projectEngineer"`
	AppRelation     json.RawMessage `json:"appRelation" gorm:"column:appRelation"`
	AppDatabase     json.RawMessage `json:"appDatabase" gorm:"column:appDatabase"`
}
