package instance

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"Micro/plugin/errno"
	"Micro/plugin/logger"
	"Micro/util/url"
	"Micro/v"
	"cmdb/api/resource/instance/checker"
	modelApi "cmdb/api/resource/model"
	"cmdb/model"
	"cmdb/model/resource"
	"cmdb/orm"

	"github.com/gin-gonic/gin"
)

func CreateInstance(c *gin.Context) {
	var m resource.Instance
	if err := c.Bind(&m.Meta); err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	var data map[string]interface{}
	if err := json.Unmarshal(m.Meta, &data); err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	// 获取资源模型ID
	value, ok := data["model_id"]
	if !ok {
		errno.Abort(v.ErrValidation, errors.New("资源模型ID(model_id)不存在"), c)
		return
	}
	if value == nil {
		errno.Abort(v.ErrValidation, errors.New("资源模型ID(model_id)不能为空"), c)
		return
	}
	m.ModelId = int(value.(float64))
	if err := m.Validate(); err != nil {
		errno.Abort(v.ErrValidation, err, c)
		return
	}

	// IP地址校验
	var ipInvalids []string
	var inCidr bool
	var ips []string
	// 1.获取模型信息（处理IP时需要使用）
	var rm resource.Model
	if err := orm.DB.Where(&resource.Model{ID: m.ModelId}).First(&rm).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}
	// 2.获取模型中IP地址对应的key
	ipKeys, err := getIPKeys(rm)
	if err != nil {
		errno.Abort(v.ErrDatabase, errors.New("获取模型中IP地址对应的key出错："+err.Error()), c)
		return
	}
	if len(ipKeys) > 0 {
		// 3.IP地址格式化
		ips = formatIpValue(data, ipKeys)
		m.Meta, _ = json.Marshal(data)
		// 4.IP地址校验
		var errIPs []string
		inCidr, errIPs, err = judgeModelInCidr(m.ModelId, ips)
		if err != nil {
			ipInvalids = append(ipInvalids, "IP地址校验失败："+err.Error())
		}
		if inCidr {
			if len(errIPs) > 0 {
				ipInvalids = append(ipInvalids, fmt.Sprintf("IP地址(%v)不在分配的网段内", strings.Join(errIPs, ",")))
			}
			// 5.IP地址状态
			usedIPs, err := getUsedIps(ips)
			if err != nil {
				ipInvalids = append(ipInvalids, "获取IP地址使用状态失败："+err.Error())
			}
			if len(usedIPs) > 0 {
				logger.Error(fmt.Sprintf("IP地址(%v)已被使用", strings.Join(usedIPs, ",")))
				// ipInvalids = append(ipInvalids, fmt.Sprintf("IP地址(%v)已被使用", strings.Join(usedIPs, ",")))
			}
		}
	}

	// 数据校验
	ck := checker.Config{ModelId: m.ModelId}
	if err := ck.New(); err != nil {
		errno.Abort(v.ErrValidation, errors.New("数据校验初始化失败："+err.Error()), c)
		return
	}
	_, _, invalids, err := ck.Validate(data, false, false)
	if err != nil {
		errno.Abort(v.ErrValidation, errors.New("数据校验失败："+err.Error()), c)
		return
	}
	invalids = append(invalids, ipInvalids...)
	if len(invalids) > 0 {
		errno.Abort(v.ErrValidation, errors.New(strings.Join(invalids, "\n")), c)
		return
	}

	// 开启事务
	tx := orm.DB.Begin()

	// 创建实例
	m.BaseModel.Bind(c, "c")
	if err := tx.Create(&m).Error; err != nil {
		tx.Rollback()
		errno.Abort(v.ErrDatabase, errors.New("创建实例失败："+err.Error()), c)
		return
	}

	// 更新IP状态
	if inCidr {
		for _, ip := range ips {
			if err := tx.Model(&model.NetIp{}).Where(&model.NetIp{Address: ip}).
				Update(map[string]interface{}{"state": "used"}).Error; err != nil {
				tx.Rollback()
				errno.Abort(v.ErrDatabase, errors.New(fmt.Sprintf("更新IP(%s)状态为used失败：%s", ip, err.Error())), c)
				return
			}
		}
	}

	tx.Commit()

	var res = struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	}{
		Code:    20000,
		Message: "OK",
	}

	c.JSON(http.StatusOK, res)
}

