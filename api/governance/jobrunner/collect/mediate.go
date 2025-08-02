package collect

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
	"cmdb/api/governance/jobrunner/collect/compare"
	"cmdb/api/governance/jobrunner/collect/config"
	"cmdb/api/resource/instance/checker"
	"cmdb/model/governance"
	"cmdb/model/resource"
	"cmdb/orm"

	"github.com/gin-gonic/gin"
)

// 获取待调和数据列表
func GetResults(c *gin.Context) {
	p, err := url.GetParams(c)
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	// 基于IP查询
	var ids []string
	ip := c.DefaultQuery("ip", "")
	if ip != "" {
		modelId := c.DefaultQuery("modelId", "")
		if modelId == "" {
			errno.Abort(v.ErrBind, errors.New("modelId参数不能为空"), c)
			return
		}
		var m resource.Model
		if err := orm.DB.Where("id = ?", modelId).First(&m).Error; err != nil {
			errno.Abort(v.ErrDatabase, err, c)
			return
		}
		var attr struct {
			FormDesc map[string]struct {
				Name string `json:"name"`
			} `json:"formDesc"`
		}
		if err = json.Unmarshal(m.Attribute, &attr); err != nil {
			return
		}

		var wheres = []string{"model_id = ?"}
		for k, v := range attr.FormDesc {
			if v.Name == "IP地址" || v.Name == "虚拟VIP" {
				wheres = append(wheres, fmt.Sprintf(`(meta->>'%s')::jsonb @> '["%s"]'::jsonb`, k, ip))
			}
		}

		var il []resource.Instance
		if err := orm.DB.Select("id").Where(strings.Join(wheres, " AND "), modelId).Find(&il).Error; err != nil {
			errno.Abort(v.ErrDatabase, err, c)
			return
		}
		for _, ins := range il {
			ids = append(ids, strconv.Itoa(ins.ID))
		}
	}

	if ip != "" && len(ids) == 0 {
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
				Items: []interface{}{},
				Total: 0,
			},
			Message: "OK",
		}

		c.JSON(http.StatusOK, res)
		return
	}

	if len(ids) > 0 {
		where := fmt.Sprintf("instance_id in (%s)", strings.Join(ids, ","))
		if p.Where == "" {
			p.Where = where
		} else {
			p.Where += " AND " + where
		}
	}

	var cnt int
	if err := orm.DB.Model(&governance.CompareInstanceResult{}).Where(p.Where).Count(&cnt).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}
	var rows []*governance.CompareInstanceResult
	if err := orm.DB.Where(p.Where).Order(p.Order).Limit(p.Limit).Offset(p.Offset).Find(&rows).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	// 模型key-label
	var kv = make(map[int]map[string]string)
	// 模型配置
	var km = make(map[int]resource.Model)
	for _, row := range rows {
		// 模型信息
		if _, ok := kv[row.ModelId]; !ok {
			var rm resource.Model
			if err := orm.DB.Where(&resource.Model{ID: row.ModelId}).First(&rm).Error; err != nil {
				errno.Abort(v.ErrDatabase, err, c)
				return
			}
			var rmc resource.ModelConfig
			if err = orm.DB.Where(&resource.ModelConfig{ModelId: rm.ID, Release: true}).First(&rmc).Error; err != nil {
				return
			}
			rm.Attribute = rmc.Attribute
			rm.Label = rmc.Label
			rm.Filters = rmc.Filters
			rm.Sources = rmc.Sources
			rm.Collectors = rmc.Collectors
			rm.SetMapping()
			kv[row.ModelId] = rm.Mapping["k2l"]
			km[row.ModelId] = rm
		}

		if row.RelationModelId > 0 {
			if _, ok := kv[row.RelationModelId]; !ok {
				var rm resource.Model
				if err := orm.DB.Where(&resource.Model{ID: row.RelationModelId}).First(&rm).Error; err != nil {
					errno.Abort(v.ErrDatabase, err, c)
					return
				}
				rm.SetMapping()
				kv[row.RelationModelId] = rm.Mapping["k2l"]
				km[row.RelationModelId] = rm
			}
		}

		// 获取实例信息
		if row.InstanceId > 0 {
			var ri resource.Instance
			if err := orm.DB.Where(&resource.Instance{ID: row.InstanceId}).First(&ri).Error; err != nil {
				logger.Error(fmt.Sprintf("获取实例信息（InstanceId: %d）失败：%s", row.InstanceId, err.Error()))
				continue
			}
			ri.FormatMeta(orm.DB, "key", km[row.ModelId])
			row.InstanceName = ri.Data["__label__"]
		}

		// 获取关联资源实例信息
		if row.RelationInstanceId > 0 {
			var ri resource.Instance
			if err := orm.DB.Where(&resource.Instance{ID: row.RelationInstanceId}).First(&ri).Error; err != nil {
				logger.Error(fmt.Sprintf("获取实例信息（RelationInstanceId: %d）失败：%s", row.RelationInstanceId, err.Error()))
				continue
			}
			ri.FormatMeta(orm.DB, "key", km[row.RelationModelId])
			row.RelationModelName = km[row.RelationModelId].Name
			row.RelationInstanceName = ri.Data["__label__"]
		}

		var data map[string]interface{}
		json.Unmarshal(row.Data, &data)
		meta := make(map[string]interface{})
		for k, v := range data {
			if key, ok := kv[row.ModelId][k]; ok {
				meta[key] = v
			}
		}
		row.Data, _ = json.Marshal(meta)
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
			Items: rows,
			Total: cnt,
		},
		Message: "OK",
	}

	c.JSON(http.StatusOK, res)
}

