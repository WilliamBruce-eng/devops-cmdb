package chatops

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"Micro/plugin/errno"
	"Micro/v"
	"cmdb/api/resource/instance"
	"cmdb/model"
	"cmdb/model/resource"
	"cmdb/orm"

	"github.com/gin-gonic/gin"
)

type chatopsBody struct {
	Channel string      `json:"channel"`
	Value   interface{} `json:"value"`
	Output  []struct {
		Public bool   `json:"public"`
		Label  string `json:"label"`
		Value  string `json:"value"`
		Model  struct {
			Label string `json:"label"`
			Value string `json:"value"`
		} `json:"model"`
	} `json:"output"`
}

func Search(c *gin.Context) {
	var body chatopsBody
	if err := c.Bind(&body); err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	var err error
	var res = struct {
		Code    int         `json:"code"`
		Data    interface{} `json:"data"`
		Message string      `json:"message"`
	}{
		Code:    20000,
		Message: "OK",
	}

	switch strings.ToLower(body.Channel) {
	case "#ip":
		var ips []interface{}
		var publicKeys []string
		var modelKeys []string
		var modelFields = make(map[string][]string)

		switch vv := body.Value.(type) {
		case []interface{}:
			ips = vv
		case interface{}:
			ips = append(ips, vv)
		}

		for _, o := range body.Output {
			if o.Public {
				publicKeys = append(publicKeys, o.Value)
			} else {
				modelKey := o.Model.Value
				modelKeys = append(modelKeys, modelKey)
				if _, ok := modelFields[modelKey]; !ok {
					modelFields[modelKey] = []string{o.Value}
				} else {
					modelFields[modelKey] = append(modelFields[modelKey], o.Value)
				}
			}
		}

		res.Data, err = searchViaIP(ips, publicKeys, modelKeys, modelFields, body)
		if err != nil {
			errno.Abort(v.ErrDatabase, err, c)
			return
		}

	default:
		errno.Abort(v.ErrBind, errors.New("频道channel关键字错误"), c)
		return
	}

	c.JSON(http.StatusOK, res)
}

