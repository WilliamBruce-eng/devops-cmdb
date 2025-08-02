package cmdb_src

import (
	"encoding/json"
	"time"
)

type Profile struct {
	ID             int    `json:"id"`
	Name           string `json:"name"`
	UserId         int    `json:"user_id" gorm:"column:user"`
	UserIdUsername string `json:"user_id_username" gorm:"column:username"`
}
type Manager struct {
	ID              int             `json:"id"`
	Password        string          `json:"password"`
	LastLogin       string          `json:"last_login"`
	IsSuperuser     bool            `json:"is_superuser"`
	Username        string          `json:"username"`
	FirstName       string          `json:"first_name"`
	LastName        string          `json:"last_name"`
	Email           string          `json:"email"`
	Isstaff         bool            `json:"isstaff"`
	IsActive        bool            `json:"is_active"`
	DateJoined      time.Time       `json:"date_joined" gorm:"type:timestamp without time zone;not null;default:now()"`
	Groups          json.RawMessage `json:"groups"`
	UserPermissions json.RawMessage `json:"user_permissions"`
}
type BusinessDomain struct {
	ID           int    `json:"id"`
	Name         string `json:"name"`
	Description  string `json:"description"`
	User         int    `json:"user"`
	Organization int    `json:"organization"`
}
type Production struct {
	ID           int       `json:"id"`
	Name         string    `json:"name"`
	ShortName    string    `json:"shortName" gorm:"column:shortName"`
	CreateTime   time.Time `json:"createTime" gorm:"column:createTime"`
	Productcode  string    `json:"productcode"`
	Appcode      string    `json:"appcode"`
	Level        int       `json:"level"`
	Description  string    `json:"description"`
	Organization int       `json:"organization"`
	Developuser  []Manager `json:"developuser"`
	Opsuser      []int     `json:"opsuser"`
}
type Apprelation struct {
	ID            int       `json:"id" gorm:"type:bigint;primary_key;not null"`
	Name          string    `json:"name" gorm:"type:varchar(128)"`
	ShortName     string    `json:"short_name" gorm:"not null"`
	CreateTime    time.Time `json:"createTime" gorm:"column:createTime;type:timestamp"`
	AppCode       string    `json:"app_code"`
	AppLevel      int       `json:"app_level"`
	Description   string    `json:"description"`
	Repository    string    `json:"repository"`
	SecurityLevel int       `json:"security_level"`
	DeployType    string    `json:"deploy_type"`
	AppType       string    `json:"app_type"`
	//ProductLine 				  int        			   `json:"product_line"`
	Uuid            string        `json:"uuid"`
	Status          string        `json:"status"`
	AppDeployName   string        `json:"app_deploy_name"`
	ProjectManager  int           `json:"project_manager"`
	ServiceOwner    int           `json:"serviceOwner" gorm:"column:serviceOwner"`
	BusinessDomain  int           `json:"business_domain"`
	Product         []int         `json:"product"`
	DevelopUser     []int         `json:"developUser" gorm:"column:developUser"`
	TestUser        []int         `json:"testUser" gorm:"column:testUser"`
	MaintainUser    []int         `json:"maintainUser" gorm:"column:maintainUser"`
	ProjectUser     []int         `json:"projectUser" gorm:"column:projectUser"`
	ProjectEngineer []int         `json:"projectEngineer" gorm:"column:projectEngineer"`
	AppRelation     []Apprelation `json:"appRelation" gorm:"column:appRelation"`
	AppDatabase     []string      `json:"appDatabase" gorm:"column:appDatabase"`
}
type Appdata struct {
	ID          int       `json:"id"`
	Name        string    `json:"name"`
	Type        int       `json:"type"`
	Environment int       `json:"environment"`
	CreateTime  time.Time `json:"create_time"`
	UpdateTime  time.Time `json:"update_time"`
	WhiteList   string    `json:"white_list"`
	Remark      string    `json:"remark"`
	Instance    int       `json:"instance"`
	DbCluster   []int     `json:"DbCluster" gorm:"column:db_Cluster"`
	Opsuser     []int     `json:"opsuser"`
	Account     []int     `json:"account"`
}
type Application struct {
	ID             int       `json:"id" gorm:"type:bigint;primary_key;not null"`
	Name           string    `json:"name" gorm:"type:varchar(128)"`
	ShortName      string    `json:"short_name" gorm:"not null"`
	CreateTime     time.Time `json:"createTime" gorm:"column:createTime;type:timestamp"`
	AppCode        string    `json:"app_code"`
	AppLevel       int       `json:"app_level"`
	Description    string    `json:"description"`
	Product        int       `json:"product"`
	Repository     string    `json:"repository"`
	ProjectManager int       `json:"project_manager"`
	ServiceOwner   int       `json:"serviceOwner" gorm:"column:serviceOwner"`
	SecurityLevel  int       `json:"security_level"`
	DeployType     string    `json:"deploy_type"`
	AppType        string    `json:"app_type"`
	ProductLine    int       `json:"product_line"`
	Uuid           string    `json:"uuid"`
	Status         string    `json:"status"`
	AppDeployName  string    `json:"app_deploy_name"`
	BusinessDomain int       `json:"business_domain"`
	TestUser       int       `json:"testUser" gorm:"column:testUser"`
}
type Applications struct {
	ID                    int              `json:"id" gorm:"type:bigint;primary_key;not null"`
	Developuserprofile    []Profile        `json:"developuserprofile"`
	Projectuserprofile    []Profile        `json:"projectuserprofile"`
	Serviceownerprofile   []Profile        `json:"serviceownerprofile"`
	Projectmanagerprofile []Profile        `json:"projectmanagerprofile"`
	Name                  string           `json:"name" gorm:"type:varchar(128)"`
	ShortName             string           `json:"short_name" gorm:"not null"`
	CreateTime            time.Time        `json:"createTime" gorm:"column:createTime;type:timestamp"`
	AppCode               string           `json:"app_code"`
	AppLevel              int              `json:"app_level"`
	Description           string           `json:"description"`
	Repository            string           `json:"repository"`
	SecurityLevel         int              `json:"security_level"`
	DeployType            string           `json:"deploy_type"`
	AppType               string           `json:"app_type"`
	ProductLine           int              `json:"product_line"`
	Uuid                  string           `json:"uuid"`
	Status                string           `json:"status"`
	AppDeployName         string           `json:"app_deploy_name"`
	ProjectManager        []Manager        `json:"project_manager"`
	ServiceOwner          []Manager        `json:"serviceOwner" gorm:"column:serviceOwner"`
	BusinessDomain        []BusinessDomain `json:"business_domain"`
	Product               []Production     `json:"product"`
	DevelopUser           []Manager        `json:"developUser" gorm:"column:developUser"`
	TestUser              []Manager        `json:"testUser" gorm:"column:testUser"`
	MaintainUser          []Manager        `json:"maintainUser" gorm:"column:maintainUser"`
	ProjectUser           []Manager        `json:"projectUser" gorm:"column:projectUser"`
	ProjectEngineer       []Manager        `json:"projectEngineer" gorm:"column:projectEngineer"`
	AppRelation           []Apprelation    `json:"appRelation" gorm:"column:appRelation"`
	AppDatabase           []Appdata        `json:"appDatabase" gorm:"column:appDatabase"`
}
type Applite struct {
	ID              int             `json:"id"`
	Appcode         string          `json:"appcode"`
	Name            string          `json:"name" gorm:"type:varchar(128)"`
	Level           int             `json:"level"`
	Repository      string          `json:"repository"`
	SecurityLevel   int             `json:"security_level"`
	Apptype         string          `json:"apptype"`
	Deploytype      string          `json:"deploytype"`
	AppDeployName   string          `json:"appDeployName" gorm:"column:appdeployname"`
	BusinessDomain  int             `json:"businessDomain" gorm:"column:businessdomain"`
	Description     string          `json:"description"`
	ServiceOwner    string          `json:"serviceOwner" gorm:"column:serviceowner"`
	ProjectManager  string          `json:"projectManager" gorm:"column:projectmanager"`
	Status          string          `json:"status"`
	DevelopUser     string          `json:"developUser" gorm:"column:developuser"`
	Organization    json.RawMessage `json:"organization" gorm:"column:organization"`
	TestUser        string          `json:"testUser" gorm:"column:testuser"`
	ProjectEngineer string          `json:"projectEngineer" gorm:"column:projectengineer"`
	ProjectUser     json.RawMessage `json:"projectUser" gorm:"column:projectuser"`
}
type UPro struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}
type Org struct {
	ID              int    `json:"id"`
	Oid             int    `json:"oid"`
	ParentID        int    `json:"parentId" gorm:"column:parentId"`
	Code            string `json:"code"`
	Type            string `json:"type"`
	ShortName       string `json:"shortName" gorm:"column:shortName"`
	FullName        string `json:"fullName" gorm:"column:fullName"`
	Status          string `json:"status"`
	WhiteListStatus string `json:"whiteListStatus" gorm:"column:whiteListStatus"`
	Description     string `json:"description"`
}
type Business struct {
	ID           int       `json:"id"`
	UserProfile  []UPro    `json:"userProfile" gorm:"column:userProfile"`
	Name         string    `json:"name"`
	Description  string    `json:"description"`
	User         []Manager `json:"user"`
	Organization []Org     `json:"organization"`
}
