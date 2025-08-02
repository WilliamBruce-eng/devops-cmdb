package model

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"strconv"
	"strings"
	"time"

	"Micro/plugin/errno"
	"Micro/plugin/logger"
	"Micro/v"
	"cmdb/api/governance/jobrunner"
	"cmdb/model"
	"cmdb/model/governance"
	"cmdb/model/resource"
	"cmdb/orm"
	"cmdb/utils/secret"

	"github.com/gin-gonic/gin"
	"github.com/lib/pq"
)

func CreateModel(c *gin.Context) {
	var m resource.Model
	if err := c.Bind(&m); err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}
	if err := m.Validate(); err != nil {
		errno.Abort(v.ErrValidation, err, c)
		return
	}

	// 检查attribute key是否有重复
	if m.ParentId > 0 {
		if err := m.CheckKeys(orm.DB); err != nil {
			errno.Abort(v.ErrValidation, err, c)
			return
		}
	}

	// 开启事务
	tx := orm.DB.Begin()

	// 模型OWNER默认为创建者
	m.Owner = fmt.Sprintf("%s(%s)", c.GetString("username"), c.GetString("nickname"))
	m.BaseModel.Bind(c, "c")
	if err := tx.Create(&m).Error; err != nil {
		tx.Rollback()
		errno.Abort(v.ErrDatabase, err, c)
		return
	}
	// 创建模型配置
	var mc = resource.ModelConfig{
		ModelId:    m.ID,
		Attribute:  m.Attribute,
		Label:      m.Label,
		Filters:    m.Filters,
		Sources:    m.Sources,
		Collectors: m.Collectors,
		Release:    true,
	}
	mc.BaseModel.Bind(c, "c")
	if err := tx.Create(&mc).Error; err != nil {
		tx.Rollback()
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	// 判断是否有自动采集字段，若有则生成默认采集策略
	if hasCollector(m.Attribute) {
		var cs = governance.CollectStrategy{
			ModelId: m.ID,
			Cron:    genDefaultCron(),
		}

		cs.BaseModel.Bind(c, "c")
		if err := tx.Create(&cs).Error; err != nil {
			tx.Rollback()
			errno.Abort(v.ErrDatabase, err, c)
			return
		}

		// 添加cron定时任务
		entryId, err := jobrunner.AddCollectJob(cs.ID, cs.Cron)
		if err != nil {
			tx.Rollback()
			errno.Abort(v.ErrDatabase, err, c)
			return
		}
		// 记录策略对应的定时任务ID
		cs.EntryId = int(entryId)
		cs.BaseModel.Bind(c, "u")
		if err := tx.Save(&cs).Error; err != nil {
			tx.Rollback()
			errno.Abort(v.ErrDatabase, err, c)
			return
		}
	}

	tx.Commit()

	var res = struct {
		Code    int         `json:"code"`
		Data    interface{} `json:"data"`
		Message string      `json:"message"`
	}{
		Code:    20000,
		Data:    m,
		Message: "OK",
	}

	c.JSON(http.StatusOK, res)
}

