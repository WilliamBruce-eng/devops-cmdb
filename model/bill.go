package model

import (
	"encoding/json"

	"Micro/model"

	"github.com/go-playground/validator"
)

// 费用分类树
type BillTree struct {
	ID       int    `json:"id" gorm:"primary_key;not null"`
	ParentId int    `json:"parent_id" gorm:"type:integer;not null;default:0;unique_index:uni_cmdb_bill_trees" binding:"required"` // 父ID
	Name     string `json:"name" gorm:"type:varchar(50);not null;default:'';unique_index:uni_cmdb_bill_trees" binding:"required"` // 名称
	Alias    string `json:"alias" gorm:"type:varchar(20);not null;default:''"`                                                    // 别名（IT效益展示时使用）
	Sort     int    `json:"sort" gorm:"type:integer;not null;default:0"`                                                          // 排序（IT效益展示时使用）

	Children []*BillTree `json:"children" gorm:"-"` // 子节点

	model.BaseModel
}

// 计费规则
type BillRule struct {
	ID       int             `json:"id" gorm:"primary_key;not null"`
	ObjectId int             `json:"object_id" gorm:"type:integer;not null;default:0;unique_index:uni_cmdb_bill_rules"` // 分摊对象ID（资源模型ID，如应用集群、部门）
	ModelId  int             `json:"model_id" gorm:"type:integer;not null;default:0;unique_index:uni_cmdb_bill_rules"`  // 资源模型ID
	TreeIds  json.RawMessage `json:"tree_ids" gorm:"type:jsonb;not null;default:'[]'" binding:"required"`               // 费用类目IDs（聚合同类资源费用）
	Rule     json.RawMessage `json:"rule" gorm:"type:jsonb;not null;default:'{}'" binding:"required"`                   // 计费规则

	model.BaseModel
}

// 产品费用（每月）
type BillProduct struct {
	ID     int     `json:"id" gorm:"primary_key;not null"`
	TreeId int     `json:"tree_id" gorm:"type:integer;not null;default:0;unique_index:uni_cmdb_bill_products"`       // 费用类目ID
	Year   int     `json:"year" gorm:"type:integer;not null;default:0;unique_index:uni_cmdb_bill_products"`          // 账期（YYYY）
	Month  int     `json:"month" gorm:"type:integer;not null;default:0;unique_index:uni_cmdb_bill_products"`         // 账期（MM）
	Amount float64 `json:"amount" gorm:"type:decimal(18,2);not null;default:0"`                                      // 金额：阿里云(PretaxAmount应付金额)
	Branch string  `json:"branch" gorm:"type:varchar(10);not null;default:'B端';unique_index:uni_cmdb_bill_products"` // G端|B端
}

// 实例费用（每天）
type BillInstance struct {
	ID              int             `json:"id" gorm:"primary_key;not null"`
	TreeId          int             `json:"tree_id" gorm:"type:integer;not null;default:0;unique_index:uni_cmdb_bill_instances"`                  // 费用类目ID
	ModelId         int             `json:"model_id" gorm:"type:integer;not null;default:0"`                                                      // 资源模型ID
	InstanceId      int             `json:"instance_id" gorm:"type:integer;not null;default:0;unique_index:uni_cmdb_bill_instances"`              // 实例ID
	Standard        json.RawMessage `json:"standard" gorm:"type:jsonb;not null;default:'{}'"`                                                     // 实例规格
	CloudInstanceId string          `json:"cloud_instance_id" gorm:"type:varchar(1000);not null;default:'';unique_index:uni_cmdb_bill_instances"` // 云产品实例ID
	Year            int             `json:"year" gorm:"type:integer;not null;default:0;unique_index:uni_cmdb_bill_instances"`                     // 账期（YYYY）
	Month           int             `json:"month" gorm:"type:integer;not null;default:0;unique_index:uni_cmdb_bill_instances"`                    // 账期（MM）
	Day             int             `json:"day" gorm:"type:integer;not null;default:0;unique_index:uni_cmdb_bill_instances"`                      // 账期（DD）
	Amount          float64         `json:"amount" gorm:"type:decimal(18,2);not null;default:0"`                                                  // 金额：阿里云(PretaxAmount应付金额)
	Branch          string          `json:"branch" gorm:"type:varchar(10);not null;default:'B端';unique_index:uni_cmdb_bill_instances" `           // G端|B端
}

