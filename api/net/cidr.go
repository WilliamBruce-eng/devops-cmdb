package net

import (
	"errors"
	"fmt"
	"math"
	"net"
	"net/http"
	"strconv"

	"Micro/plugin/errno"
	"Micro/util/url"
	"Micro/v"
	"cmdb/model"
	"cmdb/model/resource"
	"cmdb/orm"

	"github.com/gin-gonic/gin"
	"github.com/lib/pq"
)

func CreateNetCidr(c *gin.Context) {
	var m model.NetCidr
	if err := c.Bind(&m); err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}
	if err := m.Validate(); err != nil {
		errno.Abort(v.ErrValidation, err, c)
		return
	}

	if _, _, err := net.ParseCIDR(m.Name); err != nil {
		errno.Abort(v.ErrValidation, errors.New(m.Name+"不是正确的CIDR"), c)
		return
	}

	// 开启事务
	tx := orm.DB.Begin()

	m.BaseModel.Bind(c, "c")
	if err := tx.Create(&m).Error; err != nil {
		tx.Rollback()
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	if m.SubnetData.Create {
		// 创建子网
		var n = model.NetSubnet{
			CidrId:   m.ID,
			Name:     m.SubnetData.Name,
			Vlan:     m.SubnetData.Vlan,
			Reserves: m.SubnetData.Reserves,
		}

		n.BaseModel.Bind(c, "c")
		if err := createSubnet(n); err != nil {
			tx.Rollback()
			errno.Abort(v.ErrDatabase, err, c)
			return
		}
	}

	tx.Commit()

	var res = struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	}{Code: 20000, Message: "OK"}

	c.JSON(http.StatusOK, res)
}

type treemap struct {
	Type     string     `json:"type"`
	Name     string     `json:"name"`
	Value    []float64  `json:"value"`
	Children []*treemap `json:"children"`
}

