package resource

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"Micro/plugin/errno"
	"Micro/v"
	"cmdb/model/resource"
	"cmdb/orm"

	"github.com/gin-gonic/gin"
	"github.com/lib/pq"
)

var (
	StepX = float64(200)
	StepY = float64(120)
)

/*
	获取资源模型拓扑
*/
func GetModelTopo(c *gin.Context) {
	// echarts categories配置
	type category struct {
		ID   int    `json:"id"`
		Name string `json:"name"`
		Icon string `json:"icon"`
	}
	var categories []*category
	sql := "select id,name,icon from cmdb_models where parent_id = -1 order by sort"
	if err := orm.DB.Raw(sql).Scan(&categories).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	var links = make([]link, 0)
	sql = `select source,target,mapping
		from cmdb_model_relations r,cmdb_models c1,cmdb_models c2 
		where r.source = c1.id and r.target = c2.id order by c1.parent_id desc`
	if err := orm.DB.Raw(sql).Scan(&links).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	// echarts nodes配置
	type node struct {
		ID           string `json:"id"`
		Name         string `json:"name"`          // model name
		Category     int    `json:"category"`      // echarts分组id
		CategoryName string `json:"category_name"` // echarts分组名称
		Icon         string `json:"icon"`          // 图标
	}

	var tempNodes []resource.Model
	if err := orm.DB.Select("id,parent_id,name,icon").Where("parent_id > 0").Order("sort").Find(&tempNodes).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	// echarts cateogries
	var ctgIndex = make(map[int]int)
	var ctgName = make(map[int]string)
	for index, ctg := range categories {
		ctgIndex[ctg.ID] = index
		ctgName[ctg.ID] = ctg.Name
	}

	var nodes = make([]node, 0)
	for _, item := range tempNodes {
		id := strconv.Itoa(item.ID)
		nodes = append(nodes, node{
			ID:           id,
			Name:         item.Name,
			Category:     ctgIndex[item.ParentId],
			CategoryName: ctgName[item.ParentId],
			Icon:         item.Icon,
		})
	}

	var res = struct {
		Code    int         `json:"code"`
		Data    interface{} `json:"data"`
		Message string      `json:"message"`
	}{
		Code: 20000,
		Data: struct {
			Links      []link      `json:"links"`
			Nodes      []node      `json:"nodes"`
			Categories []*category `json:"categories"`
		}{
			Links:      links,
			Nodes:      nodes,
			Categories: categories,
		},
		Message: "OK",
	}

	c.JSON(http.StatusOK, res)
}

/*
	获取资源拓扑（递归所有相关资源的关联关系列表）
*/
type link struct {
	Source  string `json:"source"`
	Target  string `json:"target"`
	Mapping string `json:"mapping"`
}

