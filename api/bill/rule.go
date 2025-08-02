package bill

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"Micro/plugin/errno"
	"Micro/util/url"
	"Micro/v"
	"cmdb/model"
	"cmdb/model/resource"
	"cmdb/orm"

	"github.com/gin-gonic/gin"
)

func CreateBillRule(c *gin.Context) {
	var m model.BillRule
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

func GetBillRules(c *gin.Context) {
	p, err := url.GetParams(c)
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	var ml []model.BillRule
	if err := orm.DB.Where(p.Where).Find(&ml).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	// 分摊对象
	objectKV := map[int]string{
		77: "应用",
		85: "部门",
		0:  "集团公共",
	}

	// 获取资源模型ID与名称映射
	var rml []resource.Model
	if err := orm.DB.Select("id,name").Find(&rml).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}
	modelKV := make(map[int]string)
	for _, rm := range rml {
		modelKV[rm.ID] = rm.Name
	}

	// 获取费用类目树ID与名称映射
	var btl []struct {
		ID         int    `json:"id"`
		Name       string `json:"name"`
		ParentId   int    `json:"parent_id"`
		ParentName string `json:"parent_name"`
	}
	var sql = `select t1.id,t1.name,t1.parent_id,t2.name as parent_name 
		from cmdb_bill_trees t1,cmdb_bill_trees t2 where t1.parent_id = t2.id`
	if err := orm.DB.Raw(sql).Scan(&btl).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}
	type btValue struct {
		Name       string `json:"name"`
		ParentId   int    `json:"parent_id"`
		ParentName string `json:"parent_name"`
	}
	treeKV := make(map[int]btValue)
	for _, bt := range btl {
		treeKV[bt.ID] = btValue{
			Name:       bt.Name,
			ParentId:   bt.ParentId,
			ParentName: bt.ParentName,
		}
	}

	// 生成Chart数据
	type chartData struct {
		Name string `json:"name"`
	}
	type chartLinks struct {
		Index  int    `json:"index"`
		Source string `json:"source"`
		Target string `json:"target"`
		Value  int    `json:"value"`
	}
	type chartInfo struct {
		Data  []chartData  `json:"data"`
		Links []chartLinks `json:"links"`
	}

	nameExists := make(map[string]bool)
	var chart chartInfo
	for i, m := range ml {
		// tree_ids
		var treeIds [][]int
		json.Unmarshal(m.TreeIds, &treeIds)

		// object->model
		// 名称格式化：【%s】
		var objectName string
		var modelName string
		objectName = fmt.Sprintf("【%s】", objectKV[m.ObjectId])
		if value, ok := modelKV[m.ModelId]; ok { // 集团公共不需model
			modelName = fmt.Sprintf("【%s】", value)
		}
		// data[]
		if _, ok := nameExists[objectName]; !ok {
			chart.Data = append(chart.Data, chartData{
				Name: objectName,
			})
			nameExists[objectName] = true
		}
		if _, ok := nameExists[modelName]; !ok {
			chart.Data = append(chart.Data, chartData{
				Name: modelName,
			})
			nameExists[modelName] = true
		}
		// links[]
		chart.Links = append(chart.Links, chartLinks{
			Index:  i,
			Source: objectName,
			Target: modelName,
			Value:  len(treeIds),
		})

		// model->tree
		for _, ids := range treeIds {
			length := len(ids)
			id := ids[length-1]
			treeName := treeKV[id]
			// data[]
			if _, ok := nameExists[treeName.Name]; !ok {
				chart.Data = append(chart.Data, chartData{
					Name: treeName.Name,
				})
				nameExists[treeName.Name] = true
			}
			if _, ok := nameExists[treeName.ParentName]; !ok {
				chart.Data = append(chart.Data, chartData{
					Name: treeName.ParentName,
				})
				nameExists[treeName.ParentName] = true
			}
			// links[]
			chart.Links = append(chart.Links, chartLinks{
				Index:  i,
				Source: modelName,
				Target: treeName.Name,
				Value:  1,
			})
			chart.Links = append(chart.Links, chartLinks{
				Index:  i,
				Source: treeName.Name,
				Target: treeName.ParentName,
				Value:  1,
			})
		}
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
			Chart interface{} `json:"chart"`
		}{
			Items: ml,
			Total: len(ml),
			Chart: chart,
		},
		Message: "OK",
	}

	c.JSON(http.StatusOK, res)
}

func GetBillRuleById(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	var m model.BillRule
	if err := orm.DB.Where(&model.BillRule{ID: id}).First(&m).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	var res = struct {
		Code    int            `json:"code"`
		Data    model.BillRule `json:"data"`
		Message string         `json:"message"`
	}{
		Code:    20000,
		Data:    m,
		Message: "OK",
	}

	c.JSON(http.StatusOK, res)
}

func DeleteBillRule(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	var m model.BillRule
	if err := orm.DB.Where(&model.BillRule{ID: id}).First(&m).Error; err != nil {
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

func UpdateBillRule(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	var m model.BillRule
	if err := orm.DB.Where(&model.BillRule{ID: id}).First(&m).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}
	c.BindJSON(&m)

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