func GetInstanceById(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}
	// 字段格式
	format := c.DefaultQuery("format", "key")

	var m resource.Instance
	if err := orm.DB.Where(&resource.Instance{ID: id}).First(&m).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	// 获取instance对应的model信息
	_, _, rm, err := GetModelInfoById(m.ModelId, "key")
	if err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}
	// 获取key、field与label对应关系
	modelKV := GetModelKV(rm, format)
	m.FormatMeta(orm.DB, format, rm)

	// 公共基础属性
	var ipKeys []string
	public := c.DefaultQuery("public", "")
	if public != "" {
		// 获取模型所有IP地址字段key列表
		ipKeys, err = modelApi.GetIpKeysByModelKey(rm.Key)
		if err != nil {
			logger.Error("获取模型IP地址字段key列表失败：" + err.Error())
		}
	}

	// 关联资源属性
	var modelKeys []string
	var modelFields map[string][]string
	var trace []int
	var relModelIds []int
	var relModelIdKey map[int]string
	var relModelAttr map[string]resource.Model
	fields := c.DefaultQuery("fields", "")
	if fields != "" {
		// 处理fields参数
		modelKeys, modelFields = HandleFields(rm.Key, fields)
		// 获取关联模型信息
		trace, relModelIds, relModelIdKey, relModelAttr, err = GetRelationInfo(rm.ID, modelKeys, modelKV)
		if err != nil {
			errno.Abort(v.ErrDatabase, err, c)
			return
		}
	}

	// 获取关联资源实例
	if fields != "" {
		m.Data, err = GetInstanceWithFields(m.Data, rm.Key, modelFields, trace, relModelIds, relModelIdKey, relModelAttr, format)
		if err != nil {
			errno.Abort(v.ErrDatabase, err, c)
			return
		}
	}
	// 获取公共基础属性
	if public != "" {
		if infos, err := GetIpPublicInfo(m.ID, m.Data, ipKeys); err != nil {
			logger.Error("获取公共属性失败：" + err.Error())
		} else {
			pfs := strings.Split(public, ";")
			for _, pf := range pfs {
				var values []string
				for _, info := range infos {
					if info[pf] != "" {
						values = append(values, info[pf].(string))
					}
				}
				m.Data[pf] = strings.Join(values, " | ")
			}
		}
	}

	var res = struct {
		Code    int         `json:"code"`
		Data    interface{} `json:"data"`
		Message string      `json:"message"`
	}{
		Code: 20000,
		Data: struct {
			Item  interface{} `json:"item"`
			KV    interface{} `json:"kv"`
			Model interface{} `json:"model"`
		}{
			Item:  m.Data,
			KV:    modelKV,
			Model: rm,
		},
		Message: "OK",
	}

	c.JSON(http.StatusOK, res)
}

