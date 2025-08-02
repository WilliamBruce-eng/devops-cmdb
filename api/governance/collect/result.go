package collect

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"Micro/plugin/errno"
	"Micro/util/url"
	"Micro/v"
	"cmdb/model/governance"
	"cmdb/model/resource"
	"cmdb/orm"

	"github.com/gin-gonic/gin"
)

func GetResults(c *gin.Context) {
	p, err := url.GetParams(c)
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	var cnt int
	if err := orm.DB.Model(&governance.CollectResult{}).Where(p.Where).Count(&cnt).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}
	var ml []*governance.CollectResult
	if err := orm.DB.Where(p.Where).Order(p.Order).
		Limit(p.Limit).Offset(p.Offset).Find(&ml).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	// 获取采集器id:name映射关系
	ckv := make(map[int]string)
	var collectorIds []int
	for _, m := range ml {
		collectorIds = append(collectorIds, m.CollectorId)
	}
	var rows []governance.Collector
	if err := orm.DB.Select("id,name").Where("id in (?)", collectorIds).Find(&rows).Error; err == nil {
		for _, row := range rows {
			ckv[row.ID] = row.Name
		}
	}

	if len(ml) > 0 {
		row := ml[0]
		// 映射关系 key:[modelName]label
		kv := make(map[string]string)
		if err := getRelationModelKV(row.ModelId, kv); err != nil {
			return
		}

		for _, m := range ml {
			var data interface{}
			json.Unmarshal(m.Data, &data)

			switch datav := data.(type) {
			case map[string]interface{}:
				var newData = make(map[string]interface{})
				for k, v := range datav {
					keys := strings.Split(k, ":")
					if len(keys) > 1 {
						if keys[0] != strconv.Itoa(m.ModelId) { // 关联采集
							if _, ok := kv[keys[1]]; !ok {
								// 获取关联模型kv值
								if err := getRelationModelKV(keys[0], kv); err != nil {
									continue
								}
							}
						}
						newData[kv[keys[1]]] = v
					} else {
						newData[k] = v
					}
				}
				m.Data, _ = json.Marshal(newData)

			case []interface{}:
				var list = make([]map[string]interface{}, 0)
				for _, data := range datav {
					var newData = make(map[string]interface{})
					for k, v := range data.(map[string]interface{}) {
						keys := strings.Split(k, ":")
						if keys[0] != strconv.Itoa(m.ModelId) { // 关联采集
							if _, ok := kv[keys[1]]; !ok {
								// 获取关联模型kv值
								if err := getRelationModelKV(keys[0], kv); err != nil {
									continue
								}
							}
						}
						newData[kv[keys[1]]] = v
					}
					list = append(list, newData)
				}
				m.Data, _ = json.Marshal(list)
			}

			m.CollectorName = ckv[m.CollectorId]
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
			Items: ml,
			Total: cnt,
		},
		Message: "OK",
	}

	c.JSON(http.StatusOK, res)
}

// 获取指定模型当天采集任务结果
func GetResultsByModelId(c *gin.Context) {
	modelId, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	var ml []governance.CollectTask
	if err := orm.DB.Where(&governance.CollectTask{ModelId: modelId}).
		Where("started_at > CURRENT_DATE and state != 'collecting'").Find(&ml).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	var total int
	var succeeded int
	var failed int
	for _, m := range ml {
		total += m.Total
		succeeded += m.Succeeded
		failed += m.Failed
	}

	var res = struct {
		Code    int         `json:"code"`
		Data    interface{} `json:"data"`
		Message string      `json:"message"`
	}{
		Code: 20000,
		Data: struct {
			Total     int         `json:"total"`
			Succeeded int         `json:"succeeded"`
			Failed    int         `json:"failed"`
			Items     interface{} `json:"items"`
		}{
			Total:     total,
			Succeeded: succeeded,
			Failed:    failed,
			Items:     ml,
		},
		Message: "OK",
	}

	c.JSON(http.StatusOK, res)
}

func getRelationModelKV(modelId interface{}, kv map[string]string) (err error) {
	var m resource.Model
	if err = orm.DB.Where("id = ?", modelId).First(&m).Error; err != nil {
		return
	}
	var attr struct {
		FormDesc map[string]struct {
			Label string
		}
	}
	json.Unmarshal(m.Attribute, &attr)
	for k, v := range attr.FormDesc {
		kv[k] = fmt.Sprintf("[%s] %s", m.Name, v.Label)
	}

	return
}
