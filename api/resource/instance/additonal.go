package instance

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"Micro/plugin/errno"
	"Micro/v"
	"cmdb/model/resource"
	"cmdb/orm"

	"github.com/gin-gonic/gin"
)

/*
	获取用户所能发布的应用列表

	业务域模型ID：2
	负责人：key_1647844100604
	业务应用模型ID：3
	业务域与业务应用关联关系ID：1
	开发负责人：key_1626769046019
	开发人员：key_1626769250748
	运维OPS：拥有全部权限（角色名称：ops）
*/
func GetDeploymentAppsByUser(c *gin.Context) {
	/* user := c.Query("user")
	if user == "" {
		errno.Abort(v.ErrBind, errors.New("参数user不能为空"), c)
		return
	} */

	user := fmt.Sprintf("%s(%s)", c.GetString("username"), c.GetString("nickname"))

	var where string
	ops := map[string]bool{
		"zhaozhouxing(赵周行)": true,
		"yinjunbao(殷俊堡)":    true,
		"xiangjing(向靖)":     true,
	}
	// 判断是否为运维OPS
	if _, ok := ops[user]; ok {
		where = "model_id = 3"
	} else {
		// 判断用户是否为业务域负责人
		var ril []resource.Instance
		if err := orm.DB.Where("model_id = 2 and meta->>'key_1647844100604' = ?", user).Find(&ril).Error; err != nil {
			errno.Abort(v.ErrDatabase, errors.New(fmt.Sprintf("获取用户%s负责的业务域列表失败：%s", user, err.Error())), c)
			return
		}

		var wheres []string
		wheres = append(wheres, fmt.Sprintf(`((meta->>'key_1626769046019')::jsonb @> '["%s"]' 
			OR (meta->>'key_1626769250748')::jsonb @> '["%s"]')`, user, user))
		if len(ril) > 0 {
			// 业务域负责人拥有域下所有业务应用的权限
			var domainIds []string
			for _, ri := range ril {
				domainIds = append(domainIds, strconv.Itoa(ri.ID))
			}
			wheres = append(wheres, fmt.Sprintf(`id IN (select target from cmdb_instance_relations 
				where relation = 1 and source in (%s))`, strings.Join(domainIds, ",")))
		}
		where = fmt.Sprintf("model_id = 3 and (%s)", strings.Join(wheres, " OR "))
	}

	var ml []*resource.Instance
	if err := orm.DB.Where(where).Order("meta->>'key_1597717353086'").Find(&ml).Error; err != nil {
		errno.Abort(v.ErrDatabase, errors.New(fmt.Sprintf("获取%s所能发布的应用列表失败：%s", user, err.Error())), c)
		return
	}

	// 获取应用对应的业务域负责人
	var ids []int
	for _, m := range ml {
		ids = append(ids, m.ID)
	}
	var rows []struct {
		ID     int    `json:"id"`
		Leader string `json:"leader"`
	}
	var sql = `select i2.id,i1.meta->>'key_1647844100604' as leader
		from cmdb_instances i1,cmdb_instance_relations ir,cmdb_instances i2
		where i1.id = ir.source and ir.target = i2.id and relation = 1 and i2.id in (?)`
	if err := orm.DB.Raw(sql, ids).Scan(&rows).Error; err != nil {
		errno.Abort(v.ErrDatabase, errors.New(fmt.Sprintf("获取应用列表对应的业务域负责人信息失败：%s", err.Error())), c)
		return
	}
	var leaderMap = make(map[int]string)
	for _, row := range rows {
		leaderMap[row.ID] = row.Leader
	}
	for _, m := range ml {
		m.Additional = map[string]interface{}{"leader": leaderMap[m.ID]}
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 20000,
		"data": map[string]interface{}{
			"items": ml,
		},
		"message": "OK",
	})
}
