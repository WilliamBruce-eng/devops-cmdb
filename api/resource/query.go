package resource

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"Micro/plugin/errno"
	"Micro/v"
	"cmdb/api/resource/instance"
	"cmdb/model/resource"
	"cmdb/orm"

	"github.com/gin-gonic/gin"
)

func Query(c *gin.Context) {
	// 请求参数
	var body struct {
		ModelId int `json:"model_id" binding:"required"`
		Rules   []struct {
			Field    string      `json:"field" binding:"required"`
			Operator string      `json:"operator" binding:"required"`
			Value    interface{} `json:"value"`
		} `json:"rules" binding:"required"`
		Relation string `json:"relation" binding:"required"`
		Page     int    `json:"page"`
		Size     int    `json:"size"`
	}
	if err := c.Bind(&body); err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}
	// 参数校验
	if body.Relation != "and" && body.Relation != "or" {
		errno.Abort(v.ErrValidation, errors.New("relation参数值只能为and或者or"), c)
		return
	}

	var where = []string{}
	for _, rule := range body.Rules {
		switch strings.ToUpper(rule.Operator) {
		case "LIKE", "ILIKE":
			where = append(where, fmt.Sprintf("meta->>'%s' %s '%%%v%%'", rule.Field, rule.Operator, rule.Value))
		case "STARTSWITCH":
			where = append(where, fmt.Sprintf("meta->>'%s' LIKE '%v%%'", rule.Field, rule.Value))
		case "ENDSWITCH":
			where = append(where, fmt.Sprintf("meta->>'%s' LIKE '%%%v'", rule.Field, rule.Value))
		case "IS NULL", "IS NOT NULL", "TRUE", "FALSE":
			where = append(where, fmt.Sprintf("meta->>'%s' %s", rule.Field, rule.Operator))
		case "IN", "NOT IN":
			values := unmarshalValue(rule.Value)
			where = append(where, fmt.Sprintf("meta->>'%s' %s ('%s')", rule.Field, rule.Operator, strings.Join(values, "','")))
		case "=", "!=", ">", "<":
			values := unmarshalValue(rule.Value)
			where = append(where, fmt.Sprintf("meta->>'%s' %s '%s'", rule.Field, rule.Operator, values[0]))
		default:
			errno.Abort(v.ErrValidation, errors.New("operator参数错误"), c)
			return
		}
	}

	var ml []resource.Instance
	var sep = fmt.Sprintf(" %s ", strings.ToUpper(body.Relation))
	if err := orm.DB.Model(&resource.Instance{}).Where("model_id = ?", body.ModelId).Where(strings.Join(where, sep)).
		Find(&ml).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	// 获取instance对应的model信息
	_, _, rm, err := instance.GetModelInfoById(body.ModelId, "key")
	if err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	// 返回数据处理，返回id、model_id、meta信息
	var items = make([]interface{}, 0)
	format := c.DefaultQuery("format", "key")
	for _, m := range ml {
		m.FormatMeta(orm.DB, format, rm)
		items = append(items, m.Data)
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
			Model interface{} `json:"model"`
		}{
			Items: items,
			Total: len(ml),
			Model: rm,
		},
		Message: "OK",
	}

	c.JSON(http.StatusOK, res)
}

func unmarshalValue(value interface{}) (values []string) {
	vb, _ := json.Marshal(value)
	json.Unmarshal(vb, &values)
	return
}