// 获取实例关联关系待调和数据列表
func GetRelationResults(c *gin.Context) {
	relationId, err := strconv.Atoi(c.DefaultQuery("relation_id", "0"))
	if err != nil || relationId == 0 {
		errno.Abort(v.ErrBind, errors.New("relation_id参数不能为空"), c)
		return
	}
	p, err := url.GetParams(c)
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	var where string
	existed := c.DefaultQuery("existed", "")
	if existed != "" {
		if existed == "true" {
			where = "existed_id > 0"
		} else {
			where = "existed_id = 0"
		}
	}

	var cnt int
	if err := orm.DB.Model(&governance.CompareRelationResult{}).
		Where(&governance.CompareRelationResult{RelationId: relationId}).Where(where).Count(&cnt).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}
	var rows []*governance.CompareRelationResult
	if err := orm.DB.Where(&governance.CompareRelationResult{RelationId: relationId}).Where(where).
		Order(p.Order).Limit(p.Limit).Offset(p.Offset).Find(&rows).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	// 模型key-label
	var kv = make(map[int]map[string]string)
	// 模型配置
	var km = make(map[int]resource.Model)
	for _, row := range rows {
		// 模型信息
		if _, ok := kv[row.SourceModelId]; !ok {
			var srm resource.Model
			if err := orm.DB.Where(&resource.Model{ID: row.SourceModelId}).First(&srm).Error; err != nil {
				errno.Abort(v.ErrDatabase, err, c)
				return
			}
			srm.SetMapping()
			kv[row.SourceModelId] = srm.Mapping["k2l"]
			km[row.SourceModelId] = srm
		}
		if _, ok := kv[row.TargetModelId]; !ok {
			var trm resource.Model
			if err := orm.DB.Where(&resource.Model{ID: row.TargetModelId}).First(&trm).Error; err != nil {
				errno.Abort(v.ErrDatabase, err, c)
				return
			}
			trm.SetMapping()
			kv[row.TargetModelId] = trm.Mapping["k2l"]
			km[row.TargetModelId] = trm
		}

		// 获取实例信息
		var sri resource.Instance
		var tri resource.Instance
		if err := orm.DB.Where(&resource.Instance{ID: row.SourceInstanceId}).First(&sri).Error; err != nil {
			logger.Error(fmt.Sprintf("获取源实例信息（InstanceId: %d）失败：%s", row.SourceInstanceId, err.Error()))
			continue
		}
		if err := orm.DB.Where(&resource.Instance{ID: row.TargetInstanceId}).First(&tri).Error; err != nil {
			logger.Error(fmt.Sprintf("获取源实例信息（InstanceId: %d）失败：%s", row.TargetInstanceId, err.Error()))
			continue
		}
		sri.FormatMeta(orm.DB, "key", km[row.SourceModelId])
		tri.FormatMeta(orm.DB, "key", km[row.TargetModelId])
		row.SourceInstanceName = sri.Data["__label__"]
		row.TargetInstanceName = tri.Data["__label__"]

		var smeta map[string]interface{}
		json.Unmarshal(sri.Meta, &smeta)
		sdata := make(map[string]interface{})
		for k, v := range smeta {
			if label, ok := kv[row.SourceModelId][k]; ok {
				sdata[label] = v
			}
		}
		row.SourceInstanceData = sdata
		var tmeta map[string]interface{}
		json.Unmarshal(tri.Meta, &tmeta)
		tdata := make(map[string]interface{})
		for k, v := range tmeta {
			if label, ok := kv[row.TargetModelId][k]; ok {
				tdata[label] = v
			}
		}
		row.TargetInstanceData = tdata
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
			Items: rows,
			Total: cnt,
		},
		Message: "OK",
	}

	c.JSON(http.StatusOK, res)
}

