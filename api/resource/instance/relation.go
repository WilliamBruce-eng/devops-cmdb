package instance

import (
	"errors"
	"fmt"
	"net/http"
	"reflect"
	"strconv"
	"strings"

	"Micro/plugin/errno"
	"Micro/plugin/logger"
	"Micro/util/url"
	"Micro/v"
	"cmdb/model/resource"
	"cmdb/orm"

	"github.com/gin-gonic/gin"
	"github.com/lib/pq"
)

// 请求数据
type Rbody struct {
	RelationID   int    `json:"relation_id"`
	RelationType string `json:"relation_type" binding:"required"`
	Instances    []int  `json:"instances" binding:"required"`
}

func CreateInstanceRelation(c *gin.Context) {
	//SQL_Inspect_Done
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	var rb Rbody
	if err := c.Bind(&rb); err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}
	//1、获取发起关联请求的模型和被关管理模型
	var requestModel, requestedModel resource.Model //requestModel-发起关联的模型   requestedModel-被关联模型
	var sql = `select A.* from cmdb_models A,cmdb_instances B where B.id=? and B.model_id=A.id`
	if err := orm.DB.Raw(sql, id).Scan(&requestModel).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}
	if err := orm.DB.Raw(sql, rb.Instances[0]).Scan(&requestedModel).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}
	InstanceRelationJudgeAndCreate(id, rb, requestModel, requestedModel, c)

	c.JSON(http.StatusOK, rb)
}

//单条创建实例公共部分
func InstanceRelationJudgeAndCreate(id int, rb Rbody, requestModel, requestedModel resource.Model, c *gin.Context) {
	_, mapping, ok := IsCorrectInstancesNumber(id, rb, requestModel, requestedModel)
	if !ok {
		errno.Abort(v.ErrDatabase, errors.New("实例关联数量已达上限"), c)
		return
	}
	if mapping == 1 || mapping == 3 {
		if len(rb.Instances) > 1 {
			errno.Abort(v.ErrDatabase, errors.New("请求关联的实例数量超过上限，请检查"), c)
			return
		}
	}
	// 开启事务
	tx := orm.DB.Begin()
	for _, rid := range rb.Instances {
		var cnt int
		var sid int
		var tid int

		if rb.RelationType == "source" {
			sid = id
			tid = rid
		} else {
			sid = rid
			tid = id
		}
		orm.DB.Model(&resource.InstanceRelation{}).Where(&resource.InstanceRelation{Source: sid, Target: tid}).Count(&cnt)
		if cnt == 0 {
			var m resource.InstanceRelation
			m.Relation = rb.RelationID
			m.Source = sid
			m.Target = tid
			m.BaseModel.Bind(c, "c")
			if err := tx.Create(&m).Error; err != nil {
				tx.Rollback()
				errno.Abort(v.ErrDatabase, err, c)
				return
			}
		}
	}
	tx.Commit()
}

//判断创建关联系时是否符合模型间的对应关系，返回已关联的id集合
func IsCorrectInstancesNumber(id int, rb Rbody, requestModel, requestedModel resource.Model) ([]int, int, bool) {
	//2、获取当前关系中已经关联的实例数量，判断是否符合模型之间的映射关系（一对一，一对多，多对一，多对多等）
	var cnt int
	var sql string
	var mcr resource.ModelRelation
	if rb.RelationType == "source" {
		sql = `select count(C.*) from cmdb_instances A,cmdb_instance_relations B,cmdb_instances C
		where A.id=B.source and B.target=C.id and A.model_id=? and C.model_id=? and A.id=?`
		orm.DB.Where(&resource.ModelRelation{Source: requestModel.ID, Target: requestedModel.ID}).First(&mcr)
	} else if rb.RelationType == "target" {
		sql = `select count(C.*) from cmdb_instances A,cmdb_instance_relations B,cmdb_instances C
		where A.id=B.target and B.source=C.id and A.model_id=? and C.model_id=? and A.id=?`
		orm.DB.Where(&resource.ModelRelation{Source: requestedModel.ID, Target: requestModel.ID}).First(&mcr)
	}
	orm.DB.Raw(sql, requestModel.ID, requestedModel.ID, id).Count(&cnt)

	var m []resource.Instance
	orm.DB.Raw(sql, requestModel.ID, requestedModel.ID, id).Scan(&m)
	if mcr.Mapping == 1 || mcr.Mapping == 3 { //1-1 N-1的情况
		if cnt >= 1 {
			return nil, mcr.Mapping, false
		}
	}
	var oldIDList []int
	if reflect.DeepEqual(m, []resource.Instance{}) { //判断是否为空结构体数据
		for i := 0; i < len(m); i++ {
			oldIDList = append(oldIDList, m[i].ID)
		}
	}
	return oldIDList, mcr.Mapping, true
}

