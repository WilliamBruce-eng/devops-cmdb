package model

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"Micro/plugin/errno"
	"Micro/plugin/logger"
	"Micro/v"
	"cmdb/model/resource"
	"cmdb/orm"

	"github.com/gin-gonic/gin"
)

// 请求数据结构体
type body struct {
	Direction string          `json:"direction"`
	ID        int             `json:"id"`
	Key       string          `json:"key"`
	Mapping   int             `json:"mapping"`
	Rules     json.RawMessage `json:"rules"`
	Quality   bool            `json:"quality"`
}

func CreateModelRelation(c *gin.Context) {
	var body struct {
		ModelId         int             `json:"model_id"`
		RelationModelId int             `json:"relation_model_id"`
		Direction       string          `json:"direction"`
		Mapping         int             `json:"mapping"`
		Rules           json.RawMessage `json:"rules"`
		Quality         bool            `json:"quality"`
	}
	if err := c.Bind(&body); err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	var m resource.ModelRelation
	if body.Direction == "right" {
		m.Source = body.ModelId
		m.Target = body.RelationModelId
	} else {
		m.Source = body.RelationModelId
		m.Target = body.ModelId
	}
	m.Mapping = body.Mapping
	m.Rules = body.Rules
	m.Quality = body.Quality
	m.BaseModel.Bind(c, "c")
	if err := orm.DB.Create(&m).Error; err != nil {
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

func GetModelRelationById(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	type relation struct {
		Rid     int             `json:"rid"`
		Sid     int             `json:"sid"`
		Sname   string          `json:"sname"`
		Sicon   string          `json:"sicon"`
		Slabel  json.RawMessage `json:"slabel"`
		Sdesc   string          `json:"sdesc"`
		Tid     int             `json:"tid"`
		Tname   string          `json:"tname"`
		Ticon   string          `json:"ticon"`
		Tlabel  json.RawMessage `json:"tlabel"`
		Tdesc   string          `json:"tdesc"`
		Mapping int             `json:"mapping"`
		Rules   json.RawMessage `json:"rules"`
		Quality bool            `json:"quality"`
	}

	var rl []relation
	var sql = `(select r.id rid,s.id sid,s.name sname,s.icon sicon,sc.label slabel,sc.attribute->>'formDesc' as sdesc,
		t.id tid,t.name tname,t.icon ticon,tc.label tlabel,tc.attribute->>'formDesc' as tdesc,r.mapping,r.rules,r.quality 
		from cmdb_model_relations r,cmdb_models s,cmdb_models t,cmdb_model_configs sc,cmdb_model_configs tc 
		where r.source = s.id and r.target = t.id and s.id = ? and s.id = sc.model_id and sc.release = true and t.id = tc.model_id and tc.release = true
		union all
		select r.id rid,s.id sid,s.name sname,s.icon sicon,sc.label slabel,sc.attribute->>'formDesc' as sdesc,
		t.id tid,t.name tname,t.icon,tc.label tlabel,tc.attribute->>'formDesc' as tdesc,r.mapping,r.rules,r.quality 
		from cmdb_model_relations r,cmdb_models s,cmdb_models t,cmdb_model_configs sc,cmdb_model_configs tc 
		where r.source = s.id and r.target = t.id and t.id = ? and s.id = sc.model_id and sc.release = true and t.id = tc.model_id and tc.release = true) order by rid`
	if err := orm.DB.Raw(sql, id, id).Scan(&rl).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	type model struct {
		ID   int    `json:"id"`
		Name string `json:"name"`
	}

	var ml []model
	if err := orm.DB.Model(&resource.Model{}).Select("id,name").Scan(&ml).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	// 返回数据结构定义
	type item struct {
		Type       string                 `json:"type"`
		RelationID int                    `json:"relation_id"`
		Direction  string                 `json:"direction"`
		ID         int                    `json:"id"`
		Name       string                 `json:"name"`
		Icon       string                 `json:"icon"`
		Label      json.RawMessage        `json:"label"`
		FormDesc   map[string]interface{} `json:"formDesc"`
		Desc       []interface{}          `json:"desc"`
		Mapping    int                    `json:"mapping"`
		Rules      json.RawMessage        `json:"rules"`
		Quality    bool                   `json:"quality"`
	}

	type data struct {
		Items  []item      `json:"items"`
		Models interface{} `json:"models"`
	}

	// 数据处理
	var res = struct {
		Code    int    `json:"code"`
		Data    data   `json:"data"`
		Message string `json:"message"`
	}{
		Code: 20000,
		Data: data{
			Models: ml,
		},
		Message: "OK",
	}

	// 去重
	var exists = make(map[int]bool)
	for _, r := range rl {
		if exists[r.Rid] {
			continue
		}
		var formDesc map[string]interface{}
		if id == r.Sid {
			json.Unmarshal([]byte(r.Tdesc), &formDesc)
			res.Data.Items = append(res.Data.Items, item{
				Type:       "source",
				RelationID: r.Rid,
				Direction:  "right",
				ID:         r.Tid,
				Name:       r.Tname,
				Icon:       r.Ticon,
				Label:      r.Tlabel,
				FormDesc:   formDesc,
				Desc:       transToArray(r.Tdesc),
				Mapping:    r.Mapping,
				Rules:      r.Rules,
				Quality:    r.Quality,
			})
		} else {
			json.Unmarshal([]byte(r.Sdesc), &formDesc)
			res.Data.Items = append(res.Data.Items, item{
				Type:       "target",
				RelationID: r.Rid,
				Direction:  "left",
				ID:         r.Sid,
				Name:       r.Sname,
				Icon:       r.Sicon,
				Label:      r.Slabel,
				FormDesc:   formDesc,
				Desc:       transToArray(r.Sdesc),
				Mapping:    r.Mapping,
				Rules:      r.Rules,
				Quality:    r.Quality,
			})
		}
		exists[r.Rid] = true
	}

	c.JSON(http.StatusOK, res)
}

func transToArray(desc string) (arr []interface{}) {
	var m map[string]struct {
		Label string `json:"label"`
	}
	json.Unmarshal([]byte(desc), &m)

	type data struct {
		Value string `json:"value"`
		Label string `json:"label"`
	}
	for k, v := range m {
		arr = append(arr, data{
			Value: k,
			Label: v.Label,
		})
	}

	return
}

func DeleteModelRelation(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	var body struct {
		Force bool `json:"force"`
	}
	if err := c.Bind(&body); err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	var mr resource.ModelRelation
	if err := orm.DB.Where(&resource.ModelRelation{ID: id}).First(&mr).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	// 判断当前关联关系下，是否有对应的实例关联关系
	var ril []resource.InstanceRelation
	if err := orm.DB.Where(&resource.InstanceRelation{Relation: id}).Find(&ril).Error; err != nil {
		if err.Error() != "record not found" {
			errno.Abort(v.ErrDatabase, errors.New("获取实例关联关系失败："+err.Error()), c)
			return
		}
	}

	if !body.Force {
		var res = struct {
			Code    int    `json:"code"`
			Data    int    `json:"data"`
			Message string `json:"message"`
		}{
			Code:    20000,
			Data:    len(ril),
			Message: "OK",
		}

		c.JSON(http.StatusOK, res)
		return
	}

	// 开启事务
	tx := orm.DB.Begin()

	// 1. 删除模型关联关系
	mr.BaseModel.Bind(c, "d", mr.ID, orm.DB.NewScope(mr).TableName())
	if err := tx.Delete(&mr).Error; err != nil {
		tx.Rollback()
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	// 2. 删除对应的实例关联关系
	if len(ril) > 0 {
		for _, ri := range ril {
			ri.BaseModel.Bind(c, "d", ri.ID, orm.DB.NewScope(ri).TableName())
			if err := tx.Delete(&ri).Error; err != nil {
				tx.Rollback()
				errno.Abort(v.ErrDatabase, err, c)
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

func UpdateModelRelation(c *gin.Context) {
	relationId, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	var body struct {
		ModelId         int    `json:"model_id"`
		RelationModelId int    `json:"relation_model_id"`
		Direction       string `json:"direction"`
		Mapping         int    `json:"mapping"`
		Quality         bool   `json:"quality"`
	}
	if err := c.Bind(&body); err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	// 获取关联数据
	var m resource.ModelRelation
	if err := orm.DB.Where(&resource.ModelRelation{ID: relationId}).First(&m).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	var direction string
	var relationModelId int
	if body.ModelId == m.Source {
		direction = "right"
		relationModelId = m.Target
	} else {
		direction = "left"
		relationModelId = m.Source
	}

	// 开启事务
	tx := orm.DB.Begin()

	if body.RelationModelId != relationModelId {
		// 关联模型不一致
		// 1. 创建新的模型关联关系
		var sourceId int
		var targetId int
		if direction == "right" {
			sourceId = body.ModelId
			targetId = body.RelationModelId
		} else {
			sourceId = body.RelationModelId
			targetId = body.ModelId
		}
		var nm = resource.ModelRelation{
			Source:  sourceId,
			Target:  targetId,
			Mapping: body.Mapping,
			Quality: body.Quality,
		}
		nm.BaseModel.Bind(c, "c")
		if err := tx.Create(&nm).Error; err != nil {
			tx.Rollback()
			errno.Abort(v.ErrDatabase, err, c)
			return
		}
		// 2. 删除当前模型关联关系
		m.BaseModel.Bind(c, "d", m.ID, orm.DB.NewScope(m).TableName())
		if err := tx.Delete(&m).Error; err != nil {
			tx.Rollback()
			errno.Abort(v.ErrDatabase, err, c)
			return
		}
		// 3. 删除对应的实例关联关系
		var irl []resource.InstanceRelation
		if err := orm.DB.Where(&resource.InstanceRelation{Relation: relationId}).Find(&irl).Error; err != nil {
			errno.Abort(v.ErrDatabase, err, c)
			return
		}
		for _, ir := range irl {
			ir.BaseModel.Bind(c, "d", ir.ID, orm.DB.NewScope(ir).TableName())
			if err := tx.Delete(&ir).Error; err != nil {
				tx.Rollback()
				errno.Abort(v.ErrDatabase, err, c)
				return
			}
		}

	} else if body.Direction != direction {
		// 方向不一致
		// 1. 更新模型关系
		var s = m.Source
		var t = m.Target
		m.Source = t
		m.Target = s
		m.Mapping = body.Mapping
		m.BaseModel.Bind(c, "u")
		if err := tx.Save(&m).Error; err != nil {
			tx.Rollback()
			errno.Abort(v.ErrDatabase, err, c)
			return
		}
		// 2. 更新资源实例关系
		var irl []resource.InstanceRelation
		if err := orm.DB.Where(&resource.InstanceRelation{Relation: m.ID}).Find(&irl).Error; err != nil {
			errno.Abort(v.ErrDatabase, err, c)
			return
		}
		if len(irl) > 0 {
			for _, r := range irl {
				var s = r.Source
				var t = r.Target
				r.Source = t
				r.Target = s
				r.BaseModel.Bind(c, "u")
				if err := tx.Save(&r).Error; err != nil {
					tx.Rollback()
					errno.Abort(v.ErrDatabase, err, c)
					return
				}
			}
		}

	} else if body.Mapping != m.Mapping {
		// 限制条件不一致
		m.Mapping = body.Mapping
		m.BaseModel.Bind(c, "u")
		if err := tx.Save(&m).Error; err != nil {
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

func UpdateModelRelationBak(c *gin.Context) {
	//SQL_Inspect_Done
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	type rbody struct {
		ID   int    `json:"id"`
		Data []body `json:"data"`
	}

	var bd rbody
	if err := c.Bind(&bd); err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	// 开启事务
	tx := orm.DB.Begin()

	// 1、先获取当前关联关系所有ID列表
	var mrl []resource.ModelRelation
	if err := orm.DB.Raw("select * from cmdb_model_relations where source = ? or target = ?", id, id).Scan(&mrl).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	var ids = make(map[int]bool)
	for _, b := range bd.Data {
		var m = resource.ModelRelation{
			Mapping: b.Mapping,
			Rules:   b.Rules,
			Quality: b.Quality,
		}
		if b.Direction == "right" {
			m.Source = id
			m.Target = b.ID
		} else {
			m.Source = b.ID
			m.Target = id
		}

		// 2、判断关联记录是否存在，存在则记录id
		var e resource.ModelRelation
		if orm.DB.Where(&resource.ModelRelation{Source: m.Source, Target: m.Target,
			Mapping: m.Mapping, Rules: m.Rules}).Where("quality = ?", m.Quality).First(&e).RecordNotFound() {
			var f resource.ModelRelation
			// 2.1、判断映射关系是否存在，不存在则新建，存在则更新（同时记录id）
			if orm.DB.Where(&resource.ModelRelation{Source: m.Source, Target: m.Target}).First(&f).RecordNotFound() &&
				orm.DB.Where(&resource.ModelRelation{Source: m.Target, Target: m.Source}).First(&f).RecordNotFound() {
				m.BaseModel.Bind(c, "c")
				if err := tx.Create(&m).Error; err != nil {
					tx.Rollback()
					errno.Abort(v.ErrDatabase, err, c)
					return
				}
			} else {
				// 2.2.1、更新模型关联关系
				m.ID = f.ID
				m.BaseModel.Bind(c, "u")
				if err := tx.Save(&m).Error; err != nil {
					tx.Rollback()
					errno.Abort(v.ErrDatabase, err, c)
					return
				}
				// 2.2.2、更新资源实例关系
				var mrl []resource.InstanceRelation
				if err := orm.DB.Where(&resource.InstanceRelation{Relation: m.ID}).Find(&mrl).Error; err != nil {
					errno.Abort(v.ErrDatabase, err, c)
					return
				}
				if len(mrl) > 0 {
					for _, r := range mrl {
						var s = r.Source
						var t = r.Target
						r.Source = t
						r.Target = s
						r.BaseModel.Bind(c, "u")
						if err := tx.Save(&r).Error; err != nil {
							tx.Rollback()
							errno.Abort(v.ErrDatabase, err, c)
							return
						}
					}
				}
				ids[f.ID] = true
			}
		} else {
			ids[e.ID] = true
		}
	}

	// 根据存在的id删除冗余数据
	for _, mr := range mrl {
		if _, ok := ids[mr.ID]; !ok {
			// 3、删除模型冗余关联关系
			mr.BaseModel.Bind(c, "d", mr.ID, orm.DB.NewScope(mr).TableName())
			if err := tx.Delete(&mr).Error; err != nil {
				tx.Rollback()
				errno.Abort(v.ErrDatabase, err, c)
				return
			}
			logger.Info(fmt.Sprintf("The deleted information is %+v", mr))
			// 4、删除冗余关联关系对应的资源实例关系
			var irl []resource.InstanceRelation
			if err := orm.DB.Where(&resource.InstanceRelation{Relation: mr.ID}).Find(&irl).Error; err != nil {
				tx.Rollback()
				errno.Abort(v.ErrDatabase, err, c)
				return
			}
			for _, ir := range irl {
				ir.BaseModel.Bind(c, "d", ir.ID, orm.DB.NewScope(ir).TableName())
				if err := tx.Delete(&ir).Error; err != nil {
					tx.Rollback()
					errno.Abort(v.ErrDatabase, err, c)
					return
				}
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

// 修改关联规则
func PatchModelRelationRules(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	var body struct {
		Rules json.RawMessage `json:"rules"`
	}
	if err := c.Bind(&body); err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	var m resource.ModelRelation
	if err := orm.DB.Where(&resource.ModelRelation{ID: id}).First(&m).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	m.Rules = body.Rules
	m.BaseModel.Bind(c, "u", m.ID, orm.DB.NewScope(m).TableName())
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

// 修改质量检查
func PatchModelRelationQuality(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	var body struct {
		Quality bool `json:"quality"`
	}
	if err := c.Bind(&body); err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	var m resource.ModelRelation
	if err := orm.DB.Where(&resource.ModelRelation{ID: id}).First(&m).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	m.Quality = body.Quality
	m.BaseModel.Bind(c, "u", m.ID, orm.DB.NewScope(m).TableName())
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