func GetInstances(c *gin.Context) {
	mid, err := strconv.Atoi(c.DefaultQuery("model_id", "0"))
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}
	if mid == 0 {
		errno.Abort(v.ErrBind, errors.New("缺少请求参数model_id"), c)
		return
	}
	// 字段格式
	format := c.DefaultQuery("format", "key")

	// 获取指定实例ID(instance_id)和关联关系ID(relation_id)关联对应(model_id)资源实例列表
	if id, _ := strconv.Atoi(c.DefaultQuery("instance_id", "0")); id != 0 {
		rid, _ := strconv.Atoi(c.DefaultQuery("relation_id", "0"))
		getInstancesByRelationId(c, id, rid, mid)
		return
	}

	p, err := url.GetParams(c)
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	var cnt int
	if err := orm.DB.Model(&resource.Instance{}).Where(&resource.Instance{ModelId: mid}).
		Where(p.Where).Count(&cnt).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}
	var ml []*resource.Instance
	if err := orm.DB.Model(&resource.Instance{}).Where(&resource.Instance{ModelId: mid}).
		Where(p.Where).Order(p.Order).Limit(p.Limit).Offset(p.Offset).Find(&ml).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	// 获取instance对应的model信息
	_, _, rm, err := GetModelInfoById(mid, "key")
	if err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}
	// 获取key、field与label对应关系
	modelKV := GetModelKV(rm, format)

	// 公共基础属性
	var ipKeys []string
	public := c.DefaultQuery("public", "")
	if public != "" {
		// 获取模型所有IP地址字段key列表
		ipKeys, err = modelApi.GetIpKeysByModelKey(rm.Key)
		if err != nil {
			logger.Error("获取模型IP地址字段key列表失败：" + err.Error())
		}
	}

	// 关联资源属性
	var modelKeys []string
	var modelFields map[string][]string
	var trace []int
	var relModelIds []int
	var relModelIdKey map[int]string
	var relModelAttr map[string]resource.Model
	fields := c.DefaultQuery("fields", "")
	if fields != "" {
		// 处理fields参数
		modelKeys, modelFields = HandleFields(rm.Key, fields)
		// 获取关联模型信息
		trace, relModelIds, relModelIdKey, relModelAttr, err = GetRelationInfo(rm.ID, modelKeys, modelKV)
		if err != nil {
			errno.Abort(v.ErrDatabase, err, c)
			return
		}
	}

	items := make([]map[string]interface{}, 0)
	for _, m := range ml {
		m.FormatMeta(orm.DB, format, rm)
		// 获取关联资源实例
		if fields != "" {
			if len(relModelIds) > 0 {
				if m.Data, err = GetInstanceWithFields(m.Data, rm.Key, modelFields, trace, relModelIds,
					relModelIdKey, relModelAttr, format); err != nil {
					errno.Abort(v.ErrDatabase, err, c)
					return
				}
			}
		}
		// 获取公共基础属性
		if public != "" {
			if infos, err := GetIpPublicInfo(m.ID, m.Data, ipKeys); err != nil {
				logger.Error("获取公共属性失败：" + err.Error())
			} else {
				pfs := strings.Split(public, ";")
				for _, pf := range pfs {
					var values []string
					for _, info := range infos {
						if info[pf] != "" {
							values = append(values, info[pf].(string))
						}
					}
					m.Data[pf] = strings.Join(values, " | ")
				}
			}
		}

		items = append(items, m.Data)
	}

	var res = struct {
		Code    int         `json:"code"`
		Data    interface{} `json:"data"`
		Message string      `json:"message"`
	}{
		Code: 20000,
		Data: struct {
			Items interface{} `json:"items"`
			KV    interface{} `json:"kv"`
			Model interface{} `json:"model"`
			Total int         `json:"total"`
		}{
			Items: items,
			KV:    modelKV,
			Model: rm,
			Total: cnt,
		},
		Message: "OK",
	}

	c.JSON(http.StatusOK, res)
}

/*
	获取指定关联关系下的所有可供选择的资源列表（直接关联）
	GET /instances?instance_id=id&model_id=mid&relation_id=rid
*/
func getInstancesByRelationId(c *gin.Context, id, rid, mid int) {
	p, err := url.GetParams(c)
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	// 获取instance对应的model信息
	_, _, rm, err := GetModelInfoById(mid, "key")
	if err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	var mr resource.ModelRelation
	if err := orm.DB.Where(&resource.ModelRelation{ID: rid}).First(&mr).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	var whereList = []string{"model_id = ?"}
	var valueList = []interface{}{mid}
	var where string
	// 排除符合条件的已分配实例
	if mid == mr.Source {
		// 1:1（1）, N:1（1）
		if mr.Mapping == 1 || mr.Mapping == 3 {
			where = `(id NOT IN (select source from cmdb_instance_relations where relation = ?) OR 
				id IN (select source from cmdb_instance_relations where relation = ? and target = ?))`
			whereList = append(whereList, where)
			valueList = append(valueList, rid, rid, id)
		}
	} else {
		// 1:1（1）, N:1（1）
		if mr.Mapping == 1 || mr.Mapping == 2 {
			where = `(id NOT IN (select target from cmdb_instance_relations where relation = ?) OR 
				id IN (select target from cmdb_instance_relations where relation = ? and source = ?))`
			whereList = append(whereList, where)
			valueList = append(valueList, rid, rid, id)
		}
	}
	if p.Where != "" {
		whereList = append(whereList, p.Where)
	}

	var cnt int
	if err := orm.DB.Model(&resource.Instance{}).Where(strings.Join(whereList, " AND "), valueList...).
		Count(&cnt).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	var ml []resource.Instance
	if err := orm.DB.Where(strings.Join(whereList, " AND "), valueList...).Limit(p.Limit).
		Offset(p.Offset).Find(&ml).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	// 返回数据处理，返回id、meta信息
	var items = make([]interface{}, 0)
	format := c.DefaultQuery("format", "key")
	for _, m := range ml {
		m.FormatMeta(orm.DB, format, rm)
		items = append(items, m.Data)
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
			Model interface{} `json:"model"`
		}{
			Items: items,
			Total: cnt,
			Model: rm,
		},
		Message: "OK",
	}

	c.JSON(http.StatusOK, res)
}