func GetRelationListByRelationId(c *gin.Context, id, rid, mid int) {
	p, err := url.GetParams(c)
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	var where string
	if p.Where != "" {
		where = "and " + p.Where
	}

	var ml []resource.Instance
	var sql = fmt.Sprintf(`select * from cmdb_instances where id in
	(
		select target as id from cmdb_instance_relations where relation = ? and source = ?
		union
		select source as id from cmdb_instance_relations where relation = ? and target = ?
	) %s`, where)

	var valueList []interface{}
	valueList = append(valueList, rid, id, rid, id)

	if err := orm.DB.Raw(sql, valueList...).Scan(&ml).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	// 获取resource对应的model信息
	if mid == 0 && len(ml) > 0 {
		mid = ml[0].ModelId
	}
	_, _, rm, err := GetModelInfoById(mid, "key")
	if err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	// 获取实例列表
	var items = make([]map[string]interface{}, 0)
	if len(ml) > 0 {
		// 返回数据处理，返回id、meta信息
		format := c.DefaultQuery("format", "key")
		for _, m := range ml {
			m.FormatMeta(orm.DB, format, rm)
			items = append(items, m.Data)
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
			Total int         `json:"total"`
			Model interface{} `json:"model"`
		}{
			Items: items,
			Total: len(items),
			Model: rm,
		},
		Message: "OK",
	}

	c.JSON(http.StatusOK, res)
}

func DeleteInstanceRelation(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}
	var mrr []resource.InstanceRelation
	if err := orm.DB.Where(&resource.InstanceRelation{Source: id}).
		Or(&resource.InstanceRelation{Target: id}).Find(&mrr).Delete(&mrr).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}
	logger.Info(fmt.Sprintf("The deleted information is %+v", mrr))
	c.JSON(http.StatusOK, "OK")
}

