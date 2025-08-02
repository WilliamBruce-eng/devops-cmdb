package stats

import (
	"net/http"

	"Micro/plugin/errno"
	"Micro/v"
	"cmdb/model"
	"cmdb/model/resource"
	"cmdb/orm"

	"github.com/gin-gonic/gin"
)

/* 统计CMDB配置相关内容数量 */
func Kind(c *gin.Context) {
	var cnt int
	var items []interface{}

	// 资源分类
	if err := orm.DB.Model(&resource.Model{}).Where("parent_id = -1").Count(&cnt).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}
	items = append(items, map[string]interface{}{
		"name":  "class",
		"title": "资源分类",
		"total": cnt,
	})

	// 资源模型
	if err := orm.DB.Model(&resource.Model{}).Where("parent_id <> -1").Count(&cnt).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}
	items = append(items, map[string]interface{}{
		"name":  "model",
		"title": "资源模型",
		"total": cnt,
	})

	// 数据字典
	if err := orm.DB.Model(&model.Dict{}).Count(&cnt).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}
	items = append(items, map[string]interface{}{
		"name":  "dict",
		"title": "数据字典",
		"total": cnt,
	})

	// 校验规则
	if err := orm.DB.Model(&model.Validator{}).Count(&cnt).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}
	items = append(items, map[string]interface{}{
		"name":  "validator",
		"title": "校验规则",
		"total": cnt,
	})

	var res = struct {
		Code    int         `json:"code"`
		Data    interface{} `json:"data"`
		Message string      `json:"message"`
	}{
		Code:    20000,
		Data:    items,
		Message: "OK",
	}

	c.JSON(http.StatusOK, res)
}
