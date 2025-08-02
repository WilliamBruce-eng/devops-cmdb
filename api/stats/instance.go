package stats

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"Micro/plugin/errno"
	"Micro/v"
	"cmdb/model/resource"
	"cmdb/orm"

	"github.com/gin-gonic/gin"
)

func Instance(c *gin.Context) {
	by := c.DefaultQuery("by", "")
	if by == "" {
		errno.Abort(v.ErrBind, errors.New("统计维度参数(by)不能为空"), c)
		return
	}

	var data interface{}
	var err error
	switch by {
	case "class": // 资源分类
		id := c.DefaultQuery("id", "")
		if id == "" {
			errno.Abort(v.ErrBind, errors.New("资源分类参数(id)不能为空"), c)
			return
		}
		classId, err := strconv.Atoi(id)
		if err != nil {
			errno.Abort(v.ErrBind, errors.New("资源分类参数(id)不是数字"), c)
			return
		}
		if data, err = statByClassId(classId); err != nil {
			errno.Abort(v.ErrBind, err, c)
			return
		}

	case "model": // 资源模型
		if data, err = statByModel(); err != nil {
			errno.Abort(v.ErrBind, err, c)
			return
		}

	case "filter": // 高级筛选
		id := c.DefaultQuery("id", "")
		if id == "" {
			errno.Abort(v.ErrBind, errors.New("高级筛选参数(id)不能为空"), c)
			return
		}
		modelId, err := strconv.Atoi(id)
		if err != nil {
			errno.Abort(v.ErrBind, errors.New("资源分类参数(id)不是数字"), c)
			return
		}
		key := c.DefaultQuery("key", "")
		if key == "" {
			errno.Abort(v.ErrBind, errors.New("高级筛选参数(key)不能为空"), c)
			return
		}
		limit := c.DefaultQuery("limit", "-1")
		if data, err = statByFilter(modelId, key, limit); err != nil {
			errno.Abort(v.ErrBind, err, c)
			return
		}
	}

	var res = struct {
		Code    int         `json:"code"`
		Data    interface{} `json:"data"`
		Message string      `json:"message"`
	}{
		Code:    20000,
		Data:    data,
		Message: "OK",
	}

	c.JSON(http.StatusOK, res)
}

func statByFilter(modelId int, key, limit string) (data interface{}, err error) {
	// 获取资源模型信息
	var m resource.Model
	if err = orm.DB.Where(&resource.Model{ID: modelId}).First(&m).Error; err != nil {
		err = errors.New(fmt.Sprintf("获取资源模型(id:%d)信息失败：%s", modelId, err.Error()))
		return
	}
	m.SetMapping()

	// 按key统计
	var rows []struct {
		Name  string `json:"name"`
		Value int    `json:"value"`
	}
	var sql = `select meta->>? as name,count(*) as value 
		from cmdb_instances where model_id = ? group by name order by value desc`
	if limit != "-1" {
		sql += " limit " + limit
	}
	if err = orm.DB.Raw(sql, key, modelId).Scan(&rows).Error; err != nil {
		err = errors.New(fmt.Sprintf("数据统计(id:%d,key:%s)失败：%s", modelId, key, err.Error()))
		return
	}

	// 计算总数
	total := 0
	for _, row := range rows {
		total += row.Value
	}

	var res = struct {
		Key   string      `json:"key"`
		Label string      `json:"label"`
		Total int         `json:"total"`
		Data  interface{} `json:"data"`
	}{
		Key:   key,
		Label: m.Mapping["k2l"][key],
		Total: total,
		Data:  rows,
	}

	return res, nil
}