func GetModelById(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}
	version := c.DefaultQuery("version", "")

	var m resource.Model
	if err := orm.DB.Where(&resource.Model{ID: id}).First(&m).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}
	var mc resource.ModelConfig
	if version == "" {
		// 未指定版本version时，默认返回已发布版本
		if err := orm.DB.Where(&resource.ModelConfig{ModelId: m.ID, Release: true}).First(&mc).Error; err != nil {
			errno.Abort(v.ErrDatabase, errors.New("当前模型没有发布版本"), c)
			return
		}
	} else {
		// 获取指定版本
		versionNum, _ := strconv.Atoi(version)
		if err := orm.DB.Where(&resource.ModelConfig{ModelId: m.ID, Version: versionNum}).First(&mc).Error; err != nil {
			errno.Abort(v.ErrDatabase, err, c)
			return
		}
	}

	m.Attribute = mc.Attribute
	m.Label = mc.Label
	m.Filters = mc.Filters
	m.Sources = mc.Sources
	m.Collectors = mc.Collectors
	m.SetMapping()

	// 获取所有版本列表、发布版本、最大版本
	var mcl []resource.ModelConfig
	if err := orm.DB.Select("version,release").Where(&resource.ModelConfig{ModelId: m.ID}).Order("version desc").Find(&mcl).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}
	for _, row := range mcl {
		m.Versions = append(m.Versions, row.Version)
		if row.Release {
			m.Release = row.Version
		}
		if m.Version == 0 {
			m.Version = row.Version
		}
	}

	if m.ParentId > 0 { // 资源模型
		// 关联资源（relationship）
		if len(m.Relationships) > 0 {
			var ml []resource.Model
			var ids []int64
			for _, mid := range m.Relationships {
				ids = append(ids, mid)
			}
			if err := orm.DB.Select("id,name,icon").Where("id in (?)", ids).Find(&ml).Error; err != nil {
				errno.Abort(v.ErrDatabase, err, c)
				return
			}
			for _, md := range ml {
				m.Relations = append(m.Relations, map[string]interface{}{
					"id":   md.ID,
					"name": md.Name,
					"icon": md.Icon,
				})
			}
		}

		// 校验规则
		var vl []model.Validator
		if err := orm.DB.Select("id,message,front").Find(&vl).Error; err != nil {
			errno.Abort(v.ErrDatabase, err, c)
			return
		}
		var vIndex = make(map[int]int)
		for index, row := range vl {
			vIndex[row.ID] = index
		}

		/* var attr struct {
			FormDesc map[string]struct {
				Required     bool                     `json:"required"`
				IsConstraint bool                     `json:"isConstraint"`
				Validators   []int                    `json:"validators"` // 与rules对应
				Rules        []map[string]interface{} `json:"rules"`
			} `json:"formDesc"`
			Constraint  []string `json:"constraint"`
			MultUniques []string `json:"multUniques"`
		}
		json.Unmarshal(m.Attribute, &attr)
		for _, desc := range attr.FormDesc {
			var rules = make([]map[string]interface{}, 0)
			if desc.Validators != nil {
				for _, id := range desc.Validators {
					var front map[string]string
					var rule = make(map[string]interface{})
					var index = vIndex[id]
					var validator = vl[index]
					json.Unmarshal(validator.Front, &front)
					rule["message"] = validator.Message
					rule["trigger"] = "blur"
					switch front["type"] {
					case "inbuilt":
						rule["type"] = front["rule"]
					case "regexp":
						rule["pattern"] = front["regexp"]
					case "validator":
						rule["validator"] = front["validator"]
					}

					rules = append(rules, rule)
				}
			}
			// 联合唯一
			if desc.IsConstraint == true {
				var rule = make(map[string]interface{})
				rule["validator"] = "uniqueFieldsValue"
				rule["constraint"] = attr.Constraint
				rule["message"] = "[联合唯一]当前值已存在"
				rule["trigger"] = "change"

				rules = append(rules, rule)
			}
			desc.Rules = rules
		}
		m.Attribute, _ = json.Marshal(attr) */
	}

	var res = struct {
		Code    int            `json:"code"`
		Data    resource.Model `json:"data"`
		Message string         `json:"message"`
	}{
		Code:    20000,
		Data:    m,
		Message: "OK",
	}

	c.JSON(http.StatusOK, res)
}

func GetModelConfigsById(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	var mcl []resource.ModelConfig
	if err := orm.DB.Where(&resource.ModelConfig{ModelId: id}).Find(&mcl).Error; err != nil {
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
			Items: mcl,
			Total: len(mcl),
		},
		Message: "OK",
	}

	c.JSON(http.StatusOK, res)
}