// @Summary 删除实例
// @Tags OPENAPI
// @Description 通过实例ID删除实例
// @Produce json
// @Param id path int true "cmdb 实例ID" default(41384)
// @Success 20000 {object} interface{}
// @Router /v1/openapi/instances/{id} [delete]
func DeleteInstance(c *gin.Context) {
	//SQL_Inspect_Done
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	var m resource.Instance
	if err := orm.DB.Where(&resource.Instance{ID: id}).First(&m).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	// IP地址
	var ips []string
	// 1.获取模型信息（处理IP时需要使用）
	var rm resource.Model
	if err := orm.DB.Where(&resource.Model{ID: m.ModelId}).First(&rm).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}
	var rmc resource.ModelConfig
	if err := orm.DB.Where(&resource.ModelConfig{ModelId: rm.ID, Release: true}).First(&rmc).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}
	rm.Attribute = rmc.Attribute
	// 2.获取模型中IP地址对应的key
	ipKeys, err := getIPKeys(rm)
	if err != nil {
		errno.Abort(v.ErrDatabase, errors.New("获取模型中IP地址对应的key出错："+err.Error()), c)
		return
	}
	if len(ipKeys) > 0 {
		// 3.IP地址格式化
		var data map[string]interface{}
		json.Unmarshal(m.Meta, &data)
		ips = formatIpValue(data, ipKeys)
	}

	// 开启事务
	tx := orm.DB.Begin()

	// 1.删除关联关系
	var instanceRelation []resource.InstanceRelation
	if err := tx.Where("source = ? OR target = ?", m.ID, m.ID).Find(&instanceRelation).Error; err != nil {
		tx.Rollback()
		errno.Abort(v.ErrDatabase, err, c)
		return
	}
	logger.Info(fmt.Sprintf("The deleted information is {ID:%d ModelId:%d Meta:%s BaseModel:%+v}",
		m.ID, m.ModelId, string(m.Meta), m.BaseModel))
	if len(instanceRelation) > 0 {
		for _, rel := range instanceRelation {
			rel.BaseModel.Bind(c, "d", rel.ID, orm.DB.NewScope(rel).TableName())
			if err := tx.Delete(&rel).Error; err != nil {
				tx.Rollback()
				errno.Abort(v.ErrDatabase, err, c)
				return
			}
			logger.Info(fmt.Sprintf("The deleted information is %+v", rel))
		}
	}

	// 2.删除资源记录
	m.BaseModel.Bind(c, "d", m.ID, orm.DB.NewScope(m).TableName())
	if err := tx.Delete(&m).Error; err != nil {
		tx.Rollback()
		errno.Abort(v.ErrDatabase, err, c)
		return
	}
	logger.Info(fmt.Sprintf("The deleted information is %+v", instanceRelation))

	// 3.更新IP状态
	if len(ips) > 0 {
		for _, ip := range ips {
			if err := tx.Model(&model.NetIp{}).Where("address = ?", ip).
				Update(map[string]interface{}{"state": "unused"}).Error; err != nil {
				errno.Abort(v.ErrDatabase, errors.New(fmt.Sprintf("更新IP(%s)状态为unused失败：%s", ip, err.Error())), c)
				return
			}
		}
	}

	tx.Commit()

	var res = struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	}{
		Code:    20000,
		Message: "OK",
	}

	c.JSON(http.StatusOK, res)
}

