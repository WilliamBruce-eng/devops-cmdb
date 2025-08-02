package tree

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"Micro/plugin/errno"
	"Micro/v"
	"cmdb/model/resource"
	"cmdb/orm"

	"github.com/gin-gonic/gin"
	"github.com/lib/pq"
)

type tree struct {
	RootId    int          `json:"rootId"`    // 根节点
	Lvls      []int        `json:"lvls"`      // 层级
	Rels      []rel        `json:"rels"`      // 关系
	Parents   map[int]int  `json:"parents"`   // 父节点
	Instances map[int]info `json:"instances"` // 实例信息
	Nodes     []node       `json:"nodes"`     // 树节点
}

type rel struct {
	Lvl    int           `json:"lvl"`    // 层级
	Trace  pq.Int64Array `json:"trace"`  // 实例id路径
	Mtrace pq.Int64Array `json:"mtrace"` // 模型id路径
}

type info struct {
	Name      string          `json:"name"`       // 资源实例名
	ModelId   int             `json:"model_id"`   // 资源模型ID
	ModelName string          `json:"model_name"` // 资源模型名称
	Icon      string          `json:"icon"`       // 图标
	Plugin    json.RawMessage `json:"plugin"`     // 插件
}

type node struct {
	PID       int64           `json:"pid"`
	ID        int             `json:"id"`
	Name      string          `json:"name"`
	ModelId   int             `json:"model_id"`
	ModelName string          `json:"model_name"`
	Icon      string          `json:"icon"`
	Plugin    json.RawMessage `json:"plugin"`
}

type label struct {
	Fields    []string `json:"fields"`
	Delimiter string   `json:"delimiter"`
}

func GetTree(c *gin.Context) {
	level := c.DefaultQuery("level", "")
	if level == "" {
		errno.Abort(v.ErrBind, errors.New("服务树层级(level)不能为空"), c)
		return
	}
	levels := strings.Split(level, ",")
	length := len(levels)
	if length < 2 {
		errno.Abort(v.ErrBind, errors.New("服务树层级(level)元素至少有两个及以上"), c)
		return
	}

	t := &tree{
		Parents: make(map[int]int),
	}
	for idx, lvl := range levels {
		id, _ := strconv.Atoi(lvl)
		t.Lvls = append(t.Lvls, id)
		if idx == 0 {
			t.Parents[id] = 0
		} else {
			t.Parents[id] = t.Lvls[idx-1]
		}
	}
	t.RootId = t.Lvls[0]

	start := time.Now()

	wg := sync.WaitGroup{}
	wg.Add(2)

	var errs []string

	// 步骤1：递归获取关联资源
	go func(t *tree) {
		var rows []struct {
			ID int `json:"id"`
		}
		var sql = `select distinct unnest(trace) as id from (with recursive 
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
					union all
			select ts.lvl, ts.trace from targetstream ts
			where trace @> array[?]::int[]
			) t`
		if err := orm.DB.Raw(sql, t.RootId, t.RootId, t.Lvls).Scan(&rows).Error; err != nil {
			errs = append(errs, err.Error())
		} else {
			var trace []int
			for _, row := range rows {
				trace = append(trace, row.ID)
			}
			sql = `with recursive 
				targetstream as
				(
						select 1 as lvl, r.source, r.target, array[]::int[] || r.source || r.target as trace, array[]::int[] || m.source || m.target as mtrace 
								from cmdb_instance_relations r, cmdb_model_relations m
						where r.relation = m.id and m.source = ?
						union all
						select ts.lvl +1, r.source, r.target, ts.trace || r.target, ts.mtrace || m.target
								from cmdb_instance_relations r, cmdb_model_relations m , targetstream ts 
						where r.relation = m.id and r.source = ts.target
								and not r.target = any(ts.trace)
								and m.target = any(array[?]::int[])
				),
				sourcestream as
				(
						select 1 as lvl, r.source, r.target, array[]::int[] || r.source || r.target as trace, array[]::int[] || m.source || m.target as mtrace 
								from cmdb_instance_relations r, cmdb_model_relations m
						where r.relation = m.id and m.target = ?
						union all
						select ss.lvl +1, r.source, r.target, r.source || ss.trace, m.source || ss.mtrace
								from cmdb_instance_relations r, cmdb_model_relations m , sourcestream ss 
						where r.relation = m.id and r.target = ss.source
								and not r.source = any(ss.trace)
								and m.source = any(array[?]::int[])
				)
				select -1, ss.lvl, ss.trace, ss.mtrace from sourcestream ss 
						union all
				select 1, ts.lvl, ts.trace, ts.mtrace from targetstream ts
				order by 1 desc, lvl`
			if err := orm.DB.Raw(sql, t.RootId, trace, t.RootId, trace).Scan(&t.Rels).Error; err != nil {
				errs = append(errs, err.Error())
			}
		}
		fmt.Println("步骤1：", time.Since(start))

		wg.Done()
	}(t)

	// 步骤2：获取服务树对应的所有实例信息
	go func(t *tree) {
		var ml []struct {
			ID        int             `json:"id"`
			ModelId   int             `json:"model_id"`
			ModelName string          `json:"model_name"`
			Meta      json.RawMessage `json:"meta"`
			Label     json.RawMessage `json:"label"`
			Icon      string          `json:"icon"`
			Plugin    json.RawMessage `json:"plugin"`
		}
		var sql = `select i.id,i.meta,m.id as model_id,m.name as model_name,mc.label,m.icon,m.plugin
			from cmdb_instances i,cmdb_models m,cmdb_model_configs mc 
			where i.model_id = m.id and m.id = mc.model_id and m.id in (?) and mc.release = true`
		if err := orm.DB.Raw(sql, t.Lvls).Scan(&ml).Error; err != nil {
			errs = append(errs, err.Error())
			wg.Done()
		}

		var insInfo = make(map[int]info)
		for _, m := range ml {
			// 获取实例名
			name := resource.GetInstanceLabel(orm.DB, m.ModelId, m.ID, m.Label, m.Meta)

			// 根节点
			if m.ModelId == t.RootId && t.RootId != 85 { // 85 部门
				t.Nodes = append(t.Nodes, node{
					PID:       0,
					ID:        m.ID,
					Name:      name,
					ModelId:   m.ModelId,
					ModelName: m.ModelName,
					Icon:      m.Icon,
					Plugin:    m.Plugin,
				})
			}

			insInfo[m.ID] = info{
				ModelId:   m.ModelId,
				ModelName: m.ModelName,
				Name:      name,
				Icon:      m.Icon,
				Plugin:    m.Plugin,
			}
		}
		t.Instances = insInfo
		fmt.Println("步骤2：", time.Since(start))

		wg.Done()
	}(t)

	wg.Wait()

	if len(errs) > 0 {
		errno.Abort(v.ErrDatabase, errors.New(strings.Join(errs, "\n")), c)
		return
	}

	// 步骤3：生成服务树
	t.build()
	fmt.Println("步骤3：", time.Since(start))

	var resData = struct {
		Code    int         `json:"code"`
		Data    interface{} `json:"data"`
		Message string      `json:"message"`
	}{
		Code: 20000,
		Data: struct {
			Items interface{} `json:"items"`
		}{
			Items: t.Nodes,
		},
		Message: "OK",
	}

	c.JSON(http.StatusOK, resData)
}