func GetModels(c *gin.Context) {
	var ml []*resource.Model
	var sql = `select distinct m.*,mc.attribute,mc.label,mc.filters,mc.sources,mc.collectors
		from cmdb_models m,cmdb_model_configs mc where m.id = mc.model_id and mc.release = true order by sort`
	if err := orm.DB.Raw(sql).Scan(&ml).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	// 数据集
	var items interface{}

	format := c.DefaultQuery("format", "tree")
	switch format {
	case "fieldlist":
		type node struct {
			ID        int    `json:"id"`
			ParentId  int    `json:"parent_id"`
			ParentKey string `json:"parent_key"`
			Key       string `json:"key"`
			Name      string `json:"name"`
			Field     string `json:"field"`
			Nocheck   bool   `json:"nocheck"`
		}
		var nodes []node
		for _, m := range ml {
			n := node{
				ID:       m.ID,
				ParentId: m.ParentId,
				Key:      m.Key,
				Name:     m.Name,
				Nocheck:  true,
			}
			if m.ParentId > 0 {
				n.Name = m.Name + " | " + m.Key
				n.Nocheck = false
				var attr struct {
					FormDesc map[string]struct {
						Field string `json:"field"`
						Label string `json:"label"`
					} `json:"formDesc"`
				}
				json.Unmarshal(m.Attribute, &attr)
				for k, v := range attr.FormDesc {
					nodes = append(nodes, node{
						ID:        -m.ID,
						ParentId:  m.ID,
						ParentKey: m.Key,
						Key:       k,
						Name:      v.Label + " | " + v.Field + " | " + k,
						Field:     v.Field,
					})
				}
			}
			nodes = append(nodes, n)
		}
		items = nodes

	default:
		// 获取模型对应的所有采集器
		fields := c.DefaultQuery("fields", "")
		if fields == "collectors" {
			for _, m := range ml {
				if err := m.GetCollectors(orm.DB); err != nil {
					logger.Error(err)
				}
			}
		}

		if format == "tree" {
			items = resource.GenerateModelTree(ml)
		} else {
			items = ml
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
		}{
			Items: items,
		},
		Message: "OK",
	}

	c.JSON(http.StatusOK, res)
}

