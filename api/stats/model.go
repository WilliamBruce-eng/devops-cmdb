package stats

import (
	"errors"
	"math"
	"net/http"
	"strconv"
	"time"

	"Micro/plugin/errno"
	"Micro/plugin/logger"
	"Micro/v"
	"cmdb/model/resource"
	"cmdb/orm"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

/*
数据完整性与调和统计
{
	"model": [{
		"id": 9,
		"name": "服务器"
	}, {
		"id": 12,
		"name": "虚拟机集群"
	}, {
		"id": 11,
		"name": "虚拟机"
	}, {
		"id": 10,
		"name": "物理机"
	}, {
		"id": 13,
		"name": "存储"
	}, {
		"id": 1,
		"name": "基础设施"
	}, {
		"id": 6,
		"name": "网络设备"
	}, {
		"id": 5,
		"name": "机柜"
	}, {
		"id": 2,
		"name": "机房"
	}, {
		"id": 4,
		"name": "专线"
	}, {
		"id": 3,
		"name": "宽带"
	}],
	"total": [0, 1, 0, 3, 0, 0, 0, 0, 3, 0, 3],
	"integrity": [0, 0, 0, 3, 0, 0, 0, 0, 0, 0, 0],
	"mediate": [0, 0, 0, 3, 0, 0, 0, 0, 0, 0, 0]
}
*/
func statByModel() (interface{}, error) {
	// 实例数
	var tl []struct {
		ID    int    `json:"id"`
		Name  string `json:"name"`
		Count int    `json:"count"`
	}
	var sql = `select m.id,m.name,count(i.id) from cmdb_models m 
		left join cmdb_instances i on m.id = i.model_id group by m.id order by m.sort`
	if err := orm.DB.Raw(sql).Scan(&tl).Error; err != nil {
		return nil, err
	}

	// 数据完整性
	var il []struct {
		Count int `json:"count"`
	}
	sql = `select count(distinct qr.instance_id) from cmdb_models m left join cmdb_quality_results qr 
		on m.id = qr.model_id where qr.date = CURRENT_DATE group by m.id order by m.sort`
	if err := orm.DB.Raw(sql).Scan(&il).Error; err != nil {
		return nil, err
	}

	// 数据调和
	var ml []struct {
		Count int `json:"count"`
	}
	sql = `select ch.t as count from cmdb_models m left join cmdb_compare_histories ch 
		on m.id = ch.model_id where ch.compared_date = CURRENT_DATE order by m.sort`
	if err := orm.DB.Raw(sql).Scan(&ml).Error; err != nil {
		return nil, err
	}

	var data struct {
		Model     []map[string]interface{} `json:"model"`
		Total     []int                    `json:"total"`
		Integrity []int                    `json:"integrity"`
		Mediate   []int                    `json:"mediate"`
	}
	for _, t := range tl {
		data.Model = append(data.Model, map[string]interface{}{
			"id":   t.ID,
			"name": t.Name,
		})
		data.Total = append(data.Total, t.Count)
	}
	for _, i := range il {
		data.Integrity = append(data.Integrity, i.Count)
	}
	for _, m := range ml {
		data.Mediate = append(data.Mediate, m.Count)
	}

	return data, nil
}

/*
资源模型实例数量统计
{
	1: {
		id: 1,
		name: '物理机',
		total: 100
	},
	2: {
		id: 2,
		name: '虚拟机',
		total: 200
	}
}
*/

/* Websocket */
var upGrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	// 允许跨域
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

type instanceCount struct {
	ID       int `json:"id"`
	ParentId int `json:"parent_id"`
	Count    int `json:"count"`
}

func GetInstanceCountByModelViaWS(c *gin.Context) {
	ws, err := upGrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}
	defer ws.Close()

	sql := `select m.id,m.parent_id,count(i.id) from cmdb_instances i, cmdb_models m 
		where i.model_id = m.id group by m.id`
	data, err := getCount(sql)
	if err != nil {
		logger.Error("获取实例统计出错：" + err.Error())
	} else {
		// 发送数据
		ws.WriteJSON(data)
	}

	timer := time.NewTimer(5 * time.Second)
	for {
		timer.Reset(5 * time.Second)
		select {
		case <-timer.C:
			data, err := getCount(sql)
			if err != nil {
				logger.Error("获取实例统计出错：" + err.Error())
			} else {
				// 发送数据
				ws.WriteJSON(data)
			}
		}
	}
}

