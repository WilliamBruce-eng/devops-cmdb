package model

import (
	"Micro/plugin/errno"
	"Micro/plugin/logger"
	"Micro/v"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"cmdb/model"
	"cmdb/model/resource"
	"cmdb/orm"

	"github.com/gin-gonic/gin"
)

// 获取有IP地址的模型列表
func GetModelsHasIp(c *gin.Context) {
	var ml []resource.Model
	if err := orm.DB.Find(&ml).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	type attribute struct {
		FormDesc map[string]struct {
			Name string `json:"name"`
		} `json:"formDesc"`
	}

	type result struct {
		ID   int      `json:"id"`
		Keys []string `json:"keys"`
	}

	var rl []result
	for _, m := range ml {
		var attr attribute
		json.Unmarshal(m.Attribute, &attr)
		var res = result{
			ID: m.ID,
		}
		for k, v := range attr.FormDesc {
			if v.Name == "IP地址" {
				res.Keys = append(res.Keys, k)
			}
		}
		if len(res.Keys) > 0 {
			rl = append(rl, res)
		}
	}

	// IP映射
	var ipIds = make(map[string]int)
	var ipl []model.NetIp
	if err := orm.DB.Select("id,address").Find(&ipl).Error; err != nil {
		logger.Error(err.Error())
		return
	}
	for _, ip := range ipl {
		ipIds[ip.Address] = ip.ID
	}

	type instance struct {
		ID  int             `json:"id"`
		Ips json.RawMessage `json:"ips"`
	}

	for _, res := range rl {
		if res.ID != 84 {
			continue
		}
		var fields []string
		for _, key := range res.Keys {
			fields = append(fields, fmt.Sprintf("(meta->>'%s')::jsonb", key))
		}
		field := "id," + strings.Join(fields, " || ") + " as ips"
		var ril []instance
		if err := orm.DB.Model(&resource.Instance{}).Select(field).Where(&resource.Instance{ModelId: res.ID}).Find(&ril).Error; err != nil {
			logger.Error("获取实例IP信息错误：" + err.Error())
			continue
		}

		for _, ri := range ril {
			var ips []string
			json.Unmarshal(ri.Ips, &ips)

			var values []string
			for _, ip := range ips {
				if id, ok := ipIds[ip]; ok {
					values = append(values, fmt.Sprintf("(%d,%d)", ri.ID, id))
				} else {
					logger.Error(fmt.Sprintf("ip（%s）不存在", ip))
				}
			}

			if len(values) > 0 {
				// 开启事务
				tx := orm.DB.Begin()

				if err := tx.Delete(&model.NetIpUsage{}, &model.NetIpUsage{InstanceId: ri.ID}).Error; err != nil {
					tx.Rollback()
					continue
				}

				var sql = "insert into cmdb_net_ip_usages(instance_id,ip_id) values" + strings.Join(values, ",")
				if err := tx.Exec(sql).Error; err != nil {
					tx.Rollback()
					continue
				}

				tx.Commit()
			}
		}
	}

	c.JSON(http.StatusOK, ipIds)
}

// 获取模型IP地址字段对应的key列表
func GetIpKeysByModelKey(key string) (keys []string, err error) {
	var m resource.Model
	if err = orm.DB.Where(&resource.Model{Key: key}).First(&m).Error; err != nil {
		return
	}

	var attr struct {
		FormDesc map[string]struct {
			Name string `json:"name"`
		} `json:"formDesc"`
	}
	json.Unmarshal(m.Attribute, &attr)
	for k, v := range attr.FormDesc {
		if v.Name == "IP地址" {
			keys = append(keys, k)
		}
	}

	return
}
