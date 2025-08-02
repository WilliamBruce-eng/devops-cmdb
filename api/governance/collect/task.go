package collect

import (
	"crypto/md5"
	"encoding/hex"
	"errors"
	"fmt"
	"math"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"Micro/plugin/errno"
	"Micro/plugin/logger"
	"Micro/util/url"
	"Micro/v"
	"cmdb/api/governance/jobrunner/collect/ansible"
	"cmdb/api/governance/jobrunner/collect/config"
	"cmdb/api/governance/jobrunner/collect/jdbc"
	"cmdb/api/governance/jobrunner/collect/snmp"
	"cmdb/model/governance"
	"cmdb/orm"

	"github.com/gin-gonic/gin"
)

func Task(c *gin.Context) {
	var body struct {
		Way    []string          `json:"way" binding:"required"`
		Config config.Config     `json:"config" binding:"required"`
		Args   map[string]string `json:"args"` // 脚本/SQL参数值
		Output config.Output     `json:"output" binding:"required"`

		IP        string `json:"ip" binding:"required"`
		Port      int    `json:"port" binding:"required"`
		Account   string `json:"account" binding:"required"`
		DBName    string `json:"dbname"`
		Community string `json:"community"`
	}

	if err := c.Bind(&body); err != nil {
		errno.Abort(v.ErrBind, err, c)
	}
	// 采集方式
	var way = body.Way[0]
	if way == "inbuilt" {
		way = body.Way[1]
	}

	// jdbc还需判断dnname字段
	if way == "jdbc" {
		if body.DBName == "" {
			errno.Abort(v.ErrBind, errors.New("实例名称(dbname)不能为空"), c)
			return
		}
	}
	// snmp还需判断community字段
	if way == "snmp" {
		if body.Community == "" {
			errno.Abort(v.ErrBind, errors.New("团体名(community)不能为空"), c)
			return
		}
	}

	var cfg = &config.Collector{
		Way:    way,
		Config: body.Config,
		Output: body.Output,
	}
	if way == "jdbc" {
		cfg.Driver = body.Way[1]
	}

	var rs interface{}
	var err error

	// 获取账号信息
	account, _, err := config.LoadAccount(body.Account)
	if err != nil {
		errno.Abort(v.ErrBind, errors.New(fmt.Sprintf("获取账号(key:%s)信息失败：%s", body.Account, err.Error())), c)
		return
	}

	switch cfg.Way {
	case "facts", "command", "script", "winrm":
		// 脚本参数
		var args string
		if cfg.Way == "script" {
			h := md5.New()
			h.Write([]byte(fmt.Sprintf("collector-run-test-%d", time.Now().Nanosecond())))
			cfg.ScriptFile = ".script/" + hex.EncodeToString(h.Sum(nil))
			f, err := os.Create(cfg.ScriptFile)
			defer f.Close()
			if err != nil {
				logger.Error(err)
				errno.Abort(v.ErrDataParse, err, c)
				return
			} else {
				f.Write([]byte(cfg.Config.Content))
				// 获取脚本参数
				if len(body.Config.Args) > 0 {
					var arr []string
					for _, arg := range body.Config.Args {
						arr = append(arr, body.Args[arg])
					}
					args = strings.Join(arr, " ")
				}
			}
		}
		rs, err = ansible.Collect(cfg, args, body.IP, body.Port, account, nil, nil)

	case "jdbc":
		// 获取SQL参数
		var args = make(map[string]string)
		if len(body.Config.Args) > 0 {
			for _, arg := range body.Config.Args {
				args[arg] = body.Args[arg]
			}
		}
		rs, err = jdbc.Collect(cfg, args, body.IP, body.Port, body.DBName, account, nil, nil)

	case "snmp":
		rs, err = snmp.Collect(cfg, body.IP, body.Port, account, nil, nil)

	default:
		errno.Abort(v.ErrBind, errors.New("不支持该采集方式："+cfg.Way), c)
		return
	}

	if err != nil {
		errno.Abort(v.ErrDataParse, err, c)
		return
	}

	// 字段集
	var data = make(map[string]interface{})
	var fields []map[string]interface{}
	if rs != nil {
		if cfg.Output.Type == "array" {
			switch vv := rs.(type) {
			case []map[string]interface{}:
				if len(vv) > 0 {
					data = vv[0]
				} else {
					errno.Abort(v.ErrBind, errors.New(fmt.Sprintf("返回数据错误：%v", vv)), c)
					return
				}
			default:
				errno.Abort(v.ErrBind, errors.New("返回数据格式错误"), c)
				return
			}
		} else {
			switch vv := rs.(type) {
			case map[string]interface{}:
				data = vv
			default:
				errno.Abort(v.ErrBind, errors.New("返回数据格式错误"), c)
				return
			}
		}
	}
	for k, v := range data {
		switch value := v.(type) {
		case []map[string]interface{}:
			var children []map[string]interface{}
			if len(value) > 0 {
				item := value[0]
				for k1, v1 := range item {
					switch value1 := v1.(type) {
					case []map[string]interface{}:
						var children1 []map[string]interface{}
						if len(value1) > 0 {
							item1 := value1[0]
							for k2 := range item1 {
								children1 = append(children1, map[string]interface{}{
									"value": k2,
									"label": k2 + "字段说明",
								})
							}
						}
						children = append(children, map[string]interface{}{
							"value":    k1,
							"label":    k1 + "字段说明",
							"children": children1,
						})

					case map[string]interface{}:
						var children1 []map[string]interface{}
						for k2 := range value1 {
							children1 = append(children1, map[string]interface{}{
								"value": k2,
								"label": k2 + "字段说明",
							})
						}
						children = append(children, map[string]interface{}{
							"value":    k1,
							"label":    k1 + "字段说明",
							"children": children1,
						})

					default:
						children = append(children, map[string]interface{}{
							"value": k1,
							"label": k1 + "字段说明",
						})
					}
				}
			}
			fields = append(fields, map[string]interface{}{
				"value":    k,
				"label":    k + "字段说明",
				"children": children,
			})

		case map[string]interface{}:
			var children []map[string]interface{}
			for k1, v1 := range value {
				switch value1 := v1.(type) {
				case []map[string]interface{}:
					var children1 []map[string]interface{}
					if len(value1) > 0 {
						item1 := value1[0]
						for k2 := range item1 {
							children1 = append(children1, map[string]interface{}{
								"value": k2,
								"label": k2 + "字段说明",
							})
						}
					}
					children = append(children, map[string]interface{}{
						"value":    k1,
						"label":    k1 + "字段说明",
						"children": children1,
					})

				case map[string]interface{}:
					var children1 []map[string]interface{}
					for k2 := range value1 {
						children1 = append(children1, map[string]interface{}{
							"value": k2,
							"label": k2 + "字段说明",
						})
					}
					children = append(children, map[string]interface{}{
						"value":    k1,
						"label":    k1 + "字段说明",
						"children": children1,
					})

				default:
					children = append(children, map[string]interface{}{
						"value": k1,
						"label": k1 + "字段说明",
					})
				}
			}
			fields = append(fields, map[string]interface{}{
				"value":    k,
				"label":    k + "字段说明",
				"children": children,
			})

		default:
			fields = append(fields, map[string]interface{}{
				"value": k,
				"label": k + "字段说明",
			})
		}
	}

	var res = struct {
		Code    int         `json:"code"`
		Data    interface{} `json:"data"`
		Message string      `json:"mesaage"`
	}{
		Code: 20000,
		Data: struct {
			Items  interface{} `json:"items"`
			Fields interface{} `json:"fields"`
		}{
			Items:  rs,
			Fields: fields,
		},
		Message: "OK",
	}

	c.JSON(http.StatusOK, res)
}

func GetTaskById(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	var m governance.CollectTask
	if err := orm.DB.Where(&governance.CollectTask{ID: id}).First(&m).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	var res = struct {
		Code    int                    `json:"code"`
		Data    governance.CollectTask `json:"data"`
		Message string                 `json:"message"`
	}{
		Code:    20000,
		Data:    m,
		Message: "OK",
	}

	c.JSON(http.StatusOK, res)
}

func GetTasks(c *gin.Context) {
	p, err := url.GetParams(c)
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	var ml []*governance.CollectTask
	var cnt int
	if err := orm.DB.Model(&governance.CollectTask{}).Where(p.Where).Count(&cnt).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}
	if err := orm.DB.Where(p.Where).Order(p.Order).
		Limit(p.Limit).Offset(p.Offset).Find(&ml).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	// 计算状态为“采集中”的耗时时间
	for _, m := range ml {
		if m.State == "collecting" {
			m.Duration = int(math.Floor(time.Now().Sub(m.StartedAt).Seconds() + 8*3600 + 0.5))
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