// 费用计费单元【部门-业务域-应用-集群-实例关系】（每月）
type BillUnitDay struct {
	ID          int     `json:"id" gorm:"primary_key;not null"`
	OrgId       int     `json:"org_id" gorm:"type:integer;not null;default:0;unique_index:uni_cmdb_bill_unit_days"`        // 部门ID
	OrgName     string  `json:"org_name" gorm:"type:varchar(100);not null;default:''"`                                     // 部门名称
	DomainId    int     `json:"domain_id" gorm:"type:integer;not null;default:0;unique_index:uni_cmdb_bill_unit_days"`     // 业务域ID
	DomainName  string  `json:"domain_name" gorm:"type:varchar(100);not null;default:''"`                                  // 业务域名称
	AppId       int     `json:"app_id" gorm:"type:integer;not null;default:0;unique_index:uni_cmdb_bill_unit_days"`        // 应用ID
	AppName     string  `json:"app_name" gorm:"type:varchar(100);not null;default:''"`                                     // 应用名称
	ClusterId   int     `json:"cluster_id" gorm:"type:integer;not null;default:0;unique_index:uni_cmdb_bill_unit_days"`    // 集群ID
	ClusterName string  `json:"cluster_name" gorm:"type:varchar(100);not null;default:''"`                                 // 集群名称
	InstanceId  int     `json:"instance_id" gorm:"type:integer;not null;default:0;unique_index:uni_cmdb_bill_unit_days"`   // 资源实例ID
	ModelName   string  `json:"model_name" gorm:"type:varchar(100);not null;default:''"`                                   // 资源模型名称
	Year        int     `json:"year" gorm:"type:integer;not null;default:0;unique_index:uni_cmdb_bill_unit_days"`          // 时间（YYYY）
	Month       int     `json:"month" gorm:"type:integer;not null;default:0;unique_index:uni_cmdb_bill_unit_days"`         // 时间（MM）
	Day         int     `json:"day" gorm:"type:integer;not null;default:0;unique_index:uni_cmdb_bill_unit_days"`           // 时间（DD）
	Amount      float64 `json:"amount" gorm:"type:decimal(18,2);not null;default:0"`                                       // 金额
	Branch      string  `json:"branch" gorm:"type:varchar(10);not null;default:'B端';unique_index:uni_cmdb_bill_unit_days"` // G端|B端
	Env         string  `json:"env" gorm:"type:varchar(10);not null;default:''"`                                           // 环境
}

// 费用计费单元【部门-业务域-应用-集群-实例关系】（每月）
type BillUnitMonth struct {
	ID          int     `json:"id" gorm:"primary_key;not null"`
	OrgId       int     `json:"org_id" gorm:"type:integer;not null;default:0;unique_index:uni_cmdb_bill_unit_months"`        // 部门ID
	OrgName     string  `json:"org_name" gorm:"type:varchar(100);not null;default:''"`                                       // 部门名称
	DomainId    int     `json:"domain_id" gorm:"type:integer;not null;default:0;unique_index:uni_cmdb_bill_unit_months"`     // 业务域ID
	DomainName  string  `json:"domain_name" gorm:"type:varchar(100);not null;default:''"`                                    // 业务域名称
	AppId       int     `json:"app_id" gorm:"type:integer;not null;default:0;unique_index:uni_cmdb_bill_unit_months"`        // 应用ID
	AppName     string  `json:"app_name" gorm:"type:varchar(100);not null;default:''"`                                       // 应用名称
	ClusterId   int     `json:"cluster_id" gorm:"type:integer;not null;default:0;unique_index:uni_cmdb_bill_unit_months"`    // 集群ID
	ClusterName string  `json:"cluster_name" gorm:"type:varchar(100);not null;default:''"`                                   // 集群名称
	InstanceId  int     `json:"instance_id" gorm:"type:integer;not null;default:0;unique_index:uni_cmdb_bill_unit_months"`   // 资源实例ID
	ModelName   string  `json:"model_name" gorm:"type:varchar(100);not null;default:''"`                                     // 资源模型名称
	Year        int     `json:"year" gorm:"type:integer;not null;default:0;unique_index:uni_cmdb_bill_unit_months"`          // 时间（YYYY）
	Month       int     `json:"month" gorm:"type:integer;not null;default:0;unique_index:uni_cmdb_bill_unit_months"`         // 时间（MM）
	Amount      float64 `json:"amount" gorm:"type:decimal(18,2);not null;default:0"`                                         // 金额
	Branch      string  `json:"branch" gorm:"type:varchar(10);not null;default:'B端';unique_index:uni_cmdb_bill_unit_months"` // G端|B端
	Env         string  `json:"env" gorm:"type:varchar(10);not null;default:''"`                                             // 环境
}

