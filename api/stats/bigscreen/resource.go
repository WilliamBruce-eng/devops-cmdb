package bigscreen

import (
	"fmt"
	"math"
	"net/http"
	"time"

	"Micro/plugin/errno"
	"Micro/v"
	"cmdb/model/governance"
	"cmdb/model/resource"
	"cmdb/orm"

	"github.com/gin-gonic/gin"
)

/*
	统计实例总数（排除孤儿资源）
*/
func GetInstanceCount(c *gin.Context) {
	var cnt int
	if err := orm.DB.Model(&resource.Instance{}).Where("model_id in (select id from cmdb_models)").
		Count(&cnt).Error; err != nil {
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
			Value int `json:"value"`
		}{
			Value: cnt,
		},
		Message: "操作成功",
	}

	c.JSON(http.StatusOK, res)
}

/* 按模型分类统计实例数，并按sort排序 */
func GetInstanceCountByClass(c *gin.Context) {
	var data []struct {
		Name  string `json:"name"`
		Value int    `json:"value"`
	}
	var sql = `select m1.name,count(i.id) as value from cmdb_models m1 left join cmdb_models m2 on m1.id = m2.parent_id 
		left join cmdb_instances i on m2.id = i.model_id where m1.parent_id = -1 group by m1.name,m1.sort order by value desc`
	if err := orm.DB.Raw(sql).Scan(&data).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	var res = struct {
		Code    int         `json:"code"`
		Data    interface{} `json:"data"`
		Message string      `json:"message"`
	}{
		Code:    20000,
		Data:    data,
		Message: "操作成功",
	}

	c.JSON(http.StatusOK, res)
}

/* 按模型统计实例数，并按数量倒序排序 */
func GetInstanceCountByModel(c *gin.Context) {
	var data []struct {
		Name  string `json:"name"`
		Value int    `json:"value"`
	}
	var sql = `select m.name,count(i.id) as value from cmdb_models m,cmdb_instances i 
		where m.id = i.model_id and m.parent_id <> -1 group by m.name order by value desc`
	if err := orm.DB.Raw(sql).Scan(&data).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	var res = struct {
		Code    int         `json:"code"`
		Data    interface{} `json:"data"`
		Message string      `json:"message"`
	}{
		Code:    20000,
		Data:    data,
		Message: "操作成功",
	}

	c.JSON(http.StatusOK, res)
}

/*
	统计采集器总数
*/
func GetCollectorCount(c *gin.Context) {
	var cnt int
	if err := orm.DB.Model(&governance.Collector{}).Count(&cnt).Error; err != nil {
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
			Value int `json:"value"`
		}{
			Value: cnt,
		},
		Message: "操作成功",
	}

	c.JSON(http.StatusOK, res)
}

/* 统计自动采集覆盖率 */
func GetCollectorCoverage(c *gin.Context) {
	// 获取配置了自动采集的模型数量
	var num float64
	if err := orm.DB.Model(&governance.CollectStrategy{}).Count(&num).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}
	// 获取模型总数
	var total float64
	if err := orm.DB.Model(&resource.Model{}).Where("parent_id <> -1").Count(&total).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}
	// 计算覆盖率，四舍五入
	coverage := math.Floor(num/total*100 + 0.5)

	var res = struct {
		Code    int         `json:"code"`
		Data    interface{} `json:"data"`
		Message string      `json:"message"`
	}{
		Code: 20000,
		Data: struct {
			Value interface{} `json:"value"`
		}{
			Value: coverage,
		},
		Message: "操作成功",
	}

	c.JSON(http.StatusOK, res)
}

/* 实例今日新增、变更统计 */
func CountOfInstanceChange(c *gin.Context) {
	var rows []struct {
		Operate string `json:"operate"`
		Count   int    `json:"count"`
	}
	var sql = fmt.Sprintf(`select operate,count(*) from cmdb_histories where table_name = 'cmdb_instances' 
		and operated_at > '%s 00:00:00' group by operate`, time.Now().Format("2006-01-02"))
	if err := orm.DB.Raw(sql).Scan(&rows).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	data := map[string]int{
		"new":    0, // create
		"change": 0, // update + delete
	}
	for _, row := range rows {
		switch row.Operate {
		case "INSERT":
			data["new"] += row.Count
		case "UPDATE", "DELETE":
			data["change"] += row.Count
		}
	}

	var res = struct {
		Code    int         `json:"code"`
		Data    interface{} `json:"data"`
		Message string      `json:"message"`
	}{
		Code:    20000,
		Data:    data,
		Message: "操作成功",
	}

	c.JSON(http.StatusOK, res)
}

