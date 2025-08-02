package jumpserver

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/ioutil"
	"log"
	"net/http"

	"Micro/plugin/errno"
	"Micro/plugin/logger"
	"Micro/v"
	"cmdb/model"
	"cmdb/orm"

	"github.com/gin-gonic/gin"
)

func Init(c *gin.Context) {
	// 删除同步记录
	if err := orm.DB.Delete(&model.JmsSync{}).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	client := &http.Client{}

	assets, err := getJmsAssets()
	if err != nil {
		errno.Abort(v.ErrDatabase, errors.New("获取jumpserver已同步主机失败："+err.Error()), c)
		return
	}

	for _, id := range assets {
		url := JMS + "/api/v1/assets/assets/" + id + "/"
		req, err := http.NewRequest("DELETE", url, nil)
		req.Header.Add("Content-Type", "application/json")
		req.Header.Add("Authorization", "Token "+Token)
		req.Header.Add("X-JMS-ORG", Org)
		resp, err := client.Do(req)
		if err != nil {
			log.Fatal(err)
		}
		defer resp.Body.Close()
		body, err := ioutil.ReadAll(resp.Body)
		if err != nil {
			log.Fatal(err)
			fmt.Println(string(body))
		}
	}

	nodes, err := getJmsNodes()
	if err != nil {
		errno.Abort(v.ErrDatabase, errors.New("获取jumpserver已同步节点失败："+err.Error()), c)
		return
	}

	for _, id := range nodes {
		/* if m.Value == "测试组织2" {
			continue
		} */
		url := JMS + "/api/v1/assets/nodes/" + id + "/"
		req, err := http.NewRequest("DELETE", url, nil)
		req.Header.Add("Content-Type", "application/json")
		req.Header.Add("Authorization", "Token "+Token)
		req.Header.Add("X-JMS-ORG", Org)
		resp, err := client.Do(req)
		if err != nil {
			log.Fatal(err)
		}
		defer resp.Body.Close()
		body, err := ioutil.ReadAll(resp.Body)
		if err != nil {
			log.Fatal(err)
			fmt.Println(string(body))
		}
	}

	var res = struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	}{
		Code:    20000,
		Message: "OK",
	}

	c.JSON(http.StatusOK, res)
}

