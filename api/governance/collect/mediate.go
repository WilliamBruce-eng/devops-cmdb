package collect

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"Micro/plugin/errno"
	"Micro/util/url"
	"Micro/v"
	"cmdb/model/governance"
	"cmdb/orm"

	"github.com/gin-gonic/gin"
)

func GetMediates(c *gin.Context) {
	taskId, err := strconv.Atoi(c.DefaultQuery("task_id", "0"))
	if err != nil || taskId == 0 {
		errno.Abort(v.ErrBind, errors.New("task_id参数未指定或不正确"), c)
		return
	}
	p, err := url.GetParams(c)
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	var cnt int
	if err := orm.DB.Model(&governance.CollectMediate{}).Where(&governance.CollectMediate{TaskId: taskId}).Count(&cnt).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	var rows []*struct {
		Model        string          `json:"model"`
		Label        json.RawMessage `json:"label"`
		Attribute    json.RawMessage `json:"attribute"`
		InstanceId   int             `json:"instance_id"`
		InstanceName string          `json:"instance_name"`
		Meta         json.RawMessage `json:"meta"`
		Data         json.RawMessage `json:"data"`
		Status       bool            `json:"status"`
	}
	var sql = fmt.Sprintf(`select m.name as model, m.label, m.attribute, i.meta, cm.instance_id, cm.data, cm.status 
		from cmdb_collect_mediates cm left join cmdb_models m on cm.model_id = m.id 
		left join cmdb_instances i on cm.instance_id = i.id 
		where cm.task_id = %d offset %d limit %d`, taskId, p.Offset, p.Limit)
	if err := orm.DB.Raw(sql).Scan(&rows).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	type item struct {
		Model        string      `json:"model"`
		InstanceId   int         `json:"instance_id"`
		InstanceName string      `json:"instance_name"`
		Key          string      `json:"key"`
		Label        string      `json:"label"`
		New          interface{} `json:"new"`
		Old          interface{} `json:"old"`
		Type         string      `json:"type"`
		Status       bool        `json:"status"`
	}
	var items []*item
	for _, row := range rows {
		var label struct {
			Fields    []string
			Delimiter string
		}
		var meta map[string]interface{}
		json.Unmarshal(row.Label, &label)
		json.Unmarshal(row.Meta, &meta)
		var fields []string
		for _, f := range label.Fields {
			fields = append(fields, fmt.Sprint(meta[f]))
		}
		name := strings.Join(fields, label.Delimiter)

		var attr struct {
			FormDesc map[string]struct {
				Label string
			}
		}
		var dl []struct {
			Key  string
			New  interface{}
			Old  interface{}
			Type string
		}
		json.Unmarshal(row.Attribute, &attr)
		json.Unmarshal(row.Data, &dl)
		for _, d := range dl {
			var im = &item{
				Model:        row.Model,
				InstanceId:   row.InstanceId,
				InstanceName: name,
				Key:          d.Key,
				Label:        attr.FormDesc[d.Key].Label,
				New:          d.New,
				Old:          d.Old,
				Type:         d.Type,
				Status:       row.Status,
			}
			items = append(items, im)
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
		}{
			Items: items,
			Total: cnt,
		},
		Message: "OK",
	}

	c.JSON(http.StatusOK, res)
}
