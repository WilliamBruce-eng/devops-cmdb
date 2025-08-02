package alicloud

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"strings"

	"Micro/plugin/logger"
	"cmdb/orm"

	"github.com/alibabacloud-go/tea/tea"
)

type compareInfo struct {
	Key  string      `json:"key"`
	Old  interface{} `json:"old"`
	New  interface{} `json:"new"`
	Type string      `json:"type"`
}

// 比对数据
func compareData(old, new map[string]interface{}) (compares []compareInfo, sets []string) {
	for k, v := range new {
		var key string
		keys := strings.Split(k, ":")
		if len(keys) == 1 {
			key = keys[0]
		} else if len(keys) == 3 {
			key = keys[1]
		} else {
			logger.Error("资源模型Key格式错误：" + k)
			continue
		}
		if v != nil { // bugfix: <panic: runtime error: invalid memory address or nil pointer dereference>
			if value, ok := old[key]; ok {
				n, _ := json.Marshal(v)
				o, _ := json.Marshal(value)
				if bytes.Equal(n, o) {
					continue
				} else {
					compares = append(compares, compareInfo{
						Key:  key,
						Old:  old[key],
						New:  v,
						Type: "change",
					})
				}
			} else {
				compares = append(compares, compareInfo{
					Key:  key,
					New:  v,
					Type: "new",
				})
			}

			if set, err := reflectValue(key, v); err == nil {
				sets = append(sets, set)
			}
		}
	}

	return
}

func reflectValue(k string, v interface{}) (set string, err error) {
	switch vv := v.(type) {
	case int, int32, int64, float32, float64:
		set = fmt.Sprintf("\"%s\": %v", k, vv)
	case string:
		set = fmt.Sprintf("\"%s\": \"%v\"", k, vv)
	case *int:
		set = fmt.Sprintf("\"%s\": %v", k, tea.IntValue(vv))
	case *int32:
		set = fmt.Sprintf("\"%s\": %v", k, tea.Int32Value(vv))
	case *int64:
		set = fmt.Sprintf("\"%s\": %v", k, tea.Int64Value(vv))
	case *float32:
		set = fmt.Sprintf("\"%s\": %v", k, tea.Float32Value(vv))
	case *float64:
		set = fmt.Sprintf("\"%s\": %v", k, tea.Float64Value(vv))
	case *string:
		set = fmt.Sprintf("\"%s\": \"%v\"", k, tea.StringValue(vv))
	default:
		typeof := reflect.TypeOf(v)
		err = errors.New(fmt.Sprintf("compareData() type reflect error: (%s:%v), %v, %v", k, v, typeof.Name(), typeof.Kind()))
		logger.Error(err.Error())
	}

	return
}

// 更新数据
func updateInstance(id int, sets []string) error {
	var sql = fmt.Sprintf("update cmdb_instances set meta = meta || '{%s}'::jsonb where id = %d", strings.Join(sets, ", "), id)
	return orm.DB.Exec(sql).Error
}