/* 生产环境、测试环境服务器数量统计 */
func CountServerOfEnv(c *gin.Context) {
	var rows []struct {
		Env   string `json:"env"`
		Count int    `json:"count"`
	}
	var sql = `select env, sum(count) count from (
			select
				case when c.env like '%生产%' then 'product' else 'test' end as env, count(*) as count
			from
				cmdb_net_ip_usages u, cmdb_instances i, cmdb_net_ips ip, cmdb_net_subnets s, cmdb_net_cidrs c
			where
				u.ip_id = ip.id and u.instance_id = i.id and i.model_id in (84, 24, 25) and ip.subnet_id = s.id and s.cidr_id = c.id
			group by env
		) t group by env`
	if err := orm.DB.Raw(sql).Scan(&rows).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	data := map[string]int{
		"product": 0, // 生产环境
		"test":    0, // 测试环境：除生产环境外所有环境，如开发、测试、预发等
	}
	for _, row := range rows {
		data[row.Env] = row.Count
	}

	var res = struct {
		Code    int         `json:"code"`
		Data    interface{} `json:"data"`
		Message string      `json:"message"`
	}{
		Code:    20000,
		Data:    data,
		Message: "操作成功",
	}

	c.JSON(http.StatusOK, res)
}

/* 业务应用数量统计 */
func CountAppInfo(c *gin.Context) {
	var cnt int
	if err := orm.DB.Model(&resource.Instance{}).Where(&resource.Instance{ModelId: 48}).Count(&cnt).Error; err != nil {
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
			Value interface{} `json:"value"`
		}{
			Value: cnt,
		},
		Message: "操作成功",
	}

	c.JSON(http.StatusOK, res)
}

/* 应用集群数量统计 */
func CountAppCluster(c *gin.Context) {
	var cnt int
	if err := orm.DB.Model(&resource.Instance{}).Where(&resource.Instance{ModelId: 77}).Count(&cnt).Error; err != nil {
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
			Value interface{} `json:"value"`
		}{
			Value: cnt,
		},
		Message: "操作成功",
	}

	c.JSON(http.StatusOK, res)
}

/* 部门服务器使用排行Top5 */
func TopNofOrgServer(c *gin.Context) {
	var rows []struct {
		ID    int    `json:"id"`
		Name  string `json:"name"`
		Count int    `json:"count"`
	}
	var sql = `select 
			i.id,i.meta->>'key_1622439327775' as name,count(*) as count 
		from 
			cmdb_instance_relations r1, cmdb_instance_relations r2, cmdb_instance_relations r3, cmdb_instance_relations r4, cmdb_instances i
		where
			r1.relation = 35 and r2.relation = 36 and r3.relation = 37 and r4.relation in (44,45,46) and 
			r1.target = r2.source and  r2.target = r3.source and r3.target = r4.source and r1.source = i.id
		group by i.id, name order by count desc limit 5`
	if err := orm.DB.Raw(sql).Scan(&rows).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	var res = struct {
		Code    int         `json:"code"`
		Data    interface{} `json:"data"`
		Message string      `json:"message"`
	}{
		Code:    20000,
		Data:    rows,
		Message: "操作成功",
	}

	c.JSON(http.StatusOK, res)
}

/* 部门所属业务应用数量Top5 */
func TopNofOrgApp(c *gin.Context) {
	var rows []struct {
		Name  string `json:"name"`
		Count int    `json:"count"`
	}
	var sql = `select 
			i.meta->>'key_1622439327775' as name,count(distinct r2.target) as count 
		from 
			cmdb_instance_relations r1, cmdb_instance_relations r2, cmdb_instances i
		where 
			r1.relation = 35 and r2.relation = 36 and r1.target = r2.source and r1.source = i.id
		group by name order by count desc limit 5`
	if err := orm.DB.Raw(sql).Scan(&rows).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	var res = struct {
		Code    int         `json:"code"`
		Data    interface{} `json:"data"`
		Message string      `json:"message"`
	}{
		Code:    20000,
		Data:    rows,
		Message: "操作成功",
	}

	c.JSON(http.StatusOK, res)
}

/* 资源模型已建立的关联关系数量 */
func CountOfModelRelated(c *gin.Context) {
	var cnt int
	var sql = `select source as id from cmdb_model_relations
		union
		select target as id from cmdb_model_relations`
	if err := orm.DB.Raw(sql).Count(&cnt).Error; err != nil {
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
			Value int `json:"value"`
		}{
			Value: cnt,
		},
		Message: "操作成功",
	}

	c.JSON(http.StatusOK, res)
}

/* 资源模型已建立关联关系比例 */
func RateOfModelRelated(c *gin.Context) {
	var related int
	var sql = `select source as id from cmdb_model_relations
		union
		select target as id from cmdb_model_relations`
	if err := orm.DB.Raw(sql).Count(&related).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	var total int
	if err := orm.DB.Model(&resource.Model{}).Count(&total).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	rate := int(math.Floor(float64(related)/float64(total)*100 + 0.5))

	var res = struct {
		Code    int         `json:"code"`
		Data    interface{} `json:"data"`
		Message string      `json:"message"`
	}{
		Code: 20000,
		Data: struct {
			Value int `json:"value"`
		}{
			Value: rate,
		},
		Message: "操作成功",
	}

	c.JSON(http.StatusOK, res)
}