func GetTopoByInstanceId(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}
	level, err := strconv.Atoi(c.DefaultQuery("level", "10"))
	if err != nil {
		errno.Abort(v.ErrBind, errors.New("level参数格式错误："+err.Error()), c)
		return
	}

	var ri resource.Instance
	if err := orm.DB.Where(&resource.Instance{ID: id}).First(&ri).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	var rm resource.Model
	if err := orm.DB.Where(&resource.Model{ID: ri.ModelId}).First(&rm).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	var rels []struct {
		Level   int           `json:"level"`   // 层级，-表示上级
		Source  int           `json:"source"`  // 源节点ID
		Target  int           `json:"target"`  // 目标节点ID
		Mapping int           `json:"mapping"` // 关联类别
		Msource int           `json:"msource"` // 源模型ID
		Mtarget int           `json:"mtarget"` // 目标模型ID
		Trace   pq.Int64Array `json:"trace"`   // 节点路径
		Mtrace  pq.Int64Array `json:"mtrace"`  // 模型路径
	}
	var sql = `with recursive 
		targetstream as
		(
				select 1 as lvl, r.source, r.target, m.mapping, m.source as msource, m.target as mtarget,
					array[]::int[] || r.source || r.target as trace, array[]::int[] || m.source || m.target as mtrace
						from cmdb_instance_relations r, cmdb_model_relations m
				where r.relation = m.id and r.source = ?
				union all
				select ts.lvl +1, r.source, r.target, m.mapping, m.source as msource, 
					m.target as mtarget, ts.trace || r.target, ts.mtrace || m.target
						from cmdb_instance_relations r, cmdb_model_relations m , targetstream ts 
				where r.relation = m.id and r.source = ts.target
						and not r.target = any(ts.trace)
						and ts.lvl < ?
		),
		sourcestream as
		(
				select 1 as lvl, r.source, r.target, m.mapping, m.source as msource, m.target as mtarget,
					array[]::int[] || r.source || r.target as trace, array[]::int[] || m.source || m.target as mtrace
						from cmdb_instance_relations r, cmdb_model_relations m
				where r.relation = m.id and r.target = ?
				union all
				select ss.lvl +1, r.source, r.target, m.mapping, m.source as msource, 
					m.target as mtarget, r.source || ss.trace, m.source || ss.mtrace
						from cmdb_instance_relations r, cmdb_model_relations m , sourcestream ss 
				where r.relation = m.id and r.target = ss.source
						and not r.source = any(ss.trace)
						and ss.lvl < ?
		)
		select -1 * ss.lvl as level , ss.* from sourcestream ss 
				union all
		select 1 * ts.lvl as level, ts.* from targetstream ts
		order by level, target, source`
	if err := orm.DB.Raw(sql, id, level, id, level).Scan(&rels).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	type category struct {
		ID   int    `json:"id"`
		Name string `json:"name"`
		Icon string `json:"icon"`
	}

	type node struct {
		ID           string  `json:"id"` // 需要设为string类型
		Category     int     `json:"category"`
		CategoryName string  `json:"category_name"`
		Name         string  `json:"name"`
		Icon         string  `json:"icon"`
		X            float64 `json:"x"`
		Y            float64 `json:"y"`
	}

	var links = make([]link, 0)
	var categories = make([]*category, 0)
	var nodes = make([]node, 0)
	var levelExists = make(map[int]bool)
	var levelNum float64     // level数
	var levelNodeMax float64 // level节点数最大值

	if len(rels) > 0 {
		// 有关联
		var idExists = make(map[int]bool)
		var midExists = make(map[int]bool)
		var ids []int
		var mids []int
		var nodeLevel = make(map[int]int)      // 节点所在level
		var nodeIndex = make(map[int]int)      // 节点在level中顺序
		var levelNodeCount = make(map[int]int) // level节点数
		nodeIndex[id] = 1                      // 当前节点所在level顺序为1
		levelNodeCount[0] = 1                  // 当前节点所在level为0，节点数为1

		for _, rel := range rels {
			if _, ok := idExists[rel.Source]; !ok {
				ids = append(ids, rel.Source)
				idExists[rel.Source] = true
			}
			if _, ok := idExists[rel.Target]; !ok {
				ids = append(ids, rel.Target)
				idExists[rel.Target] = true
			}
			if _, ok := midExists[rel.Msource]; !ok {
				mids = append(mids, rel.Msource)
				midExists[rel.Msource] = true
			}
			if _, ok := midExists[rel.Mtarget]; !ok {
				mids = append(mids, rel.Mtarget)
				midExists[rel.Mtarget] = true
			}

			links = append(links, link{
				Source:  strconv.Itoa(rel.Source),
				Target:  strconv.Itoa(rel.Target),
				Mapping: strconv.Itoa(rel.Mapping),
			})

			if rel.Level < 0 { // 上级
				if _, ok := nodeLevel[rel.Source]; !ok {
					levelNodeCount[rel.Level] += 1
					nodeLevel[rel.Source] = rel.Level
					nodeIndex[rel.Source] = levelNodeCount[rel.Level]
				}
			} else { // 下级
				levelNodeCount[rel.Level] += 1
				nodeLevel[rel.Target] = rel.Level
				nodeIndex[rel.Target] = levelNodeCount[rel.Level]
			}

			if _, ok := levelExists[rel.Level]; !ok {
				levelNum += 1
				levelExists[rel.Level] = true
			}
			if levelNodeCount[rel.Level] > int(levelNodeMax) {
				levelNodeMax = float64(levelNodeCount[rel.Level])
			}
		}

		// instance对应echarts nodes
		var insl []struct {
			ID           int             `json:"id"`
			CategoryId   int             `json:"category_id"`
			CategoryName string          `json:"category_name"`
			Meta         json.RawMessage `json:"meta"`
			Label        json.RawMessage `json:"label"`
		}
		var sql = `select i.id,i.meta,m.id as category_id,m.name as category_name,mc.label
			from cmdb_instances i,cmdb_models m,cmdb_model_configs mc 
			where i.model_id = m.id and m.id = mc.model_id and i.id in (?) and mc.release = true`
		if err := orm.DB.Raw(sql, ids).Scan(&insl).Error; err != nil {
			errno.Abort(v.ErrDatabase, err, c)
			return
		}

		// model对应echarts category
		sql = "select id,name,icon from cmdb_models where id in (?)"
		if err := orm.DB.Raw(sql, mids).Scan(&categories).Error; err != nil {
			errno.Abort(v.ErrDatabase, err, c)
			return
		}

		var ctgIndex = make(map[int]int)
		var ctgIcon = make(map[int]string)
		for index, ctg := range categories {
			ctgIndex[ctg.ID] = index
			ctgIcon[ctg.ID] = ctg.Icon
		}

		for _, ins := range insl {
			id := ins.ID
			name := resource.GetInstanceLabel(orm.DB, ins.CategoryId, id, ins.Label, ins.Meta)
			level := nodeLevel[id]
			index := float64(nodeIndex[id])
			count := float64(levelNodeCount[level])
			nodes = append(nodes, node{
				ID:           strconv.Itoa(id),
				Category:     ctgIndex[ins.CategoryId],
				CategoryName: ins.CategoryName,
				Name:         name,
				Icon:         ctgIcon[ins.CategoryId],
				X:            (index - (count-1)/2) * StepX,
				Y:            float64(level) * StepY,
			})
		}
	} else {
		name := resource.GetInstanceLabel(orm.DB, rm.ID, ri.ID, rm.Label, ri.Meta)
		categories = append(categories, &category{
			ID:   rm.ID,
			Name: rm.Name,
			Icon: rm.Icon,
		})
		nodes = append(nodes, node{
			ID:           strconv.Itoa(id),
			Category:     0,
			CategoryName: rm.Name,
			Name:         name,
			Icon:         rm.Icon,
			X:            0,
			Y:            700,
		})
	}

	var res = struct {
		Code    int         `json:"code"`
		Data    interface{} `json:"data"`
		Message string      `json:"message"`
	}{
		Code: 20000,
		Data: struct {
			Size       map[string]float64 `json:"size"`
			Links      []link             `json:"links"`
			Nodes      []node             `json:"nodes"`
			Categories []*category        `json:"categories"`
		}{
			Size: map[string]float64{
				"width":  (levelNodeMax - 1) * (StepX - 80),
				"height": (levelNum + 1) * StepY,
			},
			Links:      links,
			Nodes:      nodes,
			Categories: categories,
		},
		Message: "OK",
	}

	c.JSON(http.StatusOK, res)
}