func UpdateInstanceRelation(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	var rb Rbody
	if err := c.Bind(&rb); err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}
	var requestModel, requestedModel resource.Model //requestModel-发起关联的模型   requestedModel-被关联模型
	var requestInstance resource.Instance           //发起关联的实例信息
	var requestedInstance []resource.Instance       //被关联的实例信息
	var sqlModel, sqlInstances string
	if err := orm.DB.Where(&resource.Instance{ID: id}).First(&requestInstance).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}
	if err := orm.DB.Where(&resource.Model{ID: requestInstance.ModelId}).First(&requestModel).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}
	// 先删除已有关联关系
	//var sql string
	if rb.RelationType == "source" {
		//sql = "delete from cmdb_instance_relations where relation = ? and source = ?"
		sqlModel = `select C.* from cmdb_instance_relations A,cmdb_instances B,cmdb_models C where A.relation=? and A.source=? and A.target=B.id and B.model_id=C.id`
		sqlInstances = `select distinct on (id) B.* from cmdb_instance_relations A,cmdb_instances B where A.relation = ? and A.source =? and B.id=A.target order by id`
	} else if rb.RelationType == "target" {
		//sql = "delete from cmdb_instance_relations where relation = ? and target = ?"
		sqlModel = `select C.* from cmdb_instance_relations A,cmdb_instances B,cmdb_models C where A.relation=? and A.target=? and A.source=B.id and B.model_id=C.id`
		sqlInstances = `select distinct on (id) B.* from cmdb_instance_relations A,cmdb_instances B where A.relation = ? and A.target =? and B.id=A.source order by id`
	} else {
		errno.Abort(v.ErrBind, errors.New("relation_type必须为source或target"), c)
		return
	}

	//根据最新的source列表requestedInstance，比对出被删除的source
	//根据被删除的source，找出该source对应的所有target，减去当前作为target的自己（requestInstance），作为删除方source的最终target列表
	//没被删除的source，找出该source对应的所有的target，加上当前做完target的自己，作为非删除方的source最终target列表，注意，加上的时候注意去重
	var oldIDList []int

	orm.DB.Raw(sqlModel, rb.RelationID, id).Scan(&requestedModel)
	if requestedModel.ID == 0 {
		sqlModel = `select B.* from cmdb_instances A,cmdb_models B where A.id=? and A.model_id=B.id`
		if err := orm.DB.Raw(sqlModel, rb.Instances[0]).Scan(&requestedModel).Error; err != nil {
			errno.Abort(v.ErrDatabase, err, c)
			return
		}
	}
	orm.DB.Raw(sqlInstances, rb.RelationID, id).Scan(&requestedInstance) //原来关联的实例id集合
	for i := 0; i < len(requestedInstance); i++ {
		oldIDList = append(oldIDList, requestedInstance[i].ID)
	}

	// 开启事务
	tx := orm.DB.Begin()

	var rr []resource.InstanceRelation
	if err := orm.DB.Where(&resource.InstanceRelation{Relation: rb.RelationID, Source: id}).
		Or(&resource.InstanceRelation{Relation: rb.RelationID, Target: id}).Find(&rr).Error; err != nil {
		tx.Rollback()
		errno.Abort(v.ErrDatabase, err, c)
		return
	}
	if len(rr) > 0 {
		for _, r := range rr {
			r.BaseModel.Bind(c, "d", r.ID, orm.DB.NewScope(r).TableName())
			if err := tx.Delete(&r).Error; err != nil {
				tx.Rollback()
				errno.Abort(v.ErrDatabase, err, c)
				return
			}
			logger.Info(fmt.Sprintf("The deleted information is %+v", r))
		}
	}
	// 创建新的关联关系
	for _, rid := range rb.Instances {
		var sid int
		var tid int

		if rb.RelationType == "source" {
			sid = id
			tid = rid
		} else {
			sid = rid
			tid = id
		}

		var m resource.InstanceRelation
		m.Relation = rb.RelationID
		m.Source = sid
		m.Target = tid
		m.BaseModel.Bind(c, "c")
		if err := tx.Create(&m).Error; err != nil {
			tx.Rollback()
			errno.Abort(v.ErrDatabase, err, c)
			return
		}
	}

	tx.Commit()

	type result struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	}

	var res = result{
		Code:    20000,
		Message: "OK",
	}

	c.JSON(http.StatusOK, res)
}

func judgeList(new []int, old []int) (addIDList []int, deleteIDList []int) {
	if len(new) == 0 { //如果新的source列表为空，则表示是删除当前所有关联关系
		deleteIDList = old
		return
	} else if len(old) == 0 { //如果旧的source列表为空，则表示是从0开始新增关联关系
		addIDList = new
		return
	}
	//对新旧列表进行比对
	for i := 0; i < len(old); i++ {
		cnt := 0
		for j := 0; j < len(new); j++ {
			if old[i] == new[j] {
				cnt = 1 //如果新列表中存在旧的列表中id，则删除another列表中的该id
				new = append(new[:j], new[j+1:]...)
				continue
			}
		}
		if cnt == 0 {
			deleteIDList = append(deleteIDList, old[i])
		}
	}
	addIDList = new
	return
}