func UpdateInstance(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	var m resource.Instance
	if err := orm.DB.Where(&resource.Instance{ID: id}).First(&m).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	// IP地址校验
	var ipInvalids []string
	var inCidr bool
	var oldIPs []string
	var newIPs []string
	// 1.获取模型信息（处理IP时需要使用）
	var rm resource.Model
	if err := orm.DB.Where(&resource.Model{ID: m.ModelId}).First(&rm).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}
	var rmc resource.ModelConfig
	if err := orm.DB.Where(&resource.ModelConfig{ModelId: rm.ID, Release: true}).First(&rmc).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}
	rm.Attribute = rmc.Attribute
	rm.Label = rmc.Label
	rm.Sources = rmc.Sources
	rm.Collectors = rmc.Collectors
	// 2.获取模型中IP地址对应的key
	ipKeys, err := getIPKeys(rm)
	if err != nil {
		errno.Abort(v.ErrDatabase, errors.New("获取模型中IP地址对应的key出错："+err.Error()), c)
		return
	}
	if len(ipKeys) > 0 {
		// 3.1.IP地址格式化
		var oldData map[string]interface{}
		json.Unmarshal(m.Meta, &oldData)
		oldIPs = formatIpValue(oldData, ipKeys)
	}

	c.ShouldBind(&m)

	var newData map[string]interface{}
	json.Unmarshal(m.Meta, &newData)

	if len(ipKeys) > 0 {
		// 3.2.IP地址格式化
		newIPs = formatIpValue(newData, ipKeys)
		// 4.IP地址校验
		var errIPs []string
		inCidr, errIPs, err = judgeModelInCidr(m.ModelId, newIPs)
		if err != nil {
			ipInvalids = append(ipInvalids, "IP地址校验失败："+err.Error())
		}
		if inCidr {
			if len(errIPs) > 0 {
				ipInvalids = append(ipInvalids, fmt.Sprintf("IP地址(%v)不在分配的网段内", strings.Join(errIPs, ",")))
			}
			// 5.IP地址状态
			var ips []string // 新出现的IP列表
			for _, ip := range newIPs {
				if indexOf(oldIPs, ip) == -1 {
					ips = append(ips, ip)
				}
			}
			if len(ips) > 0 {
				usedIPs, err := getUsedIps(ips)
				if err != nil {
					ipInvalids = append(ipInvalids, "获取IP地址使用状态失败："+err.Error())
				}
				if len(usedIPs) > 0 {
					logger.Error(fmt.Sprintf("IP地址(%v)已被使用", strings.Join(usedIPs, ",")))
					// ipInvalids = append(ipInvalids, fmt.Sprintf("IP地址(%v)已被使用", strings.Join(usedIPs, ",")))
				}
			}
		}
	}

	// 数据校验
	ck := checker.Config{ModelId: m.ModelId, InstanceId: m.ID}
	if err := ck.New(); err != nil {
		errno.Abort(v.ErrValidation, errors.New("数据校验初始化失败："+err.Error()), c)
		return
	}
	_, _, invalids, err := ck.Validate(newData, false, false)
	if err != nil {
		errno.Abort(v.ErrValidation, errors.New("数据校验失败："+err.Error()), c)
		return
	}
	invalids = append(invalids, ipInvalids...)
	if len(invalids) > 0 {
		errno.Abort(v.ErrValidation, errors.New(strings.Join(invalids, "\n")), c)
		return
	}

	// 开启事务
	tx := orm.DB.Begin()

	operator := fmt.Sprintf("%s(%s)", c.GetString("nickname"), c.GetString("nickname"))
	var sql = fmt.Sprintf("update cmdb_instances set meta = meta || '%s'::jsonb, updated_by = '%s' where id = %d",
		m.Meta, operator, id)
	if err := tx.Exec(sql).Error; err != nil {
		tx.Rollback()
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	// 更新IP状态
	if inCidr {
		for _, ip := range oldIPs {
			if err := tx.Model(&model.NetIp{}).Where("address = ?", ip).
				Update(map[string]interface{}{"state": "unused"}).Error; err != nil {
				tx.Rollback()
				errno.Abort(v.ErrDatabase, errors.New(fmt.Sprintf("更新IP(%s)状态为unused失败：%s", ip, err.Error())), c)
				return
			}
		}
		for _, ip := range newIPs {
			if err := tx.Model(&model.NetIp{}).Where("address = ?", ip).
				Update(map[string]interface{}{"state": "used"}).Error; err != nil {
				tx.Rollback()
				errno.Abort(v.ErrDatabase, errors.New(fmt.Sprintf("更新IP(%s)状态为used失败：%s", ip, err.Error())), c)
				return
			}
		}
	}

	tx.Commit()

	var res = struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	}{
		Code:    20000,
		Message: "OK",
	}

	c.JSON(http.StatusOK, res)
}

// 批量操作
/*
API定义：
POST /v1/instances/batch
    Body: {
		method: 'create',
		model_id: 1,
		data: [{ name: 'New post!', body: 'Some stuff..' }, { name: 'Another...', body: 'This is nifty!'}]
	}
POST /v1/instances/batch
	Body: {
		method: 'delete',
		data: [1, 2, 3, 4, 5, 10, 42, 68, 99]
	}
POST /v1/instances/batch
    Body: {
		method: 'update',
		data: [{ id: 1, title: 'My new title!' }, { id: 2, author: 'Walter White' }]
	}
*/
type Body struct {
	ModelId    int             `json:"model_id"`
	ModelKey   string          `json:"model_key"`
	Method     string          `json:"method" binding:"required"`
	UniqueKeys []string        `json:"unique_keys"`
	Data       json.RawMessage `json:"data" binding:"required"`
	Channel    string          `json:"channel"`
}

