package api

import (
	"errors"
	"fmt"
	"net/http"
	"strings"

	"Micro/plugin/errno"
	"Micro/util/url"
	"Micro/v"
	"cmdb/model"
	"cmdb/orm"

	"github.com/gin-gonic/gin"
)

func GetHistories(c *gin.Context) {
	p, err := url.GetParams(c)
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	var res = struct {
		Code int `json:"code"`
		Data struct {
			Items interface{} `json:"items"`
			Total int         `json:"total"`
		} `json:"data"`
		Message string `json:"message"`
	}{
		Code: 20000,
		Data: struct {
			Items interface{} `json:"items"`
			Total int         `json:"total"`
		}{
			Items: []interface{}{},
			Total: 0,
		},
		Message: "OK",
	}

	var values []string
	key := c.DefaultQuery("key", "")
	value := c.DefaultQuery("value", "")
	if key != "" && value != "" {
		// key为id时
		if key == "id" {
			values = append(values, value)
		} else {
			// 当key不为id时，需要先通过key从历史表和实例表中获取实例的ID，然后再查找操作记录
			var rows []struct {
				ID string `json:"id"`
			}
			var sql = fmt.Sprintf(`select hstore(new)->'id' AS id from cmdb_histories 
				where table_name = 'cmdb_instances' and (hstore_to_json(new)->>'meta')::jsonb->>'%s' = '%s'
				union
				select hstore(old)->'id' AS id from cmdb_histories 
				where table_name = 'cmdb_instances' and (hstore_to_json(old)->>'meta')::jsonb->>'%s' = '%s'
				union
				select ''||id AS id from cmdb_instances where meta->>'%s' = '%s'`, key, value, key, value, key, value)
			if err := orm.DB.Raw(sql).Find(&rows).Error; err != nil {
				errno.Abort(v.ErrDatabase, errors.New("从历史表中获取实例ID失败："+err.Error()), c)
				return
			}

			if len(rows) > 0 {
				for _, row := range rows {
					values = append(values, row.ID)
				}
			}
		}

		if len(values) > 0 {
			// 1.实例
			var instanceWhere []string
			var relationWhere []string
			for _, val := range values {
				instanceWhere = append(instanceWhere, fmt.Sprintf("old@'id=>%s' OR new@'id=>%s'", val, val))
				relationWhere = append(relationWhere, fmt.Sprintf("old@'source=>%s' OR old@'target=>%s' OR new@'source=>%s' OR new@'target=>%s'", val, val, val, val))
			}

			where1 := fmt.Sprintf("table_name = 'cmdb_instances' AND (%s)", strings.Join(instanceWhere, " OR "))
			if p.Where != "" {
				p.Where += " AND " + where1
			} else {
				p.Where = where1
			}
			// 2.关联关系
			where2 := fmt.Sprintf("table_name = 'cmdb_instance_relations' AND (%s)", strings.Join(relationWhere, " OR "))
			p.Where += " OR " + where2
		} else {
			// 直接返回
			c.JSON(http.StatusOK, res)
			return
		}
	}

	var ml []model.History
	var cnt int
	if err := orm.DB.Model(&model.History{}).Where(p.Where).Count(&cnt).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}
	if err := orm.DB.Select(`id,table_name,hstore_to_json(old) as old,hstore_to_json(new) as new,
		operate,operated_by,operated_at,client_addr,client_port,request_id`).
		Where(p.Where).Order(p.Order).Limit(p.Limit).Offset(p.Offset).Find(&ml).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	res.Data.Items = ml
	res.Data.Total = cnt

	c.JSON(http.StatusOK, res)
}

func GetKeys(c *gin.Context) {
	type data struct {
		TableName  string `json:"table_name"`
		OperatedBy string `json:"operated_by"`
	}

	var dl []data
	var sql = "select distinct table_name from cmdb_histories"
	if err := orm.DB.Raw(sql).Scan(&dl).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	/* sql = "select distinct operated_by from cmdb_histories"
	if err := orm.DB.Raw(sql).Scan(&dl).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	} */

	type result struct {
		Code    int    `json:"code"`
		Data    []data `json:"data"`
		Message string `json:"message"`
	}

	var res = result{
		Code:    20000,
		Data:    dl,
		Message: "OK",
	}

	c.JSON(http.StatusOK, res)
}

func GetHistoriesByObject(c *gin.Context) {
	object := c.Param("object")
	if object == "" {
		errno.Abort(v.ErrBind, errors.New("object不能为空"), c)
		return
	}
	id := c.Param("id")
	if id == "" {
		errno.Abort(v.ErrBind, errors.New("id不能为空"), c)
		return
	}
	p, err := url.GetParams(c)
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	var where = fmt.Sprintf("table_name = '%s' AND (old@'id=>%s' OR new@'id=>%s')", object, id, id)
	var ml []model.History
	var cnt int
	if err := orm.DB.Model(&model.History{}).Where(where).Count(&cnt).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}
	if err := orm.DB.Select(`id,table_name,hstore_to_json(old) old,hstore_to_json(new) new,
		operate,operated_by,operated_at,client_addr,client_port,request_id`).
		Where(where).Order(p.Order).Limit(p.Limit).Offset(p.Offset).Find(&ml).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	type data struct {
		Items []model.History `json:"items"`
		Total int             `json:"total"`
	}

	type result struct {
		Code    int    `json:"code"`
		Data    data   `json:"data"`
		Message string `json:"message"`
	}

	var res = result{
		Code: 20000,
		Data: data{
			Items: ml,
			Total: cnt,
		},
		Message: "OK",
	}

	c.JSON(http.StatusOK, res)
}