func Sync(c *gin.Context) {
	// 已同步的应用和集群
	syncedApp := make(map[int]model.JmsSync)
	// 已同步的主机
	syncedHost := make(map[string]model.JmsSync)
	var ml []model.JmsSync
	if err := orm.DB.Find(&ml).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}
	for _, m := range ml {
		if m.Type == "主机" {
			syncedHost[m.Name] = m
		} else {
			syncedApp[m.InstanceId] = m
		}
	}

	// 本次同步的实例ID，用来对比判断需要删除的jms节点
	appIds := make(map[int]bool)
	hostNames := make(map[string]bool)

	// 同步所有业务应用 / 应用集群
	var rows []struct {
		AppId       int    `json:"app_id"`
		AppName     string `json:"app_name"`
		ClusterId   int    `json:"cluster_id"`
		ClusterName string `json:"cluster_name"`
	}
	var sql = `select 
			i1.id as app_id, concat(i1.meta->>'key_1597717363847', '(', i1.meta->>'key_1597717353086', ')') as app_name, 
			i2.id as cluster_id, i2.meta->>'key_1597720083602' as cluster_name 
		from 
			cmdb_instances i1 left join cmdb_instance_relations r on i1.id = r.source left join cmdb_instances i2 on r.target = i2.id 
		where 
			r.relation = 37`
	if err := orm.DB.Raw(sql).Scan(&rows).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	type request struct {
		Value     string `json:"value"`
		FullValue string `json:"full_value"`
	}

	for _, row := range rows {
		appIds[row.AppId] = true
		appIds[row.ClusterId] = true
		// 同步业务应用节点
		r := &request{
			Value:     row.AppName,
			FullValue: row.AppName,
		}
		data, _ := json.Marshal(r)
		if value, ok := syncedApp[row.AppId]; ok {
			if row.AppName != value.Name {
				url := JMS + "/api/v1/assets/nodes/" + value.NodeId + "/"
				id, body, err := doRequest("PATCH", url, data)
				if err != nil {
					continue
				}
				// 同步记录更新
				if err := orm.DB.Model(&model.JmsSync{}).Where("id = ?", value.ID).
					Update(&model.JmsSync{Name: row.AppName, Message: body}).Error; err != nil {
					fmt.Println(fmt.Sprintf("同步记录更新失败：%v", err.Error()))
				}
				if id != "" {
					syncedApp[row.AppId] = model.JmsSync{
						NodeId: id,
						Name:   row.AppName,
					}
				}
			}
		} else {
			url := JMS + "/api/v1/assets/nodes/" + NodeId + "/children/"
			fmt.Println("url", url)
			id, body, err := doRequest("POST", url, data)
			if err != nil {
				continue
			}
			// 同步记录入库
			var m = model.JmsSync{
				InstanceId: row.AppId,
				Type:       "应用",
				NodeId:     id,
				Name:       row.AppName,
			}
			if id == "" {
				m.Message = body
			}
			if err := orm.DB.Create(&m).Error; err != nil {
				fmt.Println(fmt.Sprintf("同步记录入库失败：%v", err.Error()))
			}
			if id != "" {
				syncedApp[row.AppId] = m
			}
		}

		if _, ok := syncedApp[row.ClusterId]; !ok {
			if value, ok1 := syncedApp[row.AppId]; ok1 && value.NodeId != "" {
				// 同步应用集群节点
				url := JMS + "/api/v1/assets/nodes/" + value.NodeId + "/children/"
				r := &request{
					Value:     row.ClusterName,
					FullValue: row.ClusterName,
				}
				data, _ := json.Marshal(r)
				id, body, err := doRequest("POST", url, data)
				if err != nil {
					continue
				}
				// 同步记录入库
				var m = model.JmsSync{
					InstanceId: row.ClusterId,
					Type:       "集群",
					NodeId:     id,
					Name:       row.ClusterName,
				}
				if id == "" {
					m.Message = body
				}
				if err := orm.DB.Create(&m).Error; err != nil {
					fmt.Println(fmt.Sprintf("同步记录入库失败：%v", err.Error()))
				}
				if id != "" {
					syncedApp[row.ClusterId] = m
				}
			} else {
				fmt.Println(fmt.Sprintf("业务应用未同步：%v", row))
			}
		}
	}

	// 同步主机
	var hosts []struct {
		ID        int    `json:"id"`         // 主机ID
		ClusterId int    `json:"cluster_id"` // 应用集群ID
		Name      string `json:"name"`       // 主机名
		IP        string `json:"ip"`         // IP地址
		Port      string `json:"port"`       // 端口
		OS        string `json:"os"`         // 操作系统类型
	}
	sql = `select
			i1.id, i2.id as cluster_id, i1.meta->>'key_1598494273983' as name, i1.meta->>'key_1623049395652' as ip, '22' as port,
			case when i1.meta->>'key_1598437358412' = 'Windows' then 'Windows' else 'Linux' end as os
		from
			cmdb_instances i1, cmdb_instance_relations r, cmdb_instances i2
		where
			r.relation = 44 and i1.id = r.target and i2.id = r.source
		union
		select
			i1.id, i2.id as cluster_id, i1.meta->>'key_1598494273983' as name, i1.meta->>'key_1618470408285' as ip, i1.meta->>'key_1622719463762' as port,
			case when i1.meta->>'key_1605772801263' = 'Windows' then 'Windows' else 'Linux' end as os
		from
			cmdb_instances i1, cmdb_instance_relations r, cmdb_instances i2
		where
			r.relation = 45 and i1.id = r.target and i2.id = r.source
		union
		select
			i1.id, i2.id as cluster_id, i1.meta->>'key_1598494273983' as name, i1.meta->>'key_1618817184877' as ip, i1.meta->>'key_1622717946660' as port,
			case when i1.meta->>'key_1598437358412' = 'Windows' then 'Windows' else 'Linux' end as os
		from
			cmdb_instances i1, cmdb_instance_relations r, cmdb_instances i2
		where
			r.relation = 46 and i1.id = r.target and i2.id = r.source`
	if err := orm.DB.Raw(sql).Scan(&hosts).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	type hostRequest struct {
		Hostname  string   `json:"hostname"`
		IP        string   `json:"ip"`
		Nodes     []string `json:"nodes"`
		Platform  string   `json:"platform"`
		Protocols []string `json:"protocols"`
	}

	for _, host := range hosts {
		hostname := fmt.Sprintf("[%d] %s", host.ClusterId, host.Name)
		hostNames[hostname] = true
		if host.Port == "禁用" {
			// 跳过
			continue
		}
		// 获取IP地址
		var ip string
		if host.IP != "" {
			var ips []string
			json.Unmarshal([]byte(host.IP), &ips)
			if len(ips) > 0 {
				ip = ips[0]
			} else {
				continue
			}

			// 协议
			var protocol string
			if host.OS == "Windows" {
				protocol = "rdp/3389"
			} else {
				protocol = fmt.Sprintf("ssh/%s", host.Port)
			}
			r := &hostRequest{
				Hostname:  hostname,
				IP:        ip,
				Protocols: []string{protocol},
				Platform:  host.OS,
			}

			// 同步主机节点
			if value, ok := syncedHost[hostname]; ok {
				if value.Name != hostname || value.IP != ip || value.Port != host.Port || value.OS != host.OS {
					url := JMS + "/api/v1/assets/assets/" + value.NodeId + "/"
					r.Nodes = []string{syncedApp[host.ClusterId].NodeId}
					data, _ := json.Marshal(r)
					id, body, err := doRequest("PUT", url, data)
					if err != nil {
						continue
					}
					// 同步记录更新
					if err := orm.DB.Model(&model.JmsSync{}).Where("id = ?", value.ID).
						Update(&model.JmsSync{Name: hostname, IP: ip, Port: host.Port, OS: host.OS, Message: body}).Error; err != nil {
						fmt.Println(fmt.Sprintf("同步记录更新失败：%v", err.Error()))
					}
					if id != "" {
						syncedHost[hostname] = model.JmsSync{
							InstanceId: host.ID,
							NodeId:     id,
							Name:       hostname,
							IP:         ip,
							Port:       host.Port,
							OS:         host.OS,
						}
					}
				}
			} else {
				if value, ok := syncedApp[host.ClusterId]; ok {
					url := JMS + "/api/v1/assets/assets/"
					r.Nodes = []string{value.NodeId}
					data, _ := json.Marshal(r)
					id, body, err := doRequest("POST", url, data)
					if err != nil {
						logger.Error(err)
					}
					// 同步记录入库
					var m = model.JmsSync{
						InstanceId: host.ID,
						Type:       "主机",
						NodeId:     id,
						Name:       hostname,
						IP:         ip,
						Port:       host.Port,
						OS:         host.OS,
					}
					if id == "" {
						m.Message = body
					}
					if err := orm.DB.Create(&m).Error; err != nil {
						fmt.Println(fmt.Sprintf("同步记录入库失败：%v", err.Error()))
					}
					if id != "" {
						syncedHost[hostname] = m
					}
				} else {
					fmt.Println(fmt.Sprintf("节点对应的应用集群未同步：%v", host))
				}
			}
		}
	}

	// 判断是否有需要删除的节点
	for k, v := range syncedHost {
		if _, ok := hostNames[k]; !ok {
			// 删除
			body, err := doDelete("assets", v.NodeId)
			if err != nil {
				v.Message = body
				if err := orm.DB.Save(&v).Error; err != nil {
					fmt.Println(fmt.Sprintf("删除节点信息时更新message失败：%v", v))
				}
			} else {
				if v.ID > 0 {
					if err := orm.DB.Delete(&v).Error; err != nil {
						fmt.Println(fmt.Sprintf("删除节点信息时失败：%v", v))
					}
				}
			}
		}
	}
	for k, v := range syncedApp {
		if _, ok := appIds[k]; !ok {
			// 删除
			body, err := doDelete("nodes", v.NodeId)
			if err != nil {
				v.Message = body
				if err := orm.DB.Save(&v).Error; err != nil {
					fmt.Println(fmt.Sprintf("删除节点信息时更新message失败：%v", v))
				}
			} else {
				if v.ID > 0 {
					if err := orm.DB.Delete(&v).Error; err != nil {
						fmt.Println(fmt.Sprintf("删除节点信息时失败：%v", v))
					}
				}
			}
		}
	}

	var res = struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	}{
		Code:    20000,
		Message: "OK",
	}

	c.JSON(http.StatusOK, res)
}