func BatchInstances(c *gin.Context) {
	var b Body
	if err := c.Bind(&b); err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}
	switch strings.ToLower(b.Method) {
	case "create":
		if b.ModelId < 1 {
			errno.Abort(v.ErrBind, errors.New("model_id参数值不正确"), c)
			return
		}
		var rm resource.Model
		if err := orm.DB.Where(&resource.Model{ID: b.ModelId}).First(&rm).Error; err != nil {
			errno.Abort(v.ErrDatabase, err, c)
			return
		}
		var rmc resource.ModelConfig
		if err := orm.DB.Where(&resource.ModelConfig{ModelId: rm.ID, Release: true}).First(&rmc).Error; err != nil {
			errno.Abort(v.ErrDatabase, err, c)
			return
		}
		rm.Attribute = rmc.Attribute
		rm.Label = rmc.Label
		rm.Sources = rmc.Sources
		rm.Collectors = rmc.Collectors
		JudgeAndCreateInstances(b, rm, c)

	case "delete":
		var ids []int
		if err := json.Unmarshal([]byte(b.Data), &ids); err != nil {
			errno.Abort(v.ErrBind, err, c)
			return
		}

		type data struct {
			ID     int    `json:"id"`
			Result string `json:"result"`
		}

		var dl []data
		var succeeded int = 0
		var failed int = 0

		for _, id := range ids {
			var m resource.Instance
			if err := orm.DB.Where(&resource.Instance{ID: id}).First(&m).Error; err != nil {
				dl = append(dl, data{
					ID:     id,
					Result: "获取实例信息失败：" + err.Error(),
				})
				continue
			}

			// IP地址
			var ips []string
			// 1.获取模型信息（处理IP时需要使用）
			var rm resource.Model
			if err := orm.DB.Where(&resource.Model{ID: m.ModelId}).First(&rm).Error; err != nil {
				errno.Abort(v.ErrDatabase, err, c)
				continue
			}
			var rmc resource.ModelConfig
			if err := orm.DB.Where(&resource.ModelConfig{ModelId: rm.ID, Release: true}).First(&rmc).Error; err != nil {
				errno.Abort(v.ErrDatabase, err, c)
				return
			}
			rm.Attribute = rmc.Attribute
			rm.Label = rmc.Label
			rm.Sources = rmc.Sources
			rm.Collectors = rmc.Collectors
			// 2.获取模型中IP地址对应的key
			ipKeys, err := getIPKeys(rm)
			if err != nil {
				errno.Abort(v.ErrDatabase, errors.New("获取模型中IP地址对应的key出错："+err.Error()), c)
				continue
			}
			if len(ipKeys) > 0 {
				// 3.IP地址格式化
				var data map[string]interface{}
				json.Unmarshal(m.Meta, &data)
				ips = formatIpValue(data, ipKeys)
			}

			// 开启事务
			tx := orm.DB.Begin()

			// 1.删除关联关系
			var instanceRelation []resource.InstanceRelation
			if err := orm.DB.Where("source = ? OR target = ?", m.ID, m.ID).Find(&instanceRelation).Error; err != nil {
				tx.Rollback()
				dl = append(dl, data{
					ID:     id,
					Result: "删除关联关系失败：" + err.Error(),
				})
				continue
			}
			if len(instanceRelation) > 0 {
				var isFailed = false
				for _, rel := range instanceRelation {
					rel.BaseModel.Bind(c, "d", rel.ID, orm.DB.NewScope(rel).TableName())
					if err := tx.Delete(&rel).Error; err != nil {
						isFailed = true
						tx.Rollback()
						dl = append(dl, data{
							ID:     id,
							Result: "删除关联关系失败：" + err.Error(),
						})
						break
					}
				}
				if isFailed {
					continue
				}
			}

			// 2.删除实例
			m.BaseModel.Bind(c, "d", m.ID, orm.DB.NewScope(m).TableName())
			if err := tx.Delete(&m).Error; err != nil {
				tx.Rollback()
				dl = append(dl, data{
					ID:     id,
					Result: err.Error(),
				})
				failed += 1
			} else {
				dl = append(dl, data{
					ID:     id,
					Result: "success",
				})
				succeeded += 1
			}

			// 3.更新IP状态
			if len(ips) > 0 {
				for _, ip := range ips {
					if err := tx.Model(&model.NetIp{}).Where("address = ?", ip).
						Update(map[string]interface{}{"state": "unused"}).Error; err != nil {
						tx.Rollback()
						dl = append(dl, data{
							ID:     id,
							Result: "更新IP状态为unused失败：" + err.Error(),
						})
						failed += 1
						break
					}
				}
			}

			tx.Commit()
		}

		var res = struct {
			Code    int         `json:"code"`
			Data    interface{} `json:"data"`
			Message string      `json:"message"`
		}{
			Code: 20000,
			Data: map[string]interface{}{
				"items":     dl,
				"succeeded": succeeded,
				"failed":    failed,
			},
			Message: "OK",
		}

		c.JSON(http.StatusOK, res)

	case "update":
		var data struct {
			IDs     []int           `json:"ids"`
			Columns []string        `json:"columns"`
			Meta    json.RawMessage `json:"meta"`
		}
		if err := json.Unmarshal([]byte(b.Data), &data); err != nil {
			errno.Abort(v.ErrBind, err, c)
			return
		}

		// 开启事务
		tx := orm.DB.Begin()

		operator := fmt.Sprintf("%s(%s)", c.GetString("nickname"), c.GetString("nickname"))
		for _, id := range data.IDs {
			// TODO：数据校验
			var sql = fmt.Sprintf(`update cmdb_instances set meta = meta || '%s'::jsonb, updated_by = '%s' where id = %d`,
				data.Meta, operator, id)
			if err := tx.Exec(sql).Error; err != nil {
				tx.Rollback()
				errno.Abort(v.ErrDatabase, err, c)
				return
			}
		}

		tx.Commit()

		var res = struct {
			Code    int    `json:"code"`
			Message string `json:"message"`
		}{
			Code:    20000,
			Message: "OK",
		}

		c.JSON(http.StatusOK, res)

	default:
		errno.Abort(v.ErrBind, errors.New("method只能是create, delete或update"), c)
		return
	}
}