func GetModelSearch(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	var m resource.Model
	if err := orm.DB.Where(&resource.Model{ID: id}).First(&m).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	var filters []string
	if err := json.Unmarshal(m.Filters, &filters); err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	type item struct {
		Key     string   `json:"key"`
		Checked []string `json:"checked"`
		Values  []string `json:"values"`
	}

	type row struct {
		Value string `json:"value"`
	}

	var items []item
	for _, field := range filters {
		var r row
		var sql = "select string_agg(distinct meta->>?, '^^^') as value from cmdb_instances where model_id = ?"
		if err := orm.DB.Raw(sql, field, id).Scan(&r).Error; err != nil {
			errno.Abort(v.ErrDatabase, err, c)
			return
		}
		r.Value = strings.Replace(r.Value, `[`, "", -1)
		r.Value = strings.Replace(r.Value, `]`, "", -1)
		r.Value = strings.Replace(r.Value, `"`, "", -1)
		r.Value = strings.Replace(r.Value, `, `, "^^^", -1)
		r.Value = strings.Replace(r.Value, `\`, "^^^", -1)
		items = append(items, item{
			Key:     field,
			Checked: []string{},
			Values:  strings.Split(r.Value, "^^^"),
		})
	}

	type attribute struct {
		Desc interface{} `json:"desc"`
	}
	var attr attribute
	_ = json.Unmarshal(m.Attribute, &attr)

	var res = struct {
		Code    int         `json:"code"`
		Data    interface{} `json:"data"`
		Message string      `json:"message"`
	}{
		Code: 20000,
		Data: struct {
			Items interface{} `json:"items"`
			Desc  interface{} `json:"desc"`
		}{
			Items: items,
			Desc:  attr.Desc,
		},
		Message: "OK",
	}

	c.JSON(http.StatusOK, res)
}

func DeleteModel(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	var m resource.Model
	if err := orm.DB.Where(&resource.Model{ID: id}).First(&m).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	// 开启事务
	tx := orm.DB.Begin()

	// 删除模型配置
	var mcl []resource.ModelConfig
	if err := tx.Where(&resource.ModelConfig{ModelId: m.ID}).Find(&mcl).Error; err != nil {
		tx.Rollback()
		errno.Abort(v.ErrDatabase, err, c)
		return
	}
	for _, mc := range mcl {
		mc.BaseModel.Bind(c, "d", mc.ID, orm.DB.NewScope(mc).TableName())
		if err := tx.Delete(&mc).Error; err != nil {
			tx.Rollback()
			errno.Abort(v.ErrDatabase, err, c)
			return
		}
	}

	// 删除模型关联管理
	var mrl []resource.ModelRelation
	if err := tx.Model(&resource.ModelRelation{}).Where("source = ?", m.ID).Or("target = ?", m.ID).Find(&mrl).Error; err != nil {
		tx.Rollback()
		errno.Abort(v.ErrDatabase, err, c)
		return
	}
	if len(mrl) > 0 {
		for _, mr := range mrl {
			mr.BaseModel.Bind(c, "d", mr.ID, orm.DB.NewScope(mr).TableName())
			if err := tx.Delete(&mr).Error; err != nil {
				tx.Rollback()
				errno.Abort(v.ErrDatabase, err, c)
				return
			}
		}
	}

	// 获取实例ID列表并删除实例
	var il []resource.Instance
	if err := tx.Select("id").Where(&resource.Instance{ModelId: m.ID}).Find(&il).Error; err != nil {
		tx.Rollback()
		errno.Abort(v.ErrDatabase, err, c)
		return
	}
	if len(il) > 0 {
		for _, i := range il {
			i.BaseModel.Bind(c, "d", i.ID, orm.DB.NewScope(i).TableName())
			if err := tx.Delete(&i).Error; err != nil {
				tx.Rollback()
				errno.Abort(v.ErrDatabase, err, c)
				return
			}
		}
	}

	// 删除实例关联关系
	var ids []int
	for _, i := range il {
		ids = append(ids, i.ID)
	}
	var irl []resource.InstanceRelation
	if err := tx.Model(&resource.InstanceRelation{}).Where("source in (?)", ids).Or("target in (?)", ids).Find(&irl).Error; err != nil {
		tx.Rollback()
		errno.Abort(v.ErrDatabase, err, c)
		return
	}
	if len(irl) > 0 {
		for _, ir := range irl {
			ir.BaseModel.Bind(c, "d", ir.ID, orm.DB.NewScope(ir).TableName())
			if err := tx.Delete(&ir).Error; err != nil {
				tx.Rollback()
				errno.Abort(v.ErrDatabase, err, c)
				return
			}
		}
	}

	// 删除采集策略
	var cs governance.CollectStrategy
	if err := tx.Where(&governance.CollectStrategy{ModelId: m.ID}).First(&cs).Error; err == nil {
		cs.BaseModel.Bind(c, "d", cs.ID, orm.DB.NewScope(cs).TableName())
		if err := tx.Delete(&cs).Error; err != nil {
			tx.Rollback()
			errno.Abort(v.ErrDatabase, err, c)
			return
		}
		// 删除定时任务
		jobrunner.RemoveJob(cs.EntryId)
	}

	m.BaseModel.Bind(c, "d", m.ID, orm.DB.NewScope(m).TableName())
	if err := tx.Delete(&m).Error; err != nil {
		tx.Rollback()
		errno.Abort(v.ErrDatabase, err, c)
		return
	}
	logger.Info(fmt.Sprintf("The deleted information is {ID:%d Key:%s Name:%s Icon:%s Attribute:%s Label:%s Relationships:%v Plugin:%s Filters:%s BaseModel:%+v}",
		m.ID, m.Key, m.Name, m.Icon, string(m.Attribute), string(m.Label), m.Relationships, string(m.Plugin), string(m.Filters), m.BaseModel))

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

func UpdateModel(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	// 获取模型和模型配置（当前要修改的版本）
	var m resource.Model
	if err := orm.DB.Where(&resource.Model{ID: id}).First(&m).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}
	// 绑定修改后的数据
	c.BindJSON(&m)
	var mc resource.ModelConfig
	if err := orm.DB.Where(&resource.ModelConfig{ModelId: m.ID, Version: m.Version}).First(&mc).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	// 获取原有attribute key列表
	var old struct {
		Order []string `json:"order"`
	}
	json.Unmarshal(mc.Attribute, &old)
	m.ExistedKeys = old.Order

	// 开启事务
	tx := orm.DB.Begin()

	// 判断是否修改模型配置
	var isUpdateConfig bool = false
	if err = orm.DB.Where(&resource.ModelConfig{ModelId: m.ID, Attribute: m.Attribute, Label: m.Label,
		Filters: m.Filters, Sources: m.Sources, Collectors: m.Collectors}).First(&mc).Error; err != nil {
		if err.Error() == "record not found" {
			// 模型配置有修改，新建一条模型配置记录
			isUpdateConfig = true

			// 获取最大version值
			if err := tx.Where(&resource.ModelConfig{ModelId: m.ID}).Order("version desc").First(&mc).Error; err != nil {
				tx.Rollback()
				errno.Abort(v.ErrDatabase, err, c)
				return
			}

			// 检查attribute key是否有重复
			if err := m.CheckKeys(orm.DB); err != nil {
				errno.Abort(v.ErrValidation, err, c)
				return
			}

			var nmc = resource.ModelConfig{
				ModelId:    m.ID,
				Attribute:  m.Attribute,
				Label:      m.Label,
				Filters:    m.Filters,
				Sources:    m.Sources,
				Collectors: m.Collectors,
				Comment:    m.Comment,
				Version:    mc.Version + 1,
			}
			nmc.BaseModel.Bind(c, "c")
			if err := tx.Create(&nmc).Error; err != nil {
				tx.Rollback()
				errno.Abort(v.ErrDatabase, err, c)
				return
			}
			// 最新版本值
			m.Version = nmc.Version
		} else {
			tx.Rollback()
			errno.Abort(v.ErrDatabase, err, c)
			return
		}
	}

	m.BaseModel.Bind(c, "u")
	if err := tx.Save(&m).Error; err != nil {
		tx.Rollback()
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	tx.Commit()

	var res = struct {
		Code    int         `json:"code"`
		Data    interface{} `json:"data"`
		Message string      `json:"message"`
	}{
		Code: 20000,
		Data: struct {
			UpdateConfig bool `json:"update_config"`
			Version      int  `json:"version"`
		}{
			UpdateConfig: isUpdateConfig,
			Version:      m.Version,
		},
		Message: "OK",
	}

	c.JSON(http.StatusOK, res)
}

func UpdateModelRelationships(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	type body struct {
		Relationships pq.Int64Array `json:"relationships" binding:"required"`
	}

	var b body
	if err := c.Bind(&b); err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	var m resource.Model
	m.Relationships = b.Relationships
	m.BaseModel.Bind(c, "u")
	if err := orm.DB.Model(&resource.Model{ID: id}).UpdateColumns(&m).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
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

func UpdateModelPlugin(c *gin.Context) {
	type body struct {
		ID     int             `json:"id" binding:"required"`
		Plugin json.RawMessage `json:"plugin" binding:"required"`
	}

	var b body
	if err := c.Bind(&b); err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	var m resource.Model
	m.Plugin = b.Plugin
	m.BaseModel.Bind(c, "u")
	if err := orm.DB.Model(&resource.Model{ID: b.ID}).UpdateColumns(&m).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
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

func UpdateModelOwner(c *gin.Context) {
	type body struct {
		ID    int    `json:"id" binding:"required"`
		Owner string `json:"owner" binding:"required"`
	}

	var b body
	if err := c.Bind(&b); err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	var m resource.Model
	if err := orm.DB.Where(&resource.Model{ID: b.ID}).First(&m).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	// 只有当前操作人为owner时才能修改
	operator := fmt.Sprintf("%s(%s)", c.GetString("username"), c.GetString("nickname"))
	if operator != m.Owner {
		errno.Abort(v.ErrAuthentication, errors.New("只有模型OWNER才能操作"), c)
		return
	}

	m.Owner = b.Owner
	m.BaseModel.Bind(c, "u")
	if err := orm.DB.Model(&resource.Model{ID: b.ID}).UpdateColumns(&m).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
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

func UpdateModelSort(c *gin.Context) {
	type sort struct {
		ID       int `json:"id" binding:"required"`
		ParentId int `json:"parent_id" binding:"required"`
		Sort     int `json:"sort" binding:"required"`
	}

	var ss []sort
	if err := c.Bind(&ss); err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	// 开启事务
	tx := orm.DB.Begin()

	for _, s := range ss {
		var m = resource.Model{
			ParentId: s.ParentId,
			Sort:     s.Sort,
		}
		m.BaseModel.Bind(c, "u")
		if err := tx.Model(&resource.Model{ID: s.ID}).UpdateColumns(&m).Error; err != nil {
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
}

// 修改资源模型端口列表
func UpdateModelPorts(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	var body struct {
		Type  string         `json:"type" binding:"required"` // 类型：update修改、append追加
		Ports pq.StringArray `json:"ports" binding:"required"`
	}
	if err := c.Bind(&body); err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	var m resource.Model
	if err := orm.DB.Model(&resource.Model{}).Where(&resource.Model{ID: id}).First(&m).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	// 修改
	switch body.Type {
	case "update":
		m.Ports = body.Ports

	case "append":
		m.Ports = append(m.Ports, body.Ports...)

	default:
		errno.Abort(v.ErrBind, errors.New("type字段只能为update（修改）或append（追加）"), c)
		return
	}

	m.BaseModel.Bind(c, "u")
	if err := orm.DB.Save(&m).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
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

// 发布模型配置版本
func ReleaseModelConfig(c *gin.Context) {
	type body struct {
		ID      int `json:"id" binding:"required"`
		Version int `json:"version" binding:"required"`
	}

	var b body
	if err := c.Bind(&b); err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	var m resource.Model
	if err := orm.DB.Where(&resource.Model{ID: b.ID}).First(&m).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	// 只有当前操作人为owner时才能修改
	operator := fmt.Sprintf("%s(%s)", c.GetString("username"), c.GetString("nickname"))
	if operator != m.Owner {
		errno.Abort(v.ErrAuthentication, errors.New("只有模型OWNER才能操作"), c)
		return
	}

	// 开启事务
	tx := orm.DB.Begin()

	// 先将已有release置为false
	var sql = "update cmdb_model_configs set release = false where model_id = ? and release = true and version <> ?"
	if err := tx.Exec(sql, b.ID, b.Version).Error; err != nil {
		tx.Rollback()
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	// 将指定version release置为true
	var mc resource.ModelConfig
	if err := tx.Model(&resource.ModelConfig{}).Where(&resource.ModelConfig{ModelId: b.ID, Version: b.Version}).First(&mc).
		Update(&resource.ModelConfig{Release: true}).Error; err != nil {
		tx.Rollback()
		errno.Abort(v.ErrDatabase, err, c)
		return
	}
	m.Attribute = mc.Attribute

	if hasCollector(m.Attribute) && !hasStrategy(m.ID) {
		// 有自动采集字段，没有采集策略
		var cs = governance.CollectStrategy{
			ModelId: m.ID,
			Cron:    genDefaultCron(),
		}
		cs.BaseModel.Bind(c, "c")
		if err := tx.Create(&cs).Error; err != nil {
			tx.Rollback()
			errno.Abort(v.ErrDatabase, err, c)
			return
		}
		// 添加cron定时任务
		entryId, err := jobrunner.AddCollectJob(cs.ID, cs.Cron)
		if err != nil {
			tx.Rollback()
			errno.Abort(v.ErrDatabase, err, c)
			return
		}
		// 记录策略对应的定时任务ID
		cs.EntryId = int(entryId)
		cs.BaseModel.Bind(c, "u")
		if err := tx.Save(&cs).Error; err != nil {
			tx.Rollback()
			errno.Abort(v.ErrDatabase, err, c)
			return
		}
	} else if !hasCollector(m.Attribute) && hasStrategy(m.ID) {
		// 没有自动采集字段，有采集策略
		var cs governance.CollectStrategy
		if err := tx.Where(&governance.CollectStrategy{ModelId: m.ID}).First(&cs).Error; err == nil {
			cs.BaseModel.Bind(c, "d", cs.ID, orm.DB.NewScope(cs).TableName())
			if err := tx.Delete(&cs).Error; err != nil {
				tx.Rollback()
				errno.Abort(v.ErrDatabase, err, c)
				return
			}
			// 删除定时任务
			jobrunner.RemoveJob(cs.EntryId)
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

// 导入模型
func ImportModel(c *gin.Context) {
	// 获取文件头
	content, _, err := c.Request.FormFile("file")
	if err != nil {
		c.String(http.StatusBadRequest, "请求失败")
		return
	}

	// 及时关闭文件，避免内存泄漏
	if content != nil {
		defer content.Close()
	}

	buf := bytes.NewBuffer(nil)
	if _, err = io.Copy(buf, content); err != nil {
		return
	}

	var m resource.Model
	sd := secret.Decrypt(buf.String())
	if err := json.Unmarshal([]byte(sd), &m); err != nil {
		errno.Abort(v.ErrBind, errors.New("资源模型解析失败："+err.Error()), c)
		return
	}

	var res = struct {
		Code    int         `json:"code"`
		Data    interface{} `json:"data"`
		Message string      `json:"message"`
	}{
		Code:    20000,
		Data:    m,
		Message: "OK",
	}

	c.JSON(http.StatusOK, res)
}

// 导出模型（加密）
func ExportModel(c *gin.Context) {
	var body struct {
		ID      int `json:"id"`
		Version int `json:"version"`
	}

	if err := c.Bind(&body); err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	var m resource.Model
	if err := orm.DB.Where(&resource.Model{ID: body.ID}).First(&m).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	// 获取指定版本模型配置
	var mc resource.ModelConfig
	if err := orm.DB.Where(&resource.ModelConfig{ModelId: m.ID, Version: body.Version}).First(&mc).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}
	m.Attribute = mc.Attribute
	m.Label = mc.Label
	m.Filters = mc.Filters
	m.Sources = mc.Sources
	m.Collectors = mc.Collectors
	m.Comment = mc.Comment

	b, _ := json.Marshal(m)
	se := secret.Encrypt(string(b))

	var res = struct {
		Code    int         `json:"code"`
		Data    interface{} `json:"data"`
		Message string      `json:"message"`
	}{
		Code:    20000,
		Data:    se,
		Message: "OK",
	}

	c.JSON(http.StatusOK, res)
}

// 判断资源模型是否有自动采集字段
func hasCollector(raw json.RawMessage) bool {
	var attr struct {
		FormDesc map[string]struct {
			DataSource struct {
				Method int `json:"method"`
			} `json:"dataSource"`
		} `json:"formDesc"`
	}
	json.Unmarshal(raw, &attr)
	for _, v := range attr.FormDesc {
		if v.DataSource.Method == 3 {
			return true
		}
	}
	return false
}

func hasStrategy(id int) bool {
	var cnt int
	orm.DB.Model(&governance.CollectStrategy{}).Where("model_id = ?", id).Count(&cnt)
	return cnt > 0
}

// 生成默认采集周期：每天0点~5点随机开始
func genDefaultCron() string {
	rand.Seed(time.Now().UnixNano())
	// 格式：second,minute,hour,day,month,week
	return fmt.Sprintf("%d %d %d * * * ", 0, rand.Intn(60), rand.Intn(6))
}