// 生成服务树
func (t *tree) build() {
	keyExists := make(map[string]bool)
	for _, rel := range t.Rels {
		for index, lvl := range t.Lvls {
			// 当根节点为部门时，特殊处理，只显示有关联关系的节点（rootId: 85）
			if index == 0 {
				if t.RootId == 85 {
					id := int(rel.Trace[0])
					key := fmt.Sprintf("0:%d", id)
					if _, ok := keyExists[key]; !ok {
						ins, _ := t.Instances[id]
						t.Nodes = append(t.Nodes, node{
							PID:       0,
							ID:        id,
							Name:      ins.Name,
							ModelId:   ins.ModelId,
							ModelName: ins.ModelName,
							Icon:      ins.Icon,
							Plugin:    ins.Plugin,
						})

						keyExists[key] = true
					}
				}
				continue
			}

			if index1 := indexOf(rel.Mtrace, lvl); index1 > -1 {
				// 获取lvl父节点
				pLvl := t.Parents[lvl]
				if index2 := indexOf(rel.Mtrace, pLvl); index2 > -1 {
					pid := rel.Trace[index2]
					id := int(rel.Trace[index1])
					key := fmt.Sprintf("%v:%d", pid, id)
					if _, ok := keyExists[key]; !ok {
						ins, _ := t.Instances[id]
						t.Nodes = append(t.Nodes, node{
							PID:       pid,
							ID:        id,
							Name:      ins.Name,
							ModelId:   ins.ModelId,
							ModelName: ins.ModelName,
							Icon:      ins.Icon,
							Plugin:    ins.Plugin,
						})

						keyExists[key] = true
					}
				}
			}
		}
	}
}

func indexOf(mtrace pq.Int64Array, id int) (index int) {
	index = -1
	for idx, mid := range mtrace {
		if int(mid) == id {
			index = idx
			break
		}
	}

	return
}