func GetInstanceCountByModel(c *gin.Context) {
	var sql = `select m.id,m.parent_id,count(i.id) from cmdb_instances i, cmdb_models m 
		where i.model_id = m.id group by m.id`
	data, err := getCount(sql)
	if err != nil {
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
		Message: "OK",
	}

	c.JSON(http.StatusOK, res)
}

func getCount(sql string) (map[int]int, error) {
	var ml []instanceCount
	if err := orm.DB.Raw(sql).Scan(&ml).Error; err != nil {
		return nil, err
	}

	var data = make(map[int]int)
	for _, m := range ml {
		// 资源模型实例数
		data[m.ID] = m.Count
		// 资源分类实例数
		if _, ok := data[m.ParentId]; ok {
			data[m.ParentId] += m.Count
		} else {
			data[m.ParentId] = m.Count
		}
	}

	return data, nil
}

// 统计给定资源模型和各关联模型已关联的实例数量
func CountRelationInstances(c *gin.Context) {
	id, err := strconv.Atoi(c.DefaultQuery("model_id", ""))
	if err != nil {
		errno.Abort(v.ErrBind, errors.New("参数model_id不能为空"), c)
		return
	}

	// 获取当前模型实例数
	var cnt int
	if err := orm.DB.Model(&resource.Instance{}).Where(&resource.Instance{ModelId: id}).Count(&cnt).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	// 获取关联实例数量
	var rows []struct {
		Relation int    `json:"relation"` // 关联关系ID
		ID       int    `json:"id"`       // 关联模型ID
		Name     string `json:"name"`     // 关联模型名称
		Type     string `json:"type"`     // 关联关系方向：source,target
		Mapping  int    `json:"mapping"`  // 限制条件
		Count    int    `json:"count"`    // 关联实例数量
	}
	var sql = `select mr.id as relation,m.id,m.name,'source' as type,mr.mapping,count(distinct ir.source)
		from cmdb_model_relations mr left join cmdb_models m on mr.target = m.id
		left join cmdb_instance_relations ir on mr.id = ir.relation
		where mr.source = ? group by mr.id,m.id,m.name,mr.mapping
		union
		select mr.id as relation,m.id,m.name,'target' as type,mr.mapping,count(distinct ir.target)
		from cmdb_model_relations mr left join cmdb_models m on mr.source = m.id
		left join cmdb_instance_relations ir on mr.id = ir.relation
		where mr.target = ? group by mr.id,m.id,m.name,mr.mapping`
	if err := orm.DB.Raw(sql, id, id).Scan(&rows).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	type model struct {
		ID   int    `json:"id"`
		Name string `json:"name"`
	}

	var relations []int
	var models []model
	var mappings []int
	var values [][]int
	var percents []float64
	for index, row := range rows {
		relations = append(relations, row.Relation)
		models = append(models, model{
			ID:   row.ID,
			Name: row.Name,
		})
		if row.Type == "target" {
			row.Mapping = -row.Mapping
		}
		mappings = append(mappings, row.Mapping)
		values = append(values, []int{index, 0, cnt - row.Count}, []int{index, 1, row.Count})
		// 计算已建立的关联关系比率
		percent := 0.0
		if cnt > 0 {
			percent = float64(row.Count) / float64(cnt)
		}
		percents = append(percents, percent)
	}

	var res = struct {
		Code    int         `json:"code"`
		Data    interface{} `json:"data"`
		Message string      `json:"message"`
	}{
		Code: 20000,
		Data: struct {
			Total     int         `json:"total"`
			Percent   float64     `json:"percent"`
			Relations interface{} `json:"relations"`
			Models    interface{} `json:"models"`
			Mappings  interface{} `json:"mappings"`
			Values    interface{} `json:"values"`
		}{
			Total:     cnt,
			Percent:   average(percents),
			Relations: relations,
			Models:    models,
			Mappings:  mappings,
			Values:    values,
		},
		Message: "OK",
	}

	c.JSON(http.StatusOK, res)
}

// 获取数组平均值
func average(xs []float64) (avg float64) {
	sum := 0.0
	switch len(xs) {
	case 0:
		avg = 0
	default:
		for _, v := range xs {
			sum += v
		}
		avg = math.Floor(sum/float64(len(xs))*100 + 0.5) // 四舍五入
	}

	return
}
