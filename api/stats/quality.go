package stats

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"Micro/plugin/errno"
	"Micro/v"
	"cmdb/orm"

	"github.com/gin-gonic/gin"
)

/* 数据质量统计 */

// 趋势统计
func StatQualityTrend(c *gin.Context) {
	typ := c.DefaultQuery("type", "")
	if typ == "" {
		errno.Abort(v.ErrBind, errors.New("请求参数type不能为空"), c)
		return
	}

	var sql string
	switch typ {
	case "quality":
		sql = `select to_char(qr.date, 'YYYY-MM-DD') as day, m.id, m.name, count(distinct qr.instance_id) 
			from cmdb_quality_results qr, cmdb_models m 
			where qr.model_id = m.id and qr.date in (?) group by day, m.id order by day`
	case "mediate":
		sql = `select to_char(ch.compared_date, 'YYYY-MM-DD') as day, m.id, m.name, ch.t as count 
			from cmdb_compare_histories ch, cmdb_models m 
			where ch.model_id = m.id and to_char(ch.compared_date, 'YYYY-MM-DD') in (?) order by day`
	default:
		errno.Abort(v.ErrBind, errors.New("请求参数type只能为integrity或mediate"), c)
		return
	}

	var dates []string
	for i := 6; i >= 0; i-- {
		interval, _ := time.ParseDuration(fmt.Sprintf("-%dh", i*24))
		dates = append(dates, time.Now().Add(interval).Format("2006-01-02"))
	}

	var rows []struct {
		Day   string `json:"day"`
		ID    int    `json:"id"`
		Name  string `json:"name"`
		Count int    `json:"count"`
	}
	if err := orm.DB.Raw(sql, dates).Scan(&rows).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	type name struct {
		ID   int    `json:"id"`
		Name string `json:"name"`
	}
	var names = make([]name, 0)
	var exist = make(map[string]bool)
	for _, row := range rows {
		if _, ok := exist[row.Name]; !ok {
			names = append(names, name{
				ID:   row.ID,
				Name: row.Name,
			})
			exist[row.Name] = true
		}
	}

	var data = make(map[string][]int)
	for _, m := range names {
		for _, date := range dates {
			cnt := 0
			for _, row := range rows {
				if row.Day == date && row.Name == m.Name {
					cnt = row.Count
				}
			}
			data[m.Name] = append(data[m.Name], cnt)
		}
	}

	var res = struct {
		Code    int         `json:"code"`
		Data    interface{} `json:"data"`
		Message string      `json:"message"`
	}{
		Code: 20000,
		Data: map[string]interface{}{
			"date":  dates,
			"model": names,
			"data":  data,
		},
		Message: "OK",
	}

	c.JSON(http.StatusOK, res)
}

// 问题数量统计：基于质量规则、资源分类、资源模型
func StatQualityCount(c *gin.Context) {
	by := c.DefaultQuery("by", "")
	if by == "" {
		errno.Abort(v.ErrBind, errors.New("请求参数by不能为空"), c)
		return
	}
	classId, err := strconv.Atoi(c.DefaultQuery("class_id", "0"))
	if err != nil {
		errno.Abort(v.ErrBind, errors.New("请求参数class_id格式错误："+err.Error()), c)
		return
	}
	modelId, err := strconv.Atoi(c.DefaultQuery("model_id", "0"))
	if err != nil {
		errno.Abort(v.ErrBind, errors.New("请求参数model_id格式错误："+err.Error()), c)
		return
	}

	var where string
	var sql string
	switch by {
	case "class":
		sql = `select p.id,p.name,count(distinct qr.instance_id) as value from cmdb_models p,cmdb_models m,cmdb_quality_results qr 
			where p.id = m.parent_id and m.id = qr.model_id and qr.date = CURRENT_DATE group by p.id,p.name order by value desc`

	case "model":
		if classId > 0 {
			where += fmt.Sprintf(" and m.parent_id = %d", classId)
		}
		sql = fmt.Sprintf(`select m.id,m.name,count(distinct qr.instance_id) as value from cmdb_models m,cmdb_quality_results qr 
			where m.id = qr.model_id and qr.date = CURRENT_DATE %s group by m.id,m.name order by value desc`, where)

	case "rule":
		if classId > 0 {
			where += fmt.Sprintf(" and m.parent_id = %d", classId)
		}
		if modelId > 0 {
			where += fmt.Sprintf(" and m.id = %d", modelId)
		}
		if where == "" {
			sql = `select rule as name,count(distinct instance_id) as value from cmdb_quality_results 
				where date = CURRENT_DATE group by rule order by value desc`
		} else {
			sql = fmt.Sprintf(`select qr.rule as name,count(distinct qr.instance_id) as value from cmdb_models m,cmdb_quality_results qr
				where m.id = qr.model_id and qr.date = CURRENT_DATE %s group by rule order by value desc`, where)
		}

	default:
		errno.Abort(v.ErrBind, errors.New("请求参数by只能为class、model或rule"), c)
		return
	}

	var rows []struct {
		ID    int    `json:"id"`
		Name  string `json:"name"`
		Value int    `json:"value"`
	}
	if err := orm.DB.Raw(sql).Scan(&rows).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	var total int
	for _, row := range rows {
		total += row.Value
	}

	var res = struct {
		Code    int         `json:"code"`
		Data    interface{} `json:"data"`
		Message string      `json:"message"`
	}{
		Code: 20000,
		Data: map[string]interface{}{
			"items": rows,
			"total": total,
		},
		Message: "OK",
	}

	c.JSON(http.StatusOK, res)
}
