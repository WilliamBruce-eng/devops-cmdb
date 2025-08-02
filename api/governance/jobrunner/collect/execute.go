package collect

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"reflect"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"Micro/plugin/logger"
	"cmdb/api/governance/jobrunner/collect/ansible"
	"cmdb/api/governance/jobrunner/collect/compare"
	"cmdb/api/governance/jobrunner/collect/config"
	"cmdb/api/governance/jobrunner/collect/jdbc"
	"cmdb/api/governance/jobrunner/collect/snmp"
	"cmdb/model/governance"
	"cmdb/orm"
)

type collectInstance struct {
	ModelId            int                           // 资源模型ID
	InstanceID         int                           // 实例ID
	RelationModelId    int                           // 关联资源模型ID
	RelationInstanceId int                           // 关联资源实例ID
	Objective          map[string]interface{}        // 采集目标：input、args参数
	IP                 string                        // 实例IP
	Port               int                           // 实例端口
	Account            config.Account                // 采集器资源账号
	KV                 map[string]config.FieldConfig // 采集字段配置
	Defaults           map[string]interface{}        // 默认值

	TaskId      int         // 任务ID
	CollectorId int         // 采集器ID
	OutputType  string      // 输出格式
	Result      interface{} // 采集结果
	StartedAt   time.Time   // 采集时间
	Duration    int         // 采集时长
}

// 并发执行
func execute(taskId, modelId int, scC *config.CollectConfig, cfg *config.Collector) (succeeded, failed int) {
	wg := sync.WaitGroup{}
	wg.Add(len(cfg.Instances))
	maxCh := make(chan int, runtime.NumCPU()) // 以CPU核数并发采集

	var ci = &compare.CompareInstance{
		InstancesData: sync.Map{},
		IpKeys:        sync.Map{},
		Defaults:      sync.Map{},
		StatsData:     sync.Map{},
	}

	for index, instance := range cfg.Instances {
		go func(index int, instance map[string]interface{}, cfg *config.Collector) {
			maxCh <- 1

			rid := 0
			rmid := 0
			riid := 0
			if instance["id"] != nil {
				rid = instance["id"].(int)
			}
			if instance["rmid"] != nil {
				rmid = instance["rmid"].(int)
			}
			if instance["riid"] != nil {
				riid = instance["riid"].(int)
			}
			accountKey := fmt.Sprintf("%d:%d", modelId, cfg.ID)
			var m = &collectInstance{
				ModelId:            modelId,
				InstanceID:         rid,
				RelationModelId:    rmid,
				RelationInstanceId: riid,
				IP:                 "",
				Port:               0,
				Account:            scC.Account[accountKey],
				KV:                 scC.Mappings[cfg.ID],
				Defaults:           scC.Defaults,
				TaskId:             taskId,
				CollectorId:        cfg.ID,
				OutputType:         cfg.Output.Type,
				StartedAt:          time.Now(),
			}

			// IP地址
			if err := m.parseIp(cfg, instance); err != nil {
				failed += 1
				m.storeError(err.Error())
				wg.Done()
				<-maxCh
				return
			}

			// 端口
			if err := m.parsePort(cfg, instance); err != nil {
				failed += 1
				m.storeError(err.Error())
				wg.Done()
				<-maxCh
				return
			}

			// 数据采集
			if err := m.collectData(cfg, instance); err != nil {
				failed += 1
				m.storeError(err.Error())
				wg.Done()
				<-maxCh
				return
			}

			// 数据入库
			succeeded += 1
			m.storeResult(ci)
			wg.Done()
			<-maxCh
		}(index, instance, cfg)
	}

	// 等待所有采集任务完成
	wg.Wait()

	return
}

// IP地址处理
func (m *collectInstance) parseIp(cfg *config.Collector, instance map[string]interface{}) (err error) {
	if v, ok := cfg.Input["ip"]; ok {
		// 来源于扫描
		if ip, ok := instance["input::ip"]; ok && ip != nil {
			m.IP = fmt.Sprintf("%v", ip)
			// m.Defaults[v.Value.(string)] = m.IP
		} else {
			if v.Source == "field" {
				if v1, ok1 := instance[v.Value.(string)]; ok1 && v1 != nil {
					switch vv := v1.(type) {
					case []interface{}:
						if len(vv) > 0 {
							m.IP = vv[0].(string)
						} else {
							err = errors.New(fmt.Sprintf("实例IP地址为空或不存在（IP对应的key为%s），实例信息：%v", v.Value, instance))
						}
					case string:
						m.IP = vv
					}
				} else {
					err = errors.New(fmt.Sprintf("实例IP地址为空或不存在（IP对应的key为%s），实例信息：%v", v.Value, instance))
				}
			} else {
				m.IP = v.Value.(string)
			}
		}
	} else {
		err = errors.New(fmt.Sprintf("采集器未配置ip参数，实例信息：%v", instance))
	}

	return
}