func getJmsAssets() (assets map[string]string, err error) {
	client := &http.Client{}
	url := JMS + "/api/v1/assets/assets/"
	req, err := http.NewRequest("GET", url, nil)
	req.Header.Add("Content-Type", "application/json")
	req.Header.Add("Authorization", "Token "+Token)
	req.Header.Add("X-JMS-ORG", Org)
	resp, err := client.Do(req)
	if err != nil {
		log.Fatal(err)
		return
	}
	defer resp.Body.Close()
	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		log.Fatal(err)
		return
	}
	var results []struct {
		ID       string `json:"id"`
		Hostname string `json:"hostname"`
	}
	json.Unmarshal(body, &results)

	assets = make(map[string]string)
	for _, result := range results {
		assets[result.Hostname] = result.ID
	}

	return
}

func getJmsNodes() (nodes map[string]string, err error) {
	client := &http.Client{}
	url := JMS + "/api/v1/assets/nodes/"
	req, err := http.NewRequest("GET", url, nil)
	req.Header.Add("Content-Type", "application/json")
	req.Header.Add("Authorization", "Token "+Token)
	req.Header.Add("X-JMS-ORG", Org)
	resp, err := client.Do(req)
	if err != nil {
		log.Fatal(err)
		return
	}
	defer resp.Body.Close()
	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		log.Fatal(err)
		return
	}
	var results []struct {
		ID    string `json:"id"`
		Value string `json:"value"`
	}
	json.Unmarshal(body, &results)

	nodes = make(map[string]string)
	for _, result := range results {
		nodes[result.Value] = result.ID
	}

	return
}

