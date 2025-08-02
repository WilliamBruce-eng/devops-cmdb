package stats

import (
	"errors"
	"fmt"
	"math/rand"
	"net/http"
	"strconv"
	"strings"
	"time"

	"Micro/plugin/errno"
	"Micro/v"
	"cmdb/orm"

	"github.com/gin-gonic/gin"
)

/* 资源利用率统计 */
func ResourceUtilization(c *gin.Context) {
	nodeId, err := strconv.Atoi(c.DefaultQuery("node_id", "0"))
	if nodeId == 0 {
		errno.Abort(v.ErrBind, errors.New("node_id不能为空或0"), c)
		return
	}
	if err != nil {
		errno.Abort(v.ErrBind, errors.New("node_id参数错误"), c)
		return
	}
	modelId, err := strconv.Atoi(c.DefaultQuery("model_id", "0"))
	if modelId == 0 {
		errno.Abort(v.ErrBind, errors.New("model_id不能为空或0"), c)
		return
	}
	if err != nil {
		errno.Abort(v.ErrBind, errors.New("model_id参数错误"), c)
		return
	}

	type node struct {
		InstanceId string `json:"instance_id"`
	}

	// 获取node节点对应的instance id
	var sql = `with recursive r as (
		select id,instance_id,parent_id,type from cmdb_services where id = ?
		union 
		select k.id,k.instance_id,k.parent_id,k.type 
			from cmdb_services k inner join r on r.id = k.parent_id
	) select r.id,r.instance_id,r.parent_id,r.type from r where r.type = 'leaf'`
	var nl []node
	if err := orm.DB.Raw(sql, nodeId).Scan(&nl).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	type data struct {
		Label  string    `json:"label"`
		Path   string    `json:"path"`
		Server int       `json:"server"`
		Cpu    []float64 `json:"cpu"`
		Mem    []float64 `json:"mem"`
		IO     []float64 `json:"io"`
		CpuMom float64   `json:"cpu_mom"`
		MemMom float64   `json:"mem_mom"`
		IoMom  float64   `json:"io_mom"`
		Alert  []int     `json:"alert"`
	}

	var dl []*data

	if len(nl) > 0 {
		rids := make([]string, 0)
		for _, n := range nl {
			rids = append(rids, n.InstanceId)
		}
		ridstr := strings.Join(rids, ",")

		type instance struct {
			CategoryId string `json:"model_id"`
		}

		// 获取instance对应的model id
		var rl []instance
		sql = fmt.Sprintf("select distinct model_id from cmdb_instances where id in (%s)", ridstr)
		if err := orm.DB.Raw(sql).Scan(&rl).Error; err != nil {
			errno.Abort(v.ErrDatabase, err, c)
			return
		}
		if len(rl) > 0 {
			cids := make([]string, 0)
			for _, r := range rl {
				cids = append(cids, r.CategoryId)
			}
			cidstr := strings.Join(cids, ",")

			// 获取集群名称、对应的应用路径以及资源数量
			sql = fmt.Sprintf(`select label,path,count(rrid) as server from (
				with recursive r as (
					select id,instance_id,parent_id,cast(label as varchar(100)) as path,label,type from cmdb_services where id = %d
					union 
					select k.id,k.instance_id,k.parent_id,cast(r.path||'.'||k.label as varchar(100)) as path,k.label,k.type 
						from cmdb_services k inner join r on r.id = k.parent_id
				) select r.id,r.instance_id,r.parent_id,r.path,r.label,r.type,rr.id as rrid from r 
				left join cmdb_instance_relations rr on rr.relation in (
					select id from cmdb_model_relations where (source in (%s) and target = %d) or (source = %d and target in (%s))
				) and (r.instance_id = rr.source or r.instance_id = rr.target)
				where r.type = 'leaf'
			) t group by label,path order by path`, nodeId, cidstr, modelId, modelId, cidstr)
			if err := orm.DB.Raw(sql).Scan(&dl).Error; err != nil {
				errno.Abort(v.ErrDatabase, err, c)
				return
			}

			for _, d := range dl {
				// 处理path（去掉末尾的".label"）
				d.Path = strings.TrimSuffix(d.Path, "."+d.Label)
				if d.Server > 0 {
					// 获取最近一个月CPU使用率
					d.Cpu = getCpu()
					// 获取最近一个月内存使用率
					d.Mem = getMem()
					// 获取最近一个月磁盘I/O使用率
					d.IO = getIO()
					// 月环比
					d.CpuMom = calcMom(d.Cpu)
					d.MemMom = calcMom(d.Mem)
					d.IoMom = calcMom(d.IO)
					// 告警
					d.Alert = getAlert()
				} else {
					d.Cpu = make([]float64, 0)
					d.Mem = make([]float64, 0)
					d.IO = make([]float64, 0)
					d.Alert = []int{0, 0, 0, 0}
				}
			}
		}
	}

	var res = struct {
		Code    int         `json:"code"`
		Data    interface{} `json:"data"`
		Message string      `json:"message"`
	}{
		Code:    20000,
		Data:    dl,
		Message: "OK",
	}

	c.JSON(http.StatusOK, res)
}

func getCpu() []float64 {
	var cpu = genRandFloat(30)

	return cpu
}

func getMem() []float64 {
	var mem = genRandFloat(30)

	return mem
}

func getIO() []float64 {
	var io = genRandFloat(30)

	return io
}

func getAlert() []int {
	var alert = rand.Perm(4)

	return alert
}

func calcMom(nums []float64) float64 {
	if nums[0] == 0 {
		return 0
	}
	// 最大索引值
	var lastIdx = len(nums) - 1
	var mom = (nums[lastIdx] - nums[0]) / nums[0] * 100
	value, _ := strconv.ParseFloat(fmt.Sprintf("%.0f", mom), 64)

	return value
}

func genRandFloat(n int) []float64 {
	rand.Seed(int64(time.Now().Nanosecond()))

	var nums = make([]float64, 0)
	for i := 0; i < n; i++ {
		num, _ := strconv.ParseFloat(fmt.Sprintf("%.2f", 100*rand.Float64()), 64)
		nums = append(nums, num)
	}

	return nums
}