// 待调和数据统计
func StatResultsByType(c *gin.Context) {
	p, err := url.GetParams(c)
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	var rows []struct {
		ModelId int    `json:"model_id"`
		Type    string `json:"type"`
		Count   int    `json:"count"`
	}
	if err := orm.DB.Table("cmdb_compare_instance_results").Select("model_id,type,count(*)").
		Where(p.Where).Group("model_id,type").Find(&rows).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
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
			Items: rows,
			Total: len(rows),
		},
		Message: "OK",
	}

	c.JSON(http.StatusOK, res)
}

// 实例数据调和
func MediateInstances(c *gin.Context) {
	var ml []governance.CompareInstanceResult
	if err := c.Bind(&ml); err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	operate := c.DefaultQuery("operate", "mediate")
	switch operate {
	case "mediate":
		for _, m := range ml {
			var data map[string]compare.ComparedData
			json.Unmarshal(m.Data, &data)

			// 开启事务
			tx := orm.DB.Begin()

			switch m.Type {
			case "create":
				meta := make(map[string]interface{})
				// 记录采集器ID，用于区分采集对象
				meta["collector_id"] = m.CollectorId
				for _, v := range data {
					if v.AutoMediate { // 自动调和
						if v.Mode == "old" {
							meta[v.Key] = v.Old
						}
					} else {
						if v.Mode == "new" {
							meta[v.Key] = v.New
						} else if v.Mode == "old" {
							meta[v.Key] = v.Old
						}
					}
				}

				// 数据校验
				/* ck := checker.Config{
					ModelId:            m.ModelId,
					InstanceId:         m.InstanceId,
					RelationModelId:    m.RelationModelId,
					RelationInstanceId: m.RelationInstanceId,
				}
				if err := ck.New(); err != nil {
					tx.Rollback()
					logger.Error("数据校验初始化失败：" + err.Error())
					continue
				}
				_, _, invalids, err := ck.Validate(meta, false, true)
				if err != nil {
					tx.Rollback()
					logger.Error("数据校验失败：" + err.Error())
					continue
				}
				if len(invalids) > 0 {
					tx.Rollback()
					logger.Error(fmt.Sprintf("数据校验未通过。数据：%v; 错误信息：%s", meta, strings.Join(invalids, "\n")))
					continue
				} */

				// 创建实例
				mb, _ := json.Marshal(meta)
				var ri = resource.Instance{
					ModelId: m.ModelId,
					Meta:    mb,
				}
				ri.BaseModel.Bind(c, "c")
				if err := tx.Create(&ri).Error; err != nil {
					tx.Rollback()
					logger.Error(fmt.Sprintf("创建实例失败。数据：%v；错误信息：%s", ri, err.Error()))
					continue
				}
				// 创建关联关系
				if m.RelationInstanceId > 0 {
					if isSource, relationId, err := config.GetRelation(m.ModelId, m.RelationModelId); err != nil {
						logger.Error(fmt.Sprintf("获取关联关系出错。数据：model_id:%d,relation_model_id:%d，错误信息：%s", m.ModelId, m.RelationModelId, err.Error()))
					} else {
						var r = resource.InstanceRelation{
							Relation: relationId,
						}
						if isSource {
							r.Source = ri.ID
							r.Target = m.RelationInstanceId
						} else {
							r.Source = m.RelationInstanceId
							r.Target = ri.ID
						}
						r.BaseModel.Bind(c, "c")
						if err := tx.Create(&r).Error; err != nil {
							tx.Rollback()
							logger.Error(fmt.Sprintf("创建关联关系出错。数据：%v；错误信息：%s", r, err.Error()))
							continue
						}
					}
				}

			case "update":
				// 获取实例信息
				var ins resource.Instance
				if err := orm.DB.Where(&resource.Instance{ID: m.InstanceId}).First(&ins).Error; err != nil {
					tx.Rollback()
					continue
				}
				var meta map[string]interface{}
				json.Unmarshal(ins.Meta, &meta)

				for _, v := range data {
					if v.AutoMediate { // 自动调和
						if v.Mode == "old" {
							meta[v.Key] = v.Old
						}
					} else {
						if v.Mode == "new" {
							meta[v.Key] = v.New
						} else if v.Mode == "old" {
							meta[v.Key] = v.Old
						}
					}
				}

				// 数据校验
				ck := checker.Config{ModelId: m.ModelId, InstanceId: m.ID}
				if err := ck.New(); err != nil {
					errno.Abort(v.ErrValidation, errors.New("数据校验初始化失败："+err.Error()), c)
					return
				}
				_, _, invalids, err := ck.Validate(meta, true, true)
				if err != nil {
					errno.Abort(v.ErrValidation, errors.New("数据校验失败："+err.Error()), c)
					return
				}
				if len(invalids) > 0 {
					errno.Abort(v.ErrValidation, errors.New(strings.Join(invalids, "\n")), c)
					return
				}

				// 更新实例
				ins.Meta, _ = json.Marshal(meta)
				ins.BaseModel.Bind(c, "u")
				if err := tx.Save(&ins).Error; err != nil {
					tx.Rollback()
					logger.Error("更新实例失败：" + err.Error())
					continue
				}

			case "delete":
				// 获取实例信息
				var ins resource.Instance
				if err := orm.DB.Where(&resource.Instance{ID: m.InstanceId}).First(&ins).Error; err != nil {
					tx.Rollback()
					logger.Error(fmt.Sprintf("获取实例(id:%d)信息失败：%s", ins.ID, err.Error()))
					continue
				}
				if m.Mode == "delete" {
					// 删除实例
					ins.BaseModel.Bind(c, "d", ins.ID, orm.DB.NewScope(ins).TableName())
					if err := tx.Delete(&ins).Error; err != nil {
						tx.Rollback()
						logger.Error(fmt.Sprintf("删除实例(id:%d)失败：%s", ins.ID, err.Error()))
						continue
					}
					// 删除实例所有关联关系
					var rel []resource.InstanceRelation
					if err := orm.DB.Where(&resource.InstanceRelation{Source: ins.ID}).
						Or(&resource.InstanceRelation{Target: ins.ID}).Find(&rel).Error; err != nil {
						tx.Rollback()
						logger.Error(fmt.Sprintf("获取实例(id:%d)所有关联关系失败：%s", ins.ID, err.Error()))
						continue
					}
					for _, re := range rel {
						re.BaseModel.Bind(c, "d", re.ID, orm.DB.NewScope(re).TableName())
						if err := tx.Delete(&re).Error; err != nil {
							tx.Rollback()
							logger.Error(fmt.Sprintf("删除实例(id:%d)关联关系(id:%d)失败：%s", ins.ID, re.ID, err.Error()))
							continue
						}
					}
				}
			}

			// 删除当前这条待调和记录
			if err := tx.Delete(&governance.CompareInstanceResult{}, &governance.CompareInstanceResult{ID: m.ID}).Error; err != nil {
				tx.Rollback()
				logger.Error(fmt.Sprintf("删除待调和记录失败。数据：%v；错误信息：%s", m, err.Error()))
				continue
			}

			// 提交
			tx.Commit()
		}

	case "ignore":
		var ids []int
		for _, m := range ml {
			ids = append(ids, m.ID)
		}
		if err := orm.DB.Delete(&governance.CompareInstanceResult{}, "id in (?)", ids).Error; err != nil {
			errno.Abort(v.ErrDatabase, err, c)
			return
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

// 实例关联关系调和
func MediateRelations(c *gin.Context) {
	var ml []governance.CompareRelationResult
	if err := c.Bind(&ml); err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	operate := c.DefaultQuery("operate", "mediate")
	switch operate {
	case "mediate":
		for _, m := range ml {
			// 开启事务
			tx := orm.DB.Begin()

			if m.Mode {
				if m.ExistedId > 0 {
					// 解除关联
					if err := tx.Delete(&resource.InstanceRelation{}, &resource.InstanceRelation{ID: m.ExistedId}).Error; err != nil {
						tx.Rollback()
						continue
					}
				} else {
					// 建立关联
					var ir = resource.InstanceRelation{
						Relation: m.RelationId,
						Source:   m.SourceInstanceId,
						Target:   m.TargetInstanceId,
						Origin:   3,
					}
					if err := tx.Create(&ir).Error; err != nil {
						tx.Rollback()
						continue
					}
				}
			}

			// 删除当前这条待调和记录
			if err := tx.Delete(&governance.CompareRelationResult{}, &governance.CompareRelationResult{ID: m.ID}).Error; err != nil {
				tx.Rollback()
				continue
			}

			// 提交
			tx.Commit()
		}

	case "ignore":
		var ids []int
		for _, m := range ml {
			ids = append(ids, m.ID)
		}
		if err := orm.DB.Delete(&governance.CompareRelationResult{}, "id in (?)", ids).Error; err != nil {
			errno.Abort(v.ErrDatabase, err, c)
			return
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