//批量创建公用部分
func JudgeAndCreateInstances(b Body, rm resource.Model, c *gin.Context) {
	var rows []json.RawMessage
	if err := json.Unmarshal([]byte(b.Data), &rows); err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	// 初始化校验
	ck := checker.Config{ModelId: rm.ID}
	if err := ck.New(); err != nil {
		errno.Abort(v.ErrValidation, errors.New("数据校验初始化失败："+err.Error()), c)
		return
	}

	// 获取模型中IP地址对应的key
	ipKeys, err := getIPKeys(rm)
	if err != nil {
		errno.Abort(v.ErrValidation, errors.New("获取模型中IP地址对应的key出错："+err.Error()), c)
		return
	}

	var items []map[string]interface{}
	var created int = 0
	var updated int = 0
	var failed int = 0
	var errs []string
	// for nsq
	var resultInstance []resource.Instance

	for _, row := range rows {
		var data map[string]interface{}
		if err := json.Unmarshal(row, &data); err != nil {
			failed += 1
			errStr := "数据Unmarshal失败：" + err.Error()
			data["result"] = errStr
			errs = append(errs, errStr)
			continue
		}

		// IP地址校验
		var ipInvalids []string
		var inCidr bool
		var ips []string

		if len(ipKeys) > 0 {
			// 3.IP地址格式化
			ips = formatIpValue(data, ipKeys)
			// 4.IP地址校验
			var errIPs []string
			inCidr, errIPs, err = judgeModelInCidr(rm.ID, ips)
			if err != nil {
				ipInvalids = append(ipInvalids, "IP地址校验失败："+err.Error())
			}
			if inCidr {
				if len(errIPs) > 0 {
					ipInvalids = append(ipInvalids, fmt.Sprintf("IP地址(%v)不在分配的网段内", strings.Join(errIPs, ",")))
				}
				// 5.IP地址状态
				usedIPs, err := getUsedIps(ips)
				if err != nil {
					ipInvalids = append(ipInvalids, "获取IP地址使用状态失败："+err.Error())
				}
				if len(usedIPs) > 0 {
					logger.Error(fmt.Sprintf("IP地址(%v)已被使用", strings.Join(usedIPs, ",")))
					// ipInvalids = append(ipInvalids, fmt.Sprintf("IP地址(%v)已被使用", strings.Join(usedIPs, ",")))
				}
			}
		}

		// 数据校验
		_, _, invalids, err := ck.Validate(data, false, false)
		if err != nil {
			failed += 1
			errStr := "数据校验失败：" + err.Error()
			data["result"] = errStr
			errs = append(errs, errStr)
			items = append(items, data)
			continue
		}
		invalids = append(invalids, ipInvalids...)
		if len(invalids) > 0 {
			failed += 1
			errStr := strings.Join(invalids, "</b>")
			data["result"] = errStr
			errs = append(errs, errStr)
			items = append(items, data)
			continue
		}

		// 开启事务
		tx := orm.DB.Begin()

		var m resource.Instance
		m.ModelId = rm.ID
		m.Meta, _ = json.Marshal(data)
		if len(b.UniqueKeys) == 0 {
			// 新增实例
			m.BaseModel.Bind(c, "c")
			if err := tx.Create(&m).Error; err != nil {
				tx.Rollback()
				failed += 1
				errStr := "实例创建失败：" + err.Error()
				data["result"] = errStr
				errs = append(errs, errStr)
				items = append(items, data)
				continue
			}
			created += 1
			data["result"] = "新增成功"

		} else {
			// 指定唯一性Key列表后，需要判断是否是新增或修改
			var wheres []string
			wheres = append(wheres, fmt.Sprintf("model_id = %d", rm.ID))
			for _, key := range b.UniqueKeys {
				wheres = append(wheres, fmt.Sprintf("meta->>'%s' = '%v'", key, data[key]))
			}
			var ml []resource.Instance
			if err := orm.DB.Where(strings.Join(wheres, " AND ")).Find(&ml).Error; err != nil {
				tx.Rollback()
				failed += 1
				errStr := "获取实例信息失败：" + err.Error()
				data["result"] = errStr
				errs = append(errs, errStr)
				items = append(items, data)
				continue
			}

			cnt := len(ml)
			if cnt == 0 {
				// 新增
				m.BaseModel.Bind(c, "c")
				if err := tx.Create(&m).Error; err != nil {
					tx.Rollback()
					failed += 1
					errStr := "实例创建失败：" + err.Error()
					data["result"] = errStr
					errs = append(errs, errStr)
					items = append(items, data)
					continue
				}
				created += 1
				data["result"] = "新增成功"

			} else if cnt == 1 {
				// 修改
				m.ID = ml[0].ID
				m.BaseModel.Bind(c, "u")
				if err := tx.Save(&m).Error; err != nil {
					tx.Rollback()
					failed += 1
					errStr := "实例创建失败：" + err.Error()
					data["result"] = errStr
					errs = append(errs, errStr)
					items = append(items, data)
					continue
				}
				updated += 1
				data["result"] = "修改成功"

			} else {
				tx.Rollback()
				failed += 1
				errStr := fmt.Sprintf("异常：匹配到%d个实例", len(ml))
				data["result"] = errStr
				errs = append(errs, errStr)
				items = append(items, data)
				continue
			}
		}

		// 更新IP状态
		if inCidr {
			for _, ip := range ips {
				if err := tx.Model(&model.NetIp{}).Where("address = ?", ip).
					Update(map[string]interface{}{"state": "used"}).Error; err != nil {
					tx.Rollback()
					errno.Abort(v.ErrDatabase, errors.New(fmt.Sprintf("更新IP(%s)状态为used失败：%s", ip, err.Error())), c)
					return
				}
			}
		}

		tx.Commit()

		data["id"] = m.ID
		items = append(items, data)

		resultInstance = append(resultInstance, m)
	}

	var res = struct {
		Code    int         `json:"code"`
		Data    interface{} `json:"data"`
		Message string      `json:"message"`
	}{
		Code: 20000,
		Data: struct {
			Items   interface{} `json:"items"`
			Created int         `json:"created"`
			Updated int         `json:"updated"`
			Failed  int         `json:"failed"`
			Errors  interface{} `json:"errors"`
		}{
			Items:   items,
			Created: created,
			Updated: updated,
			Failed:  failed,
			Errors:  errs,
		},
		Message: "OK",
	}

	c.JSON(http.StatusOK, res)

	/* go func() {
		var dataMap = map[string][]byte{}
		for _, i := range resultInstance {
			GetProduceData(dataMap, i, "create")
		}
		Publish(c.GetString("nsq-url"), nil, dataMap, "create")
	}() */
}
