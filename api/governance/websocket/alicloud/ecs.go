package alicloud

import (
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"time"

	"Micro/plugin/errno"
	"Micro/plugin/logger"
	"Micro/v"
	"cmdb/api/cloud/alicloud"
	"cmdb/api/governance/jobrunner/collect/config"
	"cmdb/model/resource"
	"cmdb/orm"

	ecs20140526 "github.com/alibabacloud-go/ecs-20140526/client"
	"github.com/alibabacloud-go/tea/tea"
	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"github.com/gqcn/structs"
)

// 扫描结果（记录扫描到的实例列表）
type ecsScanResult struct {
	Instances []*ecs20140526.DescribeInstancesResponseBodyInstancesInstance `json:"instances"`
}

// 通过ws发送的实例数据
type wsEcsItem struct {
	InstanceId       *string   `json:"InstanceId"`
	InstanceName     *string   `json:"InstanceName"`
	InstanceType     *string   `json:"InstanceType"`
	Hostname         *string   `json:"Hostname"`
	PrivateIpAddress []*string `json:"PrivateIpAddress"`
	PublicIpAddress  []*string `json:"PublicIpAddress"`
	Status           *string   `json:"Status"`
	RegionId         *string   `json:"RegionId"`
}

func SyncEcs(c *gin.Context) {
	modelId, err := strconv.Atoi(c.DefaultQuery("model_id", ""))
	if err != nil {
		errno.Abort(v.ErrBind, errors.New("model_id参数为空或未指定"), c)
		return
	}

	collectorId, err := strconv.Atoi(c.DefaultQuery("collector_id", ""))
	if err != nil {
		errno.Abort(v.ErrBind, errors.New("collector_id参数为空或未指定"), c)
		return
	}

	regions := c.DefaultQuery("regions", "")
	if regions == "" {
		errno.Abort(v.ErrBind, errors.New("regions参数为空或未指定"), c)
		return
	}

	accountKey := c.DefaultQuery("account_key", "")
	if accountKey == "" {
		errno.Abort(v.ErrBind, errors.New("account_key参数为空或未指定"), c)
		return
	}

	cnf, err := alicloud.GetConfig(accountKey)
	if err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	ws, err := upGrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}
	defer ws.Close()

	var m = &ecsScanResult{}
	client, err := alicloud.NewEcsClient(&cnf.AccessKeyId, &cnf.AccessKeySecret)
	if err != nil {
		errno.Abort(v.ErrDatabase, err, c)
	}

	regionIds := strings.Split(regions, ",")
	for _, regionId := range regionIds {
		var request = &ecs20140526.DescribeInstancesRequest{
			RegionId: &regionId,
		}
		var pageNumber = tea.Int32(1)
		var pageSize = tea.Int32(50)
		m.describeEcsInstances(ws, regionId, request, client, pageNumber, pageSize, modelId)
	}

	for {
		// 读取ws中的数据
		var msg wsMessage
		if err := ws.ReadJSON(&msg); err != nil {
			errno.Abort(v.ErrDatabase, err, c)
			break
		}

		// []string转换为map
		var ids = make(map[string]bool)
		for _, id := range msg.InstanceIds {
			ids[id] = true
		}

		collectorConfig, defaultValue, _, _, _, _, err := config.GetModelCollectConfig(modelId)
		if err != nil {
			// 发送关闭信号
			ws.WriteMessage(websocket.CloseMessage, []byte{})
			break
		}

		for _, instance := range m.Instances {
			id := tea.StringValue(instance.InstanceId)
			if _, found := ids[id]; found {
				// struct转化为map
				insMap := structs.Map(instance)

				var meta = map[string]interface{}{
					"Type":       "ECS",
					"InstanceId": id,
					"RegionId":   instance.RegionId,
				}
				meta[alicloud.InstanceIdKeyMap["ecs"].([]string)[1]] = id

				// 默认值赋值
				for defK, defV := range defaultValue {
					if defV != nil {
						meta[defK] = defV
					}
				}

				// 循环获取自动采集字段并转换赋值
				for k, v := range collectorConfig[collectorId] {
					key := strings.Split(k, ":")[1]
					if v.HasFormat { // 格式化字段
						switch v.FormatConfig.Type {
						case "combine":
							var values []string
							for _, rule := range v.FormatConfig.CombineRules {
								if rule.Type == "field" {
									if value, ok := insMap[rule.Fields[0]]; ok {
										for i := 1; i < len(rule.Fields); i++ {
											var obj map[string]interface{}
											b, _ := json.Marshal(value)
											json.Unmarshal(b, &obj)
											value = obj[rule.Fields[i]]
										}

										values = append(values, tea.StringValue(value.(*string)))
									}
								} else {
									values = append(values, rule.Value)
								}
							}
							meta[key] = strings.Join(values, "")

						case "regexp", "array":
							if value, ok := insMap[v.Fields[0]]; ok {
								for i := 1; i < len(v.Fields); i++ {
									var obj map[string]interface{}
									b, _ := json.Marshal(value)
									json.Unmarshal(b, &obj)
									value = obj[v.Fields[i]]
								}

								if v.FormatConfig.Type == "array" {
									switch vv := value.(type) {
									case []interface{}:
										if index, err := strconv.Atoi(v.FormatConfig.Value); err == nil {
											if index > -1 && index < len(vv) {
												meta[key] = vv[index]
											} else {
												logger.Error("字段格式化配置参数值（数组下标index）范围错误：" + v.FormatConfig.Value)
											}
										} else {
											logger.Error("字段格式化配置参数值（数组下标index）错误")
										}
									default:
										logger.Error("值类型不是数组（列表）")
									}
								}
							} else {
								// todo regexp
							}
						}

					} else {
						if value, ok := insMap[v.Fields[0]]; ok {
							for i := 1; i < len(v.Fields); i++ {
								var obj map[string]interface{}
								b, _ := json.Marshal(value)
								json.Unmarshal(b, &obj)
								value = obj[v.Fields[i]]
							}

							meta[key] = value
						}
					}
				}

				var data = map[string]interface{}{
					"type":       "import",
					"instanceId": id,
					"state":      "succeed",
				}
				metab, _ := json.Marshal(meta)
				if err := orm.DB.Create(&resource.Instance{ModelId: modelId, Meta: metab}).Error; err != nil {
					logger.Error("导入失败：" + err.Error())
					data["state"] = "failed"
				}
				// 发送资源导入结果
				ws.WriteJSON(data)

				time.Sleep(time.Millisecond * 17)
			}
		}
	}

	// 发送关闭信号
	ws.WriteMessage(websocket.CloseMessage, []byte{})
}