func GetTargetIDList(id int, RelationID int, addID int) (newIDList []int) {
	var toTarget []resource.Instance
	var sql = `select B.* from cmdb_instance_relations A,cmdb_instances B where A.relation=? and A.source=? and A.target=B.id`
	orm.DB.Raw(sql, RelationID, addID).Scan(&toTarget) //找到source实例关联的除了target之外的其他的实例
	newIDList = []int{}
	for i := 0; i < len(toTarget); i++ {
		if toTarget[i].ID != id {
			newIDList = append(newIDList, toTarget[i].ID)
		}
	}
	return
}

/*
	获取实例及其直接关联实例列表
	GET /v1/relations/instances?model_id=mid&relation_id=rid
*/
func GetInstancesWithRelation(c *gin.Context) {
	p, err := url.GetParams(c)
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}
	var where string
	if p.Where != "" {
		where = "and " + strings.Replace(p.Where, "meta", "t1.meta", -1)
	}
	modelId, err := strconv.Atoi(c.DefaultQuery("model_id", "0"))
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}
	if modelId == 0 {
		errno.Abort(v.ErrBind, errors.New("缺少请求参数model_id"), c)
		return
	}
	relationId, err := strconv.Atoi(c.DefaultQuery("relation_id", "0"))
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}
	if relationId == 0 {
		errno.Abort(v.ErrBind, errors.New("缺少请求参数relation_id"), c)
		return
	}
	// 筛选参数
	filter := c.DefaultQuery("filter", "")

	_, _, rm, err := GetModelInfoById(modelId, "key")
	if err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	var mr resource.ModelRelation
	if err := orm.DB.Where(&resource.ModelRelation{ID: relationId}).First(&mr).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	var rrm resource.Model
	var sql string
	if modelId == mr.Source {
		_, _, rrm, err = GetModelInfoById(mr.Target, "key")
		if err != nil {
			errno.Abort(v.ErrDatabase, err, c)
			return
		}
		if filter == "relationd" {
			sql = fmt.Sprintf(`select t1.*,array_agg(t2.id) as relation_ids from cmdb_instances t1
				left join cmdb_instance_relations r on r.relation = ? and t1.id = r.source
				left join cmdb_instances t2 on r.target = t2.id
				where t1.model_id = ? and r.target is not null and t2.id is not null %s group by t1.id order by %s limit ? offset ?`, where, p.Order)
		} else if filter == "unrelation" {
			sql = fmt.Sprintf(`select t1.* from cmdb_instances t1
				left join cmdb_instance_relations r on r.relation = ? and t1.id = r.source
				left join cmdb_instances t2 on r.target = t2.id
				where t1.model_id = ? and r.target is null %s group by t1.id order by %s limit ? offset ?`, where, p.Order)
		}
	} else {
		_, _, rrm, err = GetModelInfoById(mr.Source, "key")
		if err != nil {
			errno.Abort(v.ErrDatabase, err, c)
			return
		}
		if filter == "relationd" {
			sql = fmt.Sprintf(`select t1.*,array_agg(t2.id) as relation_ids from cmdb_instances t1
				left join cmdb_instance_relations r on r.relation = ? and t1.id = r.target
				left join cmdb_instances t2 on r.source = t2.id
				where t1.model_id = ? and r.source is not null and t2.id is not null %s group by t1.id order by %s limit ? offset ?`, where, p.Order)
		} else if filter == "unrelation" {
			sql = fmt.Sprintf(`select t1.* from cmdb_instances t1
				left join cmdb_instance_relations r on r.relation = ? and t1.id = r.target
				left join cmdb_instances t2 on r.source = t2.id
				where t1.model_id = ? and r.source is null %s group by t1.id order by %s limit ? offset ?`, where, p.Order)
		}
	}

	var ml []resource.Instance
	if err := orm.DB.Raw(sql, relationId, modelId, p.Limit, p.Offset).Scan(&ml).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	// 返回数据处理，返回id、model_id、meta信息
	items := make([]interface{}, 0)
	format := c.DefaultQuery("format", "key")
	for _, m := range ml {
		m.FormatMeta(orm.DB, format, rm)
		m.Data["relation_ids"] = m.RelationIds
		// 获取关联实例信息
		var rml []resource.Instance
		var ids []int
		for _, id := range m.RelationIds {
			ids = append(ids, int(id))
		}
		if err := orm.DB.Where("id in (?)", ids).Find(&rml).Error; err != nil {
			logger.Error(err)
		}
		var relations []map[string]interface{}
		for _, rmi := range rml {
			rmi.FormatMeta(orm.DB, format, rrm)
			relations = append(relations, rmi.Data)
		}
		m.Data["relations"] = relations
		items = append(items, m.Data)
	}

	var res = struct {
		Code    int         `json:"code"`
		Data    interface{} `json:"data"`
		Message string      `json:"message"`
	}{
		Code: 20000,
		Data: struct {
			Items         interface{} `json:"items"`
			Model         interface{} `json:"model"`
			RelationModel interface{} `json:"relation_model"`
		}{
			Items:         items,
			Model:         rm,
			RelationModel: rrm,
		},
		Message: "OK",
	}

	c.JSON(http.StatusOK, res)
}