func doRequest(method, url string, data []byte) (id string, body []byte, err error) {
	client := &http.Client{}
	req, err := http.NewRequest(method, url, bytes.NewBuffer(data))
	req.Header.Add("Content-Type", "application/json")
	req.Header.Add("Authorization", "Token "+Token)
	req.Header.Add("X-JMS-ORG", Org)
	resp, err := client.Do(req)
	if err != nil {
		log.Fatal(err)
		return
	}
	defer resp.Body.Close()
	body, err = ioutil.ReadAll(resp.Body)
	if err != nil {
		log.Fatal(err)
		return
	}
	var response struct {
		ID    string   `json:"id"`
		Value []string `json:"value"`
	}
	json.Unmarshal(body, &response)
	id = response.ID
	if id == "" {
		fmt.Println(string(body))
	}

	return
}

func doDelete(typ, nodeId string) (body []byte, err error) {
	client := &http.Client{}
	url := fmt.Sprintf("%s/api/v1/assets/%s/%s/", JMS, typ, nodeId)
	req, err := http.NewRequest("DELETE", url, nil)
	req.Header.Add("Content-Type", "application/json")
	req.Header.Add("Authorization", "Token "+Token)
	req.Header.Add("X-JMS-ORG", Org)
	resp, err := client.Do(req)
	if err != nil {
		log.Fatal(err)
	}
	defer resp.Body.Close()
	body, err = ioutil.ReadAll(resp.Body)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(string(body))

	return
}