func (m *ecsScanResult) describeEcsInstances(ws *websocket.Conn, regionId string,
	request *ecs20140526.DescribeInstancesRequest, client *ecs20140526.Client,
	pageNumber, pageSize *int32, id int) {
	request.PageNumber = pageNumber
	request.PageSize = pageSize
	response, err := client.DescribeInstances(request)
	if err != nil {
		var data = map[string]interface{}{
			"type":     "scan",
			"regionId": regionId,
			"state":    "failed",
			"error":    err.Error(),
		}
		ws.WriteJSON(data)
		logger.Error("调用client.DescribeInstances()出错：" + err.Error())
		return
	}

	total := tea.Int32Value(response.Body.TotalCount)
	if total > 0 {
		instances, err := m.getNotExistEcsInstances(response, id)
		if err != nil {
			logger.Error("获取未导入实例列表出错：" + err.Error())
		} else {
			var data = map[string]interface{}{
				"type":     "scan",
				"regionId": regionId,
				"items":    instances,
				"total":    total,
				"state":    "succeed",
			}
			// ws写入数据
			ws.WriteJSON(data)
		}

		page := tea.Int32Value(pageNumber)
		size := tea.Int32Value(pageSize)
		if total > page*size {
			request.PageNumber = tea.Int32(page + 1)
			m.describeEcsInstances(ws, regionId, request, client, request.PageNumber, request.PageSize, id)
		}
	}

	var data = map[string]interface{}{
		"type":     "scan",
		"regionId": regionId,
		"total":    0,
		"state":    "succeed",
	}
	// ws写入数据
	ws.WriteJSON(data)
}

// 获取还未导入CMDB的实例列表
func (m *ecsScanResult) getNotExistEcsInstances(response *ecs20140526.DescribeInstancesResponse,
	id int) (interface{}, error) {
	var ids []string
	for _, instance := range response.Body.Instances.Instance {
		ids = append(ids, tea.StringValue(instance.InstanceId))
	}

	instanceKey := alicloud.InstanceIdKeyMap["ecs"].([]string)[1]
	var rows []struct {
		Meta json.RawMessage `json:"meta"`
	}
	var sql = "select meta from cmdb_instances where model_id = ? and meta->>? in (?)"
	if err := orm.DB.Raw(sql, id, instanceKey, ids).Scan(&rows).Error; err != nil {
		return nil, err
	}

	var exists = make(map[string]bool)
	for _, row := range rows {
		var meta map[string]interface{}
		json.Unmarshal(row.Meta, &meta)
		exists[meta[instanceKey].(string)] = true
	}

	var items []wsEcsItem
	for _, instance := range response.Body.Instances.Instance {
		if _, ok := exists[tea.StringValue(instance.InstanceId)]; !ok {
			m.Instances = append(m.Instances, instance)
			items = append(items, wsEcsItem{
				InstanceId:       instance.InstanceId,
				InstanceName:     instance.InstanceName,
				InstanceType:     instance.InstanceType,
				Hostname:         instance.HostName,
				PrivateIpAddress: instance.VpcAttributes.PrivateIpAddress.IpAddress,
				PublicIpAddress:  instance.PublicIpAddress.IpAddress,
				Status:           instance.Status,
				RegionId:         instance.RegionId,
			})
		}
	}

	return items, nil
}
