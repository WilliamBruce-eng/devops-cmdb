package net

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"Micro/plugin/errno"
	"Micro/plugin/logger"
	"Micro/v"
	"cmdb/model"
	"cmdb/model/resource"
	"cmdb/orm"

	"github.com/gin-gonic/gin"
	"github.com/jinzhu/gorm"
)

// 处理IP使用情况（记录IP与资源的关联关系）
func HandleIpUsage(c *gin.Context) {
	// 1.获取包含IP地址属性的模型列表
	var rml []resource.Model
	if err := orm.DB.Find(&rml).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	var ids []int
	var keys = make(map[string]bool)
	for _, rm := range rml {
		var attr struct {
			FormDesc map[string]struct {
				Name string `json:"name"`
			} `json:"formDesc"`
		}
		if err := json.Unmarshal(rm.Attribute, &attr); err != nil {
			logger.Debug("资源模型attribute数据解析失败：" + err.Error())
			continue
		}
		for k, v := range attr.FormDesc {
			if v.Name == "IP地址" {
				ids = append(ids, rm.ID)
				key := fmt.Sprintf("%d:%s", rm.ID, k)
				keys[key] = true
			}
		}
	}

	// 2.获取包含IP地址属性的实例列表
	var ril []resource.Instance
	if err := orm.DB.Where("model_id in (?)", ids).Find(&ril).Error; err != nil {
		errno.Abort(v.ErrDatabase, errors.New("获取所有实例列表失败："+err.Error()), c)
		return
	}

	// 3.获取所有IP列表
	var ipl []model.NetIp
	if err := orm.DB.Find(&ipl).Error; err != nil {
		errno.Abort(v.ErrDatabase, errors.New("获取所有IP列表失败："+err.Error()), c)
		return
	}

	ips := make(map[string]int)
	for _, ip := range ipl {
		ips[ip.Address] = ip.ID
	}

	// 4.删除所有IP与实例关联关系
	if err := orm.DB.Delete(&model.NetIpUsage{}).Error; err != nil {
		errno.Abort(v.ErrDatabase, errors.New("删除所有IP与实例关联关系失败："+err.Error()), c)
		return
	}

	// 5.比对并入库
	for _, ri := range ril {
		var meta map[string]interface{}
		if err := json.Unmarshal(ri.Meta, &meta); err != nil {
			logger.Debug("实例meta数据解析失败：" + err.Error())
			continue
		}

		for k, v := range meta {
			key := fmt.Sprintf("%d:%s", ri.ModelId, k)
			if _, ok := keys[key]; ok {
				if !(v == nil || v == "") {
					switch vv := v.(type) {
					case []string:
						for _, ip := range vv {
							storeIpUsage(ri.ID, ips, ip)
						}
					case []interface{}:
						for _, ip := range vv {
							storeIpUsage(ri.ID, ips, ip.(string))
						}
					case string:
						storeIpUsage(ri.ID, ips, vv)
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

func storeIpUsage(instanceId int, ips map[string]int, address string) (err error) {
	if id, ok := ips[address]; ok {
		// 记录IP与实例关联关系
		var data = model.NetIpUsage{
			IpId:       id,
			InstanceId: instanceId,
		}
		if err = orm.DB.Create(&data).Error; err != nil {
			if err.Error() == `pq: duplicate key value violates unique constraint "uni_ip_usage"` {
				err = nil
			} else {
				logger.Debug(err.Error())
			}
		}
	}

	return
}

// 处理IP使用状态
// 说明：目前通过IP与实例关系得出，后续改为通过交换机获取
func HandleIpState(c *gin.Context) {
	// 1.获取适用资源模型列表
	var rml []resource.Model
	var sql = "select m.* from cmdb_models m, cmdb_net_cidrs nc where m.id = ANY(nc.model_ids)"
	if err := orm.DB.Raw(sql).Scan(&rml).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	var ids []int
	var keys = make(map[string]bool)
	for _, rm := range rml {
		var attr struct {
			FormDesc map[string]struct {
				Name string `json:"name"`
			} `json:"formDesc"`
		}
		if err := json.Unmarshal(rm.Attribute, &attr); err != nil {
			logger.Debug("资源模型attribute数据解析失败：" + err.Error())
			continue
		}
		for k, v := range attr.FormDesc {
			if v.Name == "IP地址" {
				ids = append(ids, rm.ID)
				key := fmt.Sprintf("%d:%s", rm.ID, k)
				keys[key] = true
			}
		}
	}

	// 2.获取包含IP地址属性的实例列表
	var ril []resource.Instance
	if err := orm.DB.Where("model_id in (?)", ids).Find(&ril).Error; err != nil {
		errno.Abort(v.ErrDatabase, errors.New("获取所有实例列表失败："+err.Error()), c)
		return
	}

	// 3.获取所有used状态IP列表
	var ipl []model.NetIp
	if err := orm.DB.Where(&model.NetIp{State: "used"}).Find(&ipl).Error; err != nil {
		errno.Abort(v.ErrDatabase, errors.New("获取所有状态为usedd的IP列表："+err.Error()), c)
		return
	}
	// 已使用IP列表，格式address:count
	// 通过count值判断IP实际是否使用
	usedIps := make(map[string]int)
	for _, ip := range ipl {
		usedIps[ip.Address] = 0
	}
	// 重复IP列表
	repeatIps := make([]string, 0)

	// 开启事务
	tx := orm.DB.Begin()

	// 4.获取实例IP并更新IP使用状态
	for _, ri := range ril {
		var meta map[string]interface{}
		if err := json.Unmarshal(ri.Meta, &meta); err != nil {
			logger.Debug("实例meta数据解析失败：" + err.Error())
			continue
		}

		for k, val := range meta {
			key := fmt.Sprintf("%d:%s", ri.ModelId, k)
			if _, ok := keys[key]; ok {
				if !(val == nil || val == "") {
					switch vv := val.(type) {
					case []string:
						for _, ip := range vv {
							if err := storeIpState(tx, ip, usedIps, repeatIps); err != nil {
								tx.Rollback()
								errno.Abort(v.ErrDatabase, err, c)
								return
							}
						}
					case []interface{}:
						for _, ip := range vv {
							if err := storeIpState(tx, ip.(string), usedIps, repeatIps); err != nil {
								tx.Rollback()
								errno.Abort(v.ErrDatabase, err, c)
								return
							}
						}
					case string:
						if err := storeIpState(tx, vv, usedIps, repeatIps); err != nil {
							tx.Rollback()
							errno.Abort(v.ErrDatabase, err, c)
							return
						}
					}
				}
			}
		}
	}

	// 当count==0说明IP未使用，更改状态
	for address, count := range usedIps {
		if count == 0 {
			// 更改IP状态为unused
			if err := tx.Model(&model.NetIp{}).Where("address = ?", address).Update(&model.NetIp{State: "unused"}).Error; err != nil {
				tx.Rollback()
				errno.Abort(v.ErrDatabase, errors.New(fmt.Sprintf("更改IP(%s)状态为未使用失败：%s", address, err.Error())), c)
				return
			}
		}
	}

	tx.Commit()

	var res = struct {
		Code    int         `json:"code"`
		Data    interface{} `json:"data"`
		Message string      `json:"message"`
	}{
		Code:    20000,
		Data:    repeatIps,
		Message: "OK",
	}

	c.JSON(http.StatusOK, res)
}

func storeIpState(tx *gorm.DB, address string, usedIps map[string]int, repeatIps []string) (err error) {
	if _, ok := usedIps[address]; ok {
		usedIps[address] += 1
		// 记录重复IP
		repeatIps = append(repeatIps, address)
	} else {
		// 更改IP使用状态
		if err = tx.Model(&model.NetIp{}).Where("address = ?", address).Update(&model.NetIp{State: "used"}).Error; err != nil {
			err = errors.New(fmt.Sprintf("更改IP(%s)状态为已使用失败：%s", address, err.Error()))
		}
		usedIps[address] = 1
	}

	return
}