/*
	获取指定实例已关联的实例列表（直接关联）
	GET /v1/relations/instances/{instance_id}?model_id=mid&relation_id=rid
*/
func GetInstancesWithRelationByInstanceId(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}
	mid, err := strconv.Atoi(c.DefaultQuery("model_id", "0"))
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}
	if mid == 0 {
		errno.Abort(v.ErrBind, errors.New("缺少请求参数model_id"), c)
		return
	}
	rid, err := strconv.Atoi(c.DefaultQuery("relation_id", "0"))
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}
	if rid == 0 {
		errno.Abort(v.ErrBind, errors.New("缺少请求参数relation_id"), c)
		return
	}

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

	var where string
	if mr.Source == mid {
		where = "id in (select source from cmdb_instance_relations where relation = ? and target = ?)"
	} else {
		where = "id in (select target from cmdb_instance_relations where relation = ? and source = ?)"
	}

	var ml []resource.Instance
	if err := orm.DB.Where(where, rid, id).Find(&ml).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	// 返回数据处理，返回id、model_id、meta信息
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
		}{
			Items: items,
			Total: len(items),
		},
		Message: "OK",
	}

	c.JSON(http.StatusOK, res)
}

/*
	获取指定实例关联资源实例列表（间接关联）
	GET /v1/relationship/instances?instance_id=intance_id&model_id=model_id
	params:
		instance_id: 指定实例ID
		model_id: 关联资源模型ID
*/
func GetRelationshipInstances(c *gin.Context) {
	id, err := strconv.Atoi(c.DefaultQuery("instance_id", "0"))
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}
	if id == 0 {
		errno.Abort(v.ErrBind, errors.New("缺少请求参数instance_id"), c)
		return
	}

	mid, err := strconv.Atoi(c.DefaultQuery("model_id", "0"))
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}
	if mid == 0 {
		errno.Abort(v.ErrBind, errors.New("缺少请求参数model_id"), c)
		return
	}

	p, err := url.GetParams(c)
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	// 获取指定实例信息
	var ri resource.Instance
	if err := orm.DB.Where(&resource.Instance{ID: id}).First(&ri).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	// 获取关联资源模型信息
	_, _, rm, err := GetModelInfoById(mid, "key")
	if err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	// 获取关联资源实例ID列表
	var row struct {
		Trace pq.Int64Array `json:"trace"`
	}
	var sql = `with recursive 
		targetstream as
		(
				select 1 as lvl, r.source, r.target, array[]::int[] || r.source || r.target as trace 
						from cmdb_model_relations r 
				where r.source = ?
				union all
				select ts.lvl +1, r.source, r.target, ts.trace || r.target
						from cmdb_model_relations r , targetstream ts 
				where r.source = ts.target
						and not r.target = any(ts.trace)
		),
		sourcestream as
		(
				select 1 as lvl, r.source, r.target, array[]::int[] || r.source || r.target as trace 
						from cmdb_model_relations r 
				where r.target = ?
				union all
				select ss.lvl +1, r.source, r.target, r.source || ss.trace 
						from cmdb_model_relations r , sourcestream ss 
				where r.target = ss.source
						and not r.source = any(ss.trace)
		)
		select ss.lvl, ss.trace from sourcestream ss
		where ss.trace @> array[?]::int[]
				union all
		select ts.lvl, ts.trace from targetstream ts
		where ts.trace @> array[?]::int[]
		order by lvl limit 1`
	if err := orm.DB.Raw(sql, ri.ModelId, ri.ModelId, []int{ri.ModelId, mid}, []int{ri.ModelId, mid}).Scan(&row).Error; err != nil {
		if err.Error() == "record not found" {
			err = errors.New("还未与当前资源建立直接或间接的关联关系")
		}
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	var rels []struct {
		Source  int `json:"source"`  // 源实例ID
		Target  int `json:"target"`  // 目标实例ID
		Msource int `json:"msource"` // 源模型ID
		Mtarget int `json:"mtarget"` // 目标模型ID
	}
	sql = `with recursive 
		targetstream as
		(
				select 1 as lvl, r.source, r.target, m.source as msource, m.target as mtarget,
					array[]::int[] || r.source || r.target as trace, array[]::int[] || m.source || m.target as mtrace 
						from cmdb_instance_relations r, cmdb_model_relations m
				where r.relation = m.id and r.source = ?
				union all
				select ts.lvl +1, r.source, r.target, m.source as msource, m.target as mtarget, ts.trace || r.target, ts.mtrace || m.target
						from cmdb_instance_relations r, cmdb_model_relations m , targetstream ts 
				where r.relation = m.id and r.source = ts.target
						and not r.target = any(ts.trace)
						and m.target = any(array[?]::int[])
		),
		sourcestream as
		(
				select 1 as lvl, r.source, r.target, m.source as msource, m.target as mtarget,
					array[]::int[] || r.source || r.target as trace, array[]::int[] || m.source || m.target as mtrace 
						from cmdb_instance_relations r, cmdb_model_relations m
				where r.relation = m.id and r.target = ?
				union all
				select ss.lvl +1, r.source, r.target, m.source as msource, m.target as mtarget, r.source || ss.trace, m.source || ss.mtrace
						from cmdb_instance_relations r, cmdb_model_relations m , sourcestream ss 
				where r.relation = m.id and r.target = ss.source
						and not r.source = any(ss.trace)
						and m.source = any(array[?]::int[])
		)
		select ss.* from sourcestream ss
				union all
		select ts.* from targetstream ts`
	var traceIds []int64
	for _, traceId := range row.Trace {
		traceIds = append(traceIds, traceId)
	}
	if err := orm.DB.Raw(sql, id, traceIds, id, traceIds).Scan(&rels).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	var ids []int
	var idExists = make(map[int]bool)
	for _, rel := range rels {
		if mid == rel.Msource {
			if _, ok := idExists[rel.Source]; !ok {
				ids = append(ids, rel.Source)
				idExists[rel.Source] = true
			}
		} else if mid == rel.Mtarget {
			if _, ok := idExists[rel.Target]; !ok {
				ids = append(ids, rel.Target)
				idExists[rel.Target] = true
			}
		}
	}

	// 获取关联资源实例信息
	var cnt int
	if err := orm.DB.Model(&resource.Instance{}).Where("id in (?)", ids).Where(p.Where).Count(&cnt).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}
	var insl []resource.Instance
	if err := orm.DB.Where("id in (?)", ids).Where(p.Where).
		Order(p.Order).Limit(p.Limit).Offset(p.Offset).Find(&insl).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	// 返回数据处理，返回id、model_id、meta信息
	var items = make([]interface{}, 0)
	format := c.DefaultQuery("format", "key")
	for _, ins := range insl {
		ins.FormatMeta(orm.DB, format, rm)
		items = append(items, ins.Data)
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