func GetNetCidrs(c *gin.Context) {
	p, err := url.GetParams(c)
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	var rows []*struct {
		ID         int           `json:"id"`
		Name       string        `json:"name"`
		Area       string        `json:"area"`
		Env        string        `json:"env"`
		Classify   string        `json:"classify"`
		ModelIds   pq.Int64Array `json:"model_ids"`
		ModelNames []string      `json:"model_names"`
		SubnetId   int           `json:"subnet_id"`
		SubnetName string        `json:"subnet_name"`
		SubnetVlan string        `json:"subnet_vlan"`
		Total      float64       `json:"total"`
		Reserves   float64       `json:"reserves"`
		Unused     float64       `json:"unused"`
		Used       float64       `json:"used"`
		Percent    float64       `json:"percent"`
	}

	var sql = `select id,name,area,env,classify,model_ids,
		subnet_id,subnet_name,subnet_vlan,total,reserves,free-reserves as unused,used,
		CASE WHEN total > 0 THEN used*100/(total-reserves) ELSE 0 END AS percent from (
			select c.id,c.name,c.area,c.env,c.classify,c.model_ids,
			s.id as subnet_id,s.name as subnet_name,s.vlan as subnet_vlan,
			COUNT(ip.id) AS total,
			SUM(CASE WHEN ip.reserve = true THEN 1 ELSE 0 END) AS reserves,
			SUM(CASE WHEN ip.state = 'unused' THEN 1 ELSE 0 END) AS free,
			SUM(CASE WHEN ip.state = 'used' THEN 1 ELSE 0 END) AS used
			from cmdb_net_cidrs c left join cmdb_net_subnets s on c.id = s.cidr_id
			left join cmdb_net_ips ip on s.id = ip.subnet_id
			group by c.id,c.name,c.area,c.env,c.classify,c.model_ids,s.id,s.name,s.vlan
		) t`

	if p.Order == "" {
		sql += " order by area,env,classify,name"
	} else {
		sql += " order by " + p.Order
	}

	if err := orm.DB.Raw(sql).Scan(&rows).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	nodes := make([]*treemap, 0)
	node := make(map[string]*treemap)
	if len(rows) > 0 {
		// 获取资源模型
		var ml []resource.Model
		if err := orm.DB.Model(&resource.Model{}).Find(&ml).Error; err != nil {
			errno.Abort(v.ErrDatabase, err, c)
			return
		}
		var idName = make(map[int64]string)
		for _, m := range ml {
			idName[int64(m.ID)] = m.Name
		}

		for _, row := range rows {
			for _, id := range row.ModelIds {
				row.ModelNames = append(row.ModelNames, idName[id])
			}

			// area
			L1 := row.Area
			if value, ok := node[L1]; ok {
				value.Value[0] += row.Total
				value.Value[1] += row.Reserves
				value.Value[2] += row.Unused
				value.Value[3] += row.Used
				value.Value[4] = math.Floor(value.Value[3]/(value.Value[0]-value.Value[1])*100 + 0.5)
			} else {
				node[L1] = &treemap{
					Type:  "所属区域",
					Name:  row.Area,
					Value: []float64{row.Total, row.Reserves, row.Unused, row.Used, row.Percent},
				}
				nodes = append(nodes, node[L1])
			}
			// env
			L2 := fmt.Sprintf("%s:%s", L1, row.Env)
			if value, ok := node[L2]; ok {
				value.Value[0] += row.Total
				value.Value[1] += row.Reserves
				value.Value[2] += row.Unused
				value.Value[3] += row.Used
				value.Value[4] = math.Floor(value.Value[3]/(value.Value[0]-value.Value[1])*100 + 0.5)
			} else {
				node[L2] = &treemap{
					Type:  "所属环境",
					Name:  row.Env,
					Value: []float64{row.Total, row.Reserves, row.Unused, row.Used, row.Percent},
				}
				node[L1].Children = append(node[L1].Children, node[L2])
			}
			// classify
			L3 := fmt.Sprintf("%s:%s", L2, row.Classify)
			if value, ok := node[L3]; ok {
				value.Value[0] += row.Total
				value.Value[1] += row.Reserves
				value.Value[2] += row.Unused
				value.Value[3] += row.Used
				value.Value[4] = math.Floor(value.Value[3]/(value.Value[0]-value.Value[1])*100 + 0.5)
			} else {
				node[L3] = &treemap{
					Type:  "业务类别",
					Name:  row.Classify,
					Value: []float64{row.Total, row.Reserves, row.Unused, row.Used, row.Percent},
				}
				node[L2].Children = append(node[L2].Children, node[L3])
			}
			// cidr
			L4 := fmt.Sprintf("%s:%s", L3, row.Name)
			if value, ok := node[L4]; ok {
				value.Value[0] += row.Total
				value.Value[1] += row.Reserves
				value.Value[2] += row.Unused
				value.Value[3] += row.Used
				value.Value[4] = math.Floor(value.Value[3]/(value.Value[0]-value.Value[1])*100 + 0.5)
			} else {
				node[L4] = &treemap{
					Type:  "网段",
					Name:  row.Name,
					Value: []float64{row.Total, row.Reserves, row.Unused, row.Used, row.Percent},
				}
				node[L3].Children = append(node[L3].Children, node[L4])
			}
			// subnet
			L5 := fmt.Sprintf("%s:%s", L4, row.SubnetName)
			if value, ok := node[L5]; ok {
				value.Value[0] += row.Total
				value.Value[1] += row.Reserves
				value.Value[2] += row.Unused
				value.Value[3] += row.Used
				value.Value[4] = math.Floor(value.Value[3]/(value.Value[0]-value.Value[1])*100 + 0.5)
			} else {
				node[L5] = &treemap{
					Type:  "子网",
					Name:  row.SubnetName,
					Value: []float64{row.Total, row.Reserves, row.Unused, row.Used, row.Percent},
				}
				node[L4].Children = append(node[L4].Children, node[L5])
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
			Items interface{} `json:"items"`
			Nodes interface{} `json:"nodes"`
		}{
			Items: rows,
			Nodes: nodes,
		},
		Message: "OK",
	}

	c.JSON(http.StatusOK, res)
}

func DeleteNetCidr(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	var m model.NetCidr
	if err := orm.DB.Where(&model.NetCidr{ID: id}).First(&m).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	// 判断网段中是否还有子网
	var cnt int
	if err := orm.DB.Model(&model.NetSubnet{}).Where(&model.NetSubnet{CidrId: id}).Count(&cnt).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	if cnt > 0 {
		errno.Abort(v.ErrDatabase, errors.New("该网段下还有子网，不能删除"), c)
		return
	}

	// 删除网段
	m.BaseModel.Bind(c, "d", m.ID, orm.DB.NewScope(m).TableName())
	if err := orm.DB.Delete(&m).Error; err != nil {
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

func UpdateNetCidr(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	var m model.NetCidr
	if err := orm.DB.Where(&model.NetCidr{ID: id}).First(&m).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}
	c.BindJSON(&m)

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