// 通过IP查询相关资源信息
func searchViaIP(ips []interface{}, publicKeys, modelKeys []string, modelFields map[string][]string, body chatopsBody) (rs interface{}, err error) {
	var rml []resource.Model
	if err = orm.DB.Not(&resource.Model{ParentId: -1}).Find(&rml).Error; err != nil {
		err = errors.New("获取资源模型列表失败：" + err.Error())
		return
	}

	var hasIpKey = false
	var modelIpKeys = make(map[int][]string)
	for _, rm := range rml {
		var attr struct {
			FormDesc map[string]struct {
				Name string `json:"name"`
			} `json:"formDesc"`
		}
		json.Unmarshal(rm.Attribute, &attr)
		for k, v := range attr.FormDesc {
			if v.Name == "IP地址" {
				hasIpKey = true
				if _, ok := modelIpKeys[rm.ID]; !ok {
					modelIpKeys[rm.ID] = []string{k}
				} else {
					modelIpKeys[rm.ID] = append(modelIpKeys[rm.ID], k)
				}
			}
		}
	}

	type result struct {
		IP   string      `json:"ip"`
		Data interface{} `json:"data"`
	}
	results := make([]result, 0)

	// 获取IP对应的实例列表
	if hasIpKey {
		var query []string
		for _, ip := range ips {
			for mid, keys := range modelIpKeys {
				var where []string
				for _, key := range keys {
					where = append(where, fmt.Sprintf(`(meta->>'%s')::jsonb @> '["%s"]'::jsonb`, key, ip))
				}
				query = append(query, fmt.Sprintf(`select model_id,id,'%s' as ip,meta from cmdb_instances where model_id = %d and %s`, ip, mid, strings.Join(where, " OR ")))
			}
		}
		var ril []resource.Instance
		var sql = fmt.Sprintf("select * from (%s) t order by t.model_id", strings.Join(query, " UNION ALL "))
		if err = orm.DB.Raw(sql).Scan(&ril).Error; err != nil {
			err = errors.New("获取IP对应的实例列表失败：" + err.Error())
			return
		}

		var trace []int
		var relModelIds []int
		var relModelIdKey map[int]string
		var relModelAttr map[string]resource.Model

		exists := make(map[int]bool)
		for _, ri := range ril {
			var rm resource.Model
			// 避免重复获取model信息
			if _, ok := exists[ri.ModelId]; !ok {
				// 获取instance对应的model信息
				if err = orm.DB.Where(&resource.Model{ID: ri.ModelId}).First(&rm).Error; err != nil {
					continue
				}
				// 获取key、field与label对应关系
				modelKV := instance.GetModelKV(rm, "key")
				// 获取关联模型信息
				trace, relModelIds, relModelIdKey, relModelAttr, err = instance.GetRelationInfo(rm.ID, modelKeys, modelKV)
				if err != nil {
					continue
				}
				exists[ri.ModelId] = true
			}

			// 获取返回值
			values, err := getOuputValues(ips, rm, ri, publicKeys, modelKeys, modelIpKeys[rm.ID], modelFields, trace, relModelIds, relModelIdKey, relModelAttr)
			if err != nil {
				results = append(results, result{
					IP:   ri.IP,
					Data: err.Error(),
				})
			} else {
				// 结果处理
				data := make([]map[string]interface{}, 0)
				for _, o := range body.Output {
					// 公共基础属性
					if o.Public {
						if v, ok := values[o.Value]; ok {
							data = append(data, map[string]interface{}{
								"label": o.Label,
								"value": v,
							})
						}
						continue
					}
					// 资源模型属性
					if v, ok := values[o.Value]; ok && o.Model.Value == rm.Key {
						data = append(data, map[string]interface{}{
							"label": "[" + rm.Name + "]" + o.Label,
							"value": v,
						})
					} else if vv, ok := values[o.Model.Value]; ok {
						vvl := vv.([]interface{})
						for _, vm := range vvl {
							data = append(data, map[string]interface{}{
								"label": "[" + o.Model.Label + "]" + o.Label,
								"value": vm.(map[string]interface{})[o.Value],
							})
						}
					}
				}

				results = append(results, result{
					IP:   ri.IP,
					Data: data,
				})
			}
		}
	}

	return results, nil
}

func getOuputValues(ips []interface{}, rm resource.Model, m resource.Instance, publicKeys, modelKeys, ipKeys []string, modelFields map[string][]string,
	trace, relModelIds []int, relModelIdKey map[int]string, relModelAttr map[string]resource.Model) (values map[string]interface{}, err error) {
	// 格式化数据
	m.FormatMeta(orm.DB, "key", rm)

	// 获取关联资源实例
	if len(relModelIds) > 0 {
		if m.Data, err = instance.GetInstanceWithFields(m.Data, rm.Key, modelFields, trace, relModelIds, relModelIdKey, relModelAttr, "key"); err != nil {
			return
		}
	}

	// 获取公共基础属性
	if len(publicKeys) > 0 && len(ipKeys) > 0 {
		var ncl []model.NetCidr
		var sql = `select distinct c.area, c.env from cmdb_net_cidrs c, cmdb_net_subnets s, 
		cmdb_net_ips i where c.id = s.cidr_id and s.id = i.subnet_id and i.address in (?)`
		if err = orm.DB.Raw(sql, ips).Find(&ncl).Error; err != nil {
			return
		}

		var publics []map[string]interface{}
		for _, nc := range ncl {
			publics = append(publics, map[string]interface{}{
				"area": nc.Area,
				"env":  nc.Env,
			})
		}

		for _, pk := range publicKeys {
			var values []string
			for _, data := range publics {
				if data[pk] != "" {
					values = append(values, data[pk].(string))
				}
			}
			m.Data[pk] = strings.Join(values, " | ")
		}
	}

	return m.Data, nil
}