// 费用计费单元（部门-业务域-应用-集群-实例关系）
type BillUnit struct {
	ID          int    `json:"id" gorm:"primary_key;not null"`
	OrgId       int    `json:"org_id" gorm:"type:integer;not null;default:0;unique_index:uni_cmdb_bill_units"`      // 部门ID
	OrgName     string `json:"org_name" gorm:"type:varchar(100);not null;default:''"`                               // 部门名称
	DomainId    int    `json:"domain_id" gorm:"type:integer;not null;default:0;unique_index:uni_cmdb_bill_units"`   // 业务域ID
	DomainName  string `json:"domain_name" gorm:"type:varchar(100);not null;default:''"`                            // 业务域名称
	AppId       int    `json:"app_id" gorm:"type:integer;not null;default:0;unique_index:uni_cmdb_bill_units"`      // 应用ID
	AppName     string `json:"app_name" gorm:"type:varchar(100);not null;default:''"`                               // 应用名称
	ClusterId   int    `json:"cluster_id" gorm:"type:integer;not null;default:0;unique_index:uni_cmdb_bill_units"`  // 集群ID
	ClusterName string `json:"cluster_name" gorm:"type:varchar(100);not null;default:''"`                           // 集群名称
	InstanceId  int    `json:"instance_id" gorm:"type:integer;not null;default:0;unique_index:uni_cmdb_bill_units"` // 资源实例ID
	ModelName   string `json:"model_name" gorm:"type:varchar(100);not null;default:''"`                             // 资源模型名称
}

// 费用相关设置
type BillSetting struct {
	ID     int             `json:"id" gorm:"primary_key;not null"`
	Key    string          `json:"key" gorm:"type:varchar(50);not null;default:'';unique" binding:"required"` // 配置对象
	Config json.RawMessage `json:"config" gorm:"type:jsonb;not null;default:'{}'" binding:"required"`         // 配置内容

	model.BaseModel
}

// Validate the fields.
func (m *BillTree) Validate() error {
	validate := validator.New()
	return validate.Struct(m)
}

func (m *BillRule) Validate() error {
	validate := validator.New()
	return validate.Struct(m)
}

func (m *BillSetting) Validate() error {
	validate := validator.New()
	return validate.Struct(m)
}

// 生成树
func GenerateBillTree(ml []*BillTree) (routes []*BillTree) {
	// 根节点
	var root = &BillTree{
		ID:       -1,
		Name:     "IT费用",
		Children: []*BillTree{},
	}
	for _, m := range ml {
		if m.ParentId == -1 {
			treeNode := m
			// 递归获取子节点
			recursiveChildren(m.ID, ml, treeNode)

			// 可以存在多个一级节点
			root.Children = append(root.Children, treeNode)
		}
	}
	routes = append(routes, root)

	return
}

// 递归获取子节点
func recursiveChildren(pId int, ml []*BillTree, treeNode *BillTree) {
	// 根据父节点pId查询，获取相应的子节点信息
	for _, m := range ml {
		if m.ParentId == pId {
			child := m
			treeNode.Children = append(treeNode.Children, child)
			// 递归
			recursiveChildren(m.ID, ml, child)
		}
	}
}