// 端口处理
func (m *collectInstance) parsePort(cfg *config.Collector, instance map[string]interface{}) (err error) {
	if v, ok := cfg.Input["port"]; ok {
		if port, ok := instance["input::port"]; ok && port != nil {
			switch vv := port.(type) {
			case string:
				m.Port, _ = strconv.Atoi(port.(string))
			case int:
				m.Port = vv
			default:
				typeof := reflect.TypeOf(port)
				err = errors.New(fmt.Sprintf("端口port参数类型错误：%v, %v, %v", vv, typeof.Name(), typeof.Kind()))
				return
			}
			// m.Defaults[v.Value.(string)] = m.Port
		} else {
			if v.Source == "field" {
				if v1, ok1 := instance[v.Value.(string)]; ok1 {
					if v1 == nil || v1 == "" {
						err = errors.New(fmt.Sprintf("采集器port参数值为空，实例信息：%v", instance))
					} else {
						switch vv := v1.(type) {
						case int:
							m.Port = vv
						case float64:
							m.Port = int(vv)
						case string:
							m.Port, err = strconv.Atoi(vv)
							if err != nil {
								err = errors.New(fmt.Sprintf("采集器port参数错误，port值：%v", vv))
							}
						default:
							typeof := reflect.TypeOf(v)
							err = errors.New(fmt.Sprintf("采集器port参数类型错误：%v, %v, %v", vv, typeof.Name(), typeof.Kind()))
						}
					}
				}
			} else {
				m.Port, _ = strconv.Atoi(v.Value.(string))
			}
		}
	} else {
		err = errors.New(fmt.Sprintf("采集器未配置port参数，实例信息：%v", instance))
	}

	return
}

// 采集数据
func (m *collectInstance) collectData(cfg *config.Collector, instance map[string]interface{}) (err error) {
	m.Objective = make(map[string]interface{})
	switch cfg.Way {
	case "facts", "command", "script", "winrm":
		// ssh端口号，默认22
		if m.Port == 0 {
			m.Port = config.SSHPORT
		}

		// 采集目标
		m.Objective["ip"] = m.IP
		m.Objective["port"] = m.Port

		// 脚本参数
		var args string
		if cfg.Way == "script" {
			// 生成脚本文件
			if err = genScriptFile(cfg.ScriptFile, cfg.Config.Content); err != nil {
				logger.Error(fmt.Sprintf("生成脚本文件出错，脚本信息：%v", cfg.ScriptFile))
				return
			}
			// 获取脚本参数
			if len(cfg.Args) > 0 {
				var arr []string
				for _, arg := range cfg.Args {
					if v, ok := instance["args::"+arg.Key]; ok && v != nil {
						arr = append(arr, fmt.Sprintf("%v", v))
					} else {
						if arg.Source == "field" {
							if v1, ok1 := instance[arg.Value.(string)]; ok1 {
								// 参数处理
								switch vv := v1.(type) {
								case []interface{}:
									arr = append(arr, fmt.Sprintf("%v", vv[0]))
								default:
									arr = append(arr, fmt.Sprintf("%v", vv))
								}
							} else {
								logger.Error(fmt.Sprintf("获取脚本参数%s对应的值%s出错，实例信息：%v", arg.Key, arg.Value, instance))
								return
							}
						} else {
							arr = append(arr, arg.Value.(string))
						}
					}
				}
				args = strings.Join(arr, " ")
				m.Objective["script"] = args
			}
		}

		m.Result, err = ansible.Collect(cfg, args, m.IP, m.Port, m.Account, m.KV, m.Defaults)

	case "jdbc":
		// 判断端口是否存在
		if m.Port == 0 {
			logger.Error(fmt.Sprintf("实例端口为空，实例信息：%v", instance))
			return
		}
		// 判断DBName是否存在
		var dbname string
		if v, ok := cfg.Input["dbname"]; ok {
			// 来源于扫描
			if name, ok := instance["input::dbname"]; ok && name != nil {
				dbname = name.(string)
			} else {
				if v.Source == "field" {
					if v1, ok1 := instance[v.Value.(string)]; ok1 && v1 != nil {
						dbname = v1.(string)
					} else {
						logger.Error(fmt.Sprintf("实例dbname为空或不存在（dbname对应的key为%s），实例信息：%v", v.Value, instance))
						return
					}
				} else {
					dbname = v.Value.(string)
				}
			}
		} else {
			logger.Error("采集器未配置dbname参数")
			return
		}

		if dbname != "" {
			// 采集目标
			m.Objective["ip"] = m.IP
			m.Objective["port"] = m.Port
			m.Objective["dbname"] = dbname

			// 获取SQL参数
			var args = make(map[string]string)
			if len(cfg.Args) > 0 {
				for _, arg := range cfg.Args {
					// 来源于扫描
					if v, ok := instance["args::"+arg.Key]; ok && v != nil {
						args[arg.Key] = fmt.Sprintf("%v", v)
					} else {
						if arg.Source == "field" {
							if v1, ok1 := instance[arg.Value.(string)]; ok1 {
								// 参数处理
								switch vv := v1.(type) {
								case []interface{}:
									args[arg.Key] = fmt.Sprintf("%v", vv[0])
								default:
									args[arg.Key] = fmt.Sprintf("%v", vv)
								}
							} else {
								logger.Error(fmt.Sprintf("获取SQL参数%s对应的值%s出错，实例信息：%v", arg.Key, arg.Value, instance))
								return
							}
						} else {
							args[arg.Key] = arg.Value.(string)
						}
					}
				}
				m.Objective["sql"] = args
			}

			m.Result, err = jdbc.Collect(cfg, args, m.IP, m.Port, dbname, m.Account, m.KV, m.Defaults)
		}

	case "snmp":
		// snmp端口号，默认161
		if m.Port == 0 {
			m.Port = config.SNMPPORT
		}
		// snmp Community，默认为public
		var community string
		if v, ok := cfg.Input["community"]; ok {
			// 来源于扫描
			if public, ok := instance["input::community"]; ok && public != nil {
				community = public.(string)
			} else {
				if v.Source == "field" {
					if v1, ok1 := instance[v.Value.(string)]; ok1 && v1 != nil {
						community = v1.(string)
					}
				} else {
					if v.Value != "" {
						community = v.Value.(string)
					}
				}
			}
		}
		if community == "" {
			community = config.SNMPCOMMUNITY
		}

		// 采集目标
		m.Objective["ip"] = m.IP
		m.Objective["port"] = m.Port

		m.Result, err = snmp.Collect(cfg, m.IP, m.Port, m.Account, m.KV, m.Defaults)

	default:
		err = errors.New("采集方式错误：" + cfg.Way)
	}

	return
}

