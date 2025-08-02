package bill

import (
	"fmt"
	"net/http"
	"strconv"

	"Micro/plugin/errno"
	"Micro/util/url"
	"Micro/v"
	"cmdb/model"
	"cmdb/orm"

	"github.com/gin-gonic/gin"
)

// 费用树管理
func CreateBillTree(c *gin.Context) {
	var m model.BillTree
	if err := c.Bind(&m); err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}
	if err := m.Validate(); err != nil {
		errno.Abort(v.ErrValidation, err, c)
		return
	}

	m.BaseModel.Bind(c, "c")
	if err := orm.DB.Create(&m).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	var res = struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	}{
		Code:    20000,
		Message: "OK",
	}

	c.JSON(http.StatusOK, res)
}

func GetBillTrees(c *gin.Context) {
	p, err := url.GetParams(c)
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	var ml []*model.BillTree
	if err := orm.DB.Where(p.Where).Order("sort,id").Find(&ml).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	items := model.GenerateBillTree(ml)

	var res = struct {
		Code    int         `json:"code"`
		Data    interface{} `json:"data"`
		Message string      `json:"message"`
	}{
		Code: 20000,
		Data: struct {
			Items interface{} `json:"items"`
		}{
			Items: items,
		},
		Message: "OK",
	}

	c.JSON(http.StatusOK, res)
}

// 通过费用树父ID获取费用树节点列表
func GetBillTreesByParentId(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	var ml []model.BillTree
	if err := orm.DB.Where(&model.BillTree{ParentId: id}).Find(&ml).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	var res = struct {
		Code    int         `json:"code"`
		Data    interface{} `json:"data"`
		Message string      `json:"message"`
	}{
		Code: 20000,
		Data: struct {
			Items interface{} `json:"items"`
			Total int         `json:"total"`
		}{
			Items: ml,
			Total: len(ml),
		},
		Message: "OK",
	}

	c.JSON(http.StatusOK, res)
}

func DeleteBillTree(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	var m model.BillTree
	if err := orm.DB.Where(&model.BillTree{ID: id}).First(&m).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	m.BaseModel.Bind(c, "d", m.ID, orm.DB.NewScope(m).TableName())
	if err := orm.DB.Delete(&m).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	var res = struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	}{
		Code:    20000,
		Message: "OK",
	}

	c.JSON(http.StatusOK, res)
}

func UpdateBillTree(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	var m model.BillTree
	if err := orm.DB.Where(&model.BillTree{ID: id}).First(&m).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}
	c.ShouldBind(&m)

	m.BaseModel.Bind(c, "u")
	if err := orm.DB.Save(&m).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	var res = struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	}{
		Code:    20000,
		Message: "OK",
	}

	c.JSON(http.StatusOK, res)
}

// name与id映射
func getMappings(treeId int) (mappings map[string]int, err error) {
	var ml []struct {
		ID         int    `json:"id"`
		ParentName string `json:"parent_name"`
		Name       string `json:"name"`
	}
	var sql = `select t2.id,t1.name as parent_name,t2.name 
		from cmdb_bill_trees t1,cmdb_bill_trees t2 where t1.id = t2.parent_id and t1.id = ?`
	if err = orm.DB.Raw(sql, treeId).Scan(&ml).Error; err != nil {
		return
	}

	mappings = make(map[string]int)
	for _, m := range ml {
		key := fmt.Sprintf("%s:%s", m.ParentName, m.Name)
		mappings[key] = m.ID
	}

	return
}