// 采集结果入库
func (m *collectInstance) storeResult(ci *compare.CompareInstance) {
	if m.Result != nil {
		res := m.newResult("succeeded", "")
		res.Data, _ = json.Marshal(m.Result)
		if m.OutputType == "array" {
			res.Type = "array" // Type默认为object
		}
		if err := orm.DB.Create(&res).Error; err != nil {
			logger.Error("采集数据入库失败：" + err.Error())
		}
		// 数据比对
		go compare.CompareResult(res, ci)
	} else {
		res := m.newResult("failed", "未采集到数据")
		if err := orm.DB.Create(&res).Error; err != nil {
			logger.Error("采集数据入库失败：" + err.Error())
		}
	}
}

// 错误信息入库
func (m *collectInstance) storeError(message string) {
	res := m.newResult("failed", message)
	if err := orm.DB.Create(&res).Error; err != nil {
		logger.Error("采集数据入库失败：" + err.Error())
	}
}

// 生成结果数据
func (m *collectInstance) newResult(state, message string) governance.CollectResult {
	objective, _ := json.Marshal(m.Objective)
	return governance.CollectResult{
		TaskId:             m.TaskId,
		CollectorId:        m.CollectorId,
		ModelId:            m.ModelId,
		InstanceId:         m.InstanceID,
		RelationModelId:    m.RelationModelId,
		RelationInstanceId: m.RelationInstanceId,
		Objective:          objective,
		State:              state,
		Message:            message,
		StartedAt:          m.StartedAt,
		Duration:           int(math.Floor(time.Now().Sub(m.StartedAt).Seconds() + 0.5)),
	}
}

// 生成脚本文件
func genScriptFile(name, content string) (err error) {
	_, err = os.Stat(name)
	if err == nil {
		return
	}
	if os.IsNotExist(err) {
		f, err1 := os.Create(name)
		defer f.Close()
		if err1 != nil {
			err = errors.New("创建文件出错：" + err1.Error())
			return
		} else {
			f.Write([]byte(content))
		}
	}

	return nil
}
