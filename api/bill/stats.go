package bill

import (
	"errors"
	"fmt"
	"math"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"Micro/plugin/errno"
	"Micro/v"
	"cmdb/model"
	"cmdb/model/resource"
	"cmdb/orm"

	"github.com/gin-gonic/gin"
	"github.com/lib/pq"
)

func StatBillOfObject(c *gin.Context) {
	object := c.DefaultQuery("object", "")
	if object == "" {
		errno.Abort(v.ErrBind, errors.New("统计对象参数object不能为空"), c)
		return
	}
	// 筛选参数
	branch := c.DefaultQuery("branch", "")
	id := c.DefaultQuery("id", "")
	ids := c.DefaultQuery("ids", "")
	orgId, _ := strconv.Atoi(c.DefaultQuery("orgId", "0"))
	domainId, _ := strconv.Atoi(c.DefaultQuery("domainId", "0"))
	appId, _ := strconv.Atoi(c.DefaultQuery("appId", "0"))
	clusterId, _ := strconv.Atoi(c.DefaultQuery("clusterId", "0"))
	// 日期参数
	var year int
	var month int
	cycle := c.DefaultQuery("cycle", "")
	if cycle != "" {
		cycles := strings.Split(cycle, "-")
		year, _ = strconv.Atoi(cycles[0])
		if len(cycles) > 1 {
			month, _ = strconv.Atoi(cycles[1])
		}
	} else {
		year = time.Now().Year()
		month = int(time.Now().Month())
	}
	// 翻页参数

	switch object {
	case "tree":
		billOfTreeId(c, year, id)
	case "vendor":
		billOfVendor(c, year, month, branch)
	case "cloud":
		billOfCloud(c, year, month, branch, id)
	case "product":
		billOfProduct(c, year, month, branch, id)
	case "organization":
		billOfOrgDomainApp(c, year, 85, "org", ids, orgId, domainId)
	case "domain":
		billOfOrgDomainApp(c, year, 80, "domain", ids, orgId, domainId)
	case "app":
		billOfOrgDomainApp(c, year, 48, "app", ids, orgId, domainId)
	case "trend":
		billOfMonthTrend(c, year, month, ids, orgId, domainId, appId)
	case "organization-product":
		billOfOrgProduct(c, year, 85, id)
	case "app-cost":
		billOfAppCost(c, year, orgId, domainId, appId, clusterId)
	}

	return
}

// 通过费用树ID获取费用
func billOfTreeId(c *gin.Context, year int, id string) {
	var rows []struct {
		Name   string  `json:"name"`
		Year   int     `json:"year"`
		Month  int     `json:"month"`
		Amount float64 `json:"amount"`
	}
	var sql = `select t.name,p.year,p.month,p.amount from cmdb_bill_trees t,cmdb_bill_products p 
		where t.id = p.tree_id and t.parent_id = ? and year in (?,?)`
	if err := orm.DB.Raw(sql, id, year-1, year).Scan(&rows).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	data := make(map[string]float64)
	for _, row := range rows {
		// 每年费用总计
		data[fmt.Sprintf("%d:%d", row.Year, row.Year)] += row.Amount
		// 每月费用总计
		data[fmt.Sprintf("%d:%d:%d", row.Year, row.Year, row.Month)] += row.Amount
		// 产品每年费用总计
		data[fmt.Sprintf("%s:%d", row.Name, row.Year)] += row.Amount
		// 产品每月费用
		data[fmt.Sprintf("%s:%d:%d", row.Name, row.Year, row.Month)] = row.Amount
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

// 一级类目费用统计
func billOfVendor(c *gin.Context, year, month int, branch string) {
	var where string
	if branch != "" && branch != "集团" {
		where = fmt.Sprintf("and branch = '%s'", branch)
	}

	// 获取今年到当月为止账单汇总
	var summary struct {
		Last   float64 `json:"last"`   // 去年总计（元）
		This   float64 `json:"this"`   // 今年总计（元）
		Growth int     `json:"growth"` // 同比
	}
	var sql = fmt.Sprintf(`select
			round(sum(last)) as last,
			round(sum(this)) as this,
			case when sum(last) = 0 then 100 else round((sum(this) - sum(last)) / sum(last) * 100) end as growth
		from (
			select
				sum(case when year = %d then amount else 0 end) as last,
				sum(case when year = %d then amount else 0 end) as this
			from
				cmdb_bill_products
			where
				year in (%d, %d) and month <= %d %s
			group by year
		) t`, year-1, year, year-1, year, month, where)
	if err := orm.DB.Raw(sql).First(&summary).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	// 统计类目及产品维度年度性增长比率
	var rows []*struct {
		ID    int     `json:"id"`    // 费用树ID
		Name  string  `json:"name"`  // 类目
		Year  int     `json:"year"`  // 年
		Month int     `json:"month"` // 月
		Last  float64 `json:"last"`  // 去年总计
		This  float64 `json:"this"`  // 今年总计
	}
	sql = fmt.Sprintf(`(select
			t2.id, t2.name, p.year, p.month,
			sum(case when p.year = %d then p.amount else 0 end) as last,
			sum(case when p.year = %d then p.amount else 0 end) as this
		from
			cmdb_bill_products p, cmdb_bill_trees t1, cmdb_bill_trees t2
		where
			p.tree_id = t1.id and t1.parent_id = t2.id and t2.parent_id = -1 and p.year in (%d, %d) and p.month <= %d %s
		group by t2.id, t2.name, p.year, p.month
		order by t2.id, t2.name, p.year, p.month)
		UNION
		(select
			t3.id, t3.name, p.year, p.month,
			sum(case when p.year = %d then p.amount else 0 end) as last,
			sum(case when p.year = %d then p.amount else 0 end) as this
		from
			cmdb_bill_products p, cmdb_bill_trees t1, cmdb_bill_trees t2, cmdb_bill_trees t3
		where
			p.tree_id = t1.id and t1.parent_id = t2.id and t2.parent_id = t3.id and t3.parent_id = -1
			and p.year in (%d, %d) and p.month <= %d %s
		group by t3.id, t3.name, p.year, p.month
		order by t3.id, t3.name, p.year, p.month)`, year-1, year, year-1, year, month, where, year-1, year, year-1, year, month, where)
	if err := orm.DB.Raw(sql).Scan(&rows).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	// 处理每月费用
	vendors := make(map[string]int)
	vendorAmounts := make(map[string]float64)
	for _, row := range rows {
		vendors[row.Name] = row.ID
		key := fmt.Sprintf("%s:%d:%d", row.Name, row.Year, row.Month)
		if row.Year == year {
			vendorAmounts[key] = row.This
		} else {
			vendorAmounts[key] = row.Last
		}
	}

	type item struct {
		ID      int       `json:"id"`      // 费用树ID
		Name    string    `json:"name"`    // 类目
		Last    float64   `json:"last"`    // 去年总计
		This    float64   `json:"this"`    // 今年总计
		Growth  int       `json:"growth"`  // 同比
		Percent int       `json:"percent"` // 占比
		Amounts []float64 `json:"amounts"` // 今年每月费用
	}

	var items []*item
	for vendor, id := range vendors {
		data := &item{
			ID:   id,
			Name: vendor,
		}
		for i := 1; i <= 12; i++ {
			// 去年
			key1 := fmt.Sprintf("%s:%d:%d", vendor, year-1, i)
			if value, ok := vendorAmounts[key1]; ok {
				data.Last += value
			}
			// 今年
			key2 := fmt.Sprintf("%s:%d:%d", vendor, year, i)
			if value, ok := vendorAmounts[key2]; ok {
				data.This += value
				data.Amounts = append(data.Amounts, value)
			} else {
				data.Amounts = append(data.Amounts, 0)
			}
		}
		// 计算同比
		if data.Last == 0 {
			data.Growth = 100
		} else {
			data.Growth = int(math.Floor((data.This-data.Last)/data.Last*100 + 0.5))
		}
		// 计算占比
		data.Percent = int(math.Floor(data.This/summary.This*100 + 0.5))
		items = append(items, data)
	}

	var res = struct {
		Code    int         `json:"code"`
		Data    interface{} `json:"data"`
		Message string      `json:"message"`
	}{
		Code: 20000,
		Data: struct {
			Year    int         `json:"year"`
			Month   int         `json:"month"`
			Summary interface{} `json:"summary"`
			Items   interface{} `json:"items"`
		}{
			Year:    year,
			Month:   month,
			Summary: summary,
			Items:   items,
		},
		Message: "OK",
	}

	c.JSON(http.StatusOK, res)
}

// 公有云统计
func billOfCloud(c *gin.Context, year, month int, branch, id string) {
	var where string
	var wheres []string
	if branch != "" && branch != "集团" {
		wheres = append(wheres, fmt.Sprintf("p.branch = '%s'", branch))
	}
	if id != "" {
		wheres = append(wheres, fmt.Sprintf("t2.parent_id = %s", id))
	}
	if len(wheres) > 0 {
		where = "and " + strings.Join(wheres, " and ")
	}

	// 今年到当月为止账单总额
	var amount struct {
		Value float64 `json:"value"`
	}
	// 年度同比增长比率
	var rows []*struct {
		ID      int           `json:"id"`      // 云厂商ID
		Name    string        `json:"name"`    // 云厂商名称
		IDs     pq.Int64Array `json:"ids"`     // 云产品IDs（产品别名可能会相同）
		Last    float64       `json:"last"`    // 去年总计
		This    float64       `json:"this"`    // 今年总计
		Growth  int           `json:"growth"`  // 同比
		Percent float64       `json:"percent"` // 占比
	}

	type data struct {
		Year  int         `json:"year"`
		Month int         `json:"month"`
		Items interface{} `json:"items"`
	}
	var res = struct {
		Code    int    `json:"code"`
		Data    data   `json:"data"`
		Message string `json:"message"`
	}{
		Code: 20000,
		Data: data{
			Year:  year,
			Month: month,
			Items: rows,
		},
		Message: "OK",
	}

	var sql = fmt.Sprintf(`select sum(amount) as value 
		from cmdb_bill_products p, cmdb_bill_trees t1, cmdb_bill_trees t2
		where p.tree_id = t1.id and t1.parent_id = t2.id and year = %d and month <= %d %s
		group by year`, year, month, where)
	if err := orm.DB.Raw(sql).First(&amount).Error; err != nil {
		if err.Error() == "record not found" {
			c.JSON(http.StatusOK, res)
			return
		}
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	// 统计以厂商及产品维度统计年度性增长比率
	sql = fmt.Sprintf(`select
			id, label as name, ids, round(last) as last, round(this) as this, 
			case
				when last = 0 and this = 0 then 0 
				when last = 0 then 100 
				else round((this - last) / last * 100)
			end as growth,
			round(this / %f * 100, 2) as percent
		from (
			select 
				t2.id, case when t2.alias = '' then t2.name else t2.alias end as label,
				array_agg(distinct t1.id) as ids,
				sum(case when year = %d then amount else 0 end) as last,
				sum(case when year = %d then amount else 0 end) as this
			from 
				cmdb_bill_products p, cmdb_bill_trees t1, cmdb_bill_trees t2
			where
				p.tree_id = t1.id and t1.parent_id = t2.id and year in (%d, %d) and month <= %d %s
			group by t2.id, label
			order by this desc
		) t`, amount.Value, year-1, year, year-1, year, month, where)
	if err := orm.DB.Raw(sql).Scan(&rows).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	res.Data.Items = rows

	c.JSON(http.StatusOK, res)
}

// 产品统计
func billOfProduct(c *gin.Context, year, month int, branch, id string) {
	var where string
	var wheres []string
	if branch != "" && branch != "集团" {
		wheres = append(wheres, fmt.Sprintf("p.branch = '%s'", branch))
	}
	if id != "" {
		wheres = append(wheres, fmt.Sprintf("t1.parent_id = %s", id))
	}
	if len(wheres) > 0 {
		where = "and " + strings.Join(wheres, " and ")
	}

	// 今年到当月为止账单总额
	var amount struct {
		Value float64 `json:"value"`
	}
	// 年度同比增长比率
	var rows []*struct {
		Name    string        `json:"name"`    // 产品名称（别名）
		IDs     pq.Int64Array `json:"ids"`     // 产品IDs（产品别名可能会相同）
		Last    float64       `json:"last"`    // 去年总计
		This    float64       `json:"this"`    // 今年总计
		Growth  int           `json:"growth"`  // 同比
		Percent float64       `json:"percent"` // 占比
	}

	type data struct {
		Year  int         `json:"year"`
		Month int         `json:"month"`
		Items interface{} `json:"items"`
	}
	var res = struct {
		Code    int    `json:"code"`
		Data    data   `json:"data"`
		Message string `json:"message"`
	}{
		Code: 20000,
		Data: data{
			Year:  year,
			Month: month,
			Items: rows,
		},
		Message: "OK",
	}

	var sql = fmt.Sprintf(`(select sum(amount) as value 
		from cmdb_bill_products p, cmdb_bill_trees t1
		where p.tree_id = t1.id and year = %d and month <= %d %s
		group by year)
		UNION
		(select sum(amount) as value 
		from cmdb_bill_products p, cmdb_bill_trees t1, cmdb_bill_trees t2
		where p.tree_id = t2.id and t2.parent_id = t1.id and year = %d and month <= %d %s
		group by year)`, year, month, where, year, month, where)
	if err := orm.DB.Raw(sql).First(&amount).Error; err != nil {
		if err.Error() == "record not found" {
			c.JSON(http.StatusOK, res)
			return
		}
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	// 统计以厂商及产品维度统计年度性增长比率
	sql = fmt.Sprintf(`select
			label as name, ids, round(last) as last, round(this) as this, 
			case
				when last = 0 and this = 0 then 0 
				when last = 0 then 100 
				else round((this - last) / last * 100)
			end as growth,
			round(this / %f * 100, 2) as percent
		from (
			(select 
				case when t1.alias = '' then t1.name else t1.alias end as label,
				array_agg(distinct t1.id) as ids,
				sum(case when year = %d then amount else 0 end) as last,
				sum(case when year = %d then amount else 0 end) as this
			from 
				cmdb_bill_products p, cmdb_bill_trees t1
			where
				p.tree_id = t1.id and year in (%d, %d) and month <= %d %s
			group by label)
			UNION 
			(select 
				case when t2.alias = '' then t2.name else t2.alias end as label,
				array_agg(distinct t2.id) as ids,
				sum(case when year = %d then amount else 0 end) as last,
				sum(case when year = %d then amount else 0 end) as this
			from 
				cmdb_bill_products p, cmdb_bill_trees t1, cmdb_bill_trees t2
			where
				p.tree_id = t2.id and t2.parent_id = t1.id and year in (%d, %d) and month <= %d %s
			group by label)
		) t order by this desc`, amount.Value, year-1, year, year-1, year, month, where, year-1, year, year-1, year, month, where)
	if err := orm.DB.Raw(sql).Scan(&rows).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	res.Data.Items = rows

	c.JSON(http.StatusOK, res)
}

// 部门/业务域/应用统计
func billOfOrgDomainApp(c *gin.Context, year int, modelId int, key, ids string, orgId, domainId int) {
	var instanceWhere string
	var unitWhere string
	var instanceWheres []string
	var unitWheres []string
	var limit string
	if ids != "" {
		instanceWheres = append(instanceWheres, fmt.Sprintf("tree_id in (%s)", ids))
	}
	if orgId > 0 {
		unitWheres = append(unitWheres, fmt.Sprintf("org_id = %d", orgId))
	}
	if domainId > 0 {
		unitWheres = append(unitWheres, fmt.Sprintf("domain_id = %d", domainId))
	}
	if len(instanceWheres) > 0 {
		instanceWhere = " and " + strings.Join(instanceWheres, " and ")
	}
	if len(unitWheres) > 0 {
		unitWhere = " where " + strings.Join(unitWheres, " and ")
	}
	if key == "domain" || key == "app" {
		limit = "limit 20"
	}

	// 获取资源模型
	var m resource.Model
	if err := orm.DB.Where(&resource.Model{ID: modelId}).First(&m).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	// 统计费用
	var rows []*struct {
		ID    int     `json:"id"`
		Name  string  `json:"name"`
		Value float64 `json:"value"`
	}
	var sql = fmt.Sprintf(`select id,name,round(sum(amount)) as value from (
			select t1.id,t1.name,(t1.count*(case when t3.amount is null then 0 else t3.amount end)/t2.total) as amount from (
				select %s_id as id,%s_name as name,instance_id,count(instance_id) as count 
				from cmdb_bill_units %s group by id,name,instance_id
			) t1 left join (
				select instance_id,count(instance_id) as total from cmdb_bill_units group by instance_id
			) t2 on t1.instance_id = t2.instance_id left join (
				select instance_id,sum(amount) as amount from cmdb_bill_instances 
				where year = %d and instance_id > 0 %s group by instance_id
			) t3 on t1.instance_id = t3.instance_id
		) t4 group by id,name order by value desc %s`, key, key, unitWhere, year, instanceWhere, limit)
	if err := orm.DB.Raw(sql).Scan(&rows).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	var total float64
	for _, row := range rows {
		total += row.Value
	}

	var res = struct {
		Code    int         `json:"code"`
		Data    interface{} `json:"data"`
		Message string      `json:"message"`
	}{
		Code: 20000,
		Data: struct {
			Total int         `json:"total"`
			Items interface{} `json:"items"`
		}{
			Total: int(total),
			Items: rows,
		},
		Message: "OK",
	}

	c.JSON(http.StatusOK, res)
}

// 月度趋势统计
func billOfMonthTrend(c *gin.Context, year, month int, ids string, orgId, domainId, appId int) {
	var where string
	var wheres []string
	if ids != "" {
		wheres = append(wheres, fmt.Sprintf("tree_id in (%s)", ids))
	}
	var where1 []string
	if orgId > 0 {
		where1 = append(where1, fmt.Sprintf("org_id = %d", orgId))
	}
	if domainId > 0 {
		where1 = append(where1, fmt.Sprintf("domain_id = %d", domainId))
	}
	if appId > 0 {
		where1 = append(where1, fmt.Sprintf("app_id = %d", appId))
	}
	if len(where1) > 0 {
		wheres = append(wheres, fmt.Sprintf("instance_id in (select instance_id from cmdb_bill_units where %s)", strings.Join(where1, " and ")))
	}
	if len(wheres) > 0 {
		where = " and " + strings.Join(wheres, " and ")
	}

	var rows []struct {
		Year  int     `json:"year"`
		Month int     `json:"month"`
		Name  string  `json:"name"`
		Last  float64 `json:"last"`
		This  float64 `json:"this"`
	}
	var sql = fmt.Sprintf(`select
			i.year, i.month, case when t.alias = '' then t.name else alias end as name,
			round(sum(case when i.year = %d then i.amount else 0 end)) as last,
			round(sum(case when i.year = %d then i.amount else 0 end)) as this
		from
			cmdb_bill_instances i, cmdb_bill_trees t
		where
			i.tree_id = t.id and year in (%d, %d) and month <= %d %s
		group by i.year, i.month, t.alias, t.name
		order by i.year, i.month`, year-1, year, year-1, year, month, where)
	if err := orm.DB.Raw(sql).Scan(&rows).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	// 同比/环比
	var yoys []float64
	var moms []float64
	// 去年/今年每月费用
	var lastAmounts []float64
	var thisAmounts []float64

	productMap := make(map[string]bool)
	lastMap := make(map[string]float64)
	thisMap := make(map[string]float64)
	for _, row := range rows {
		productMap[row.Name] = true
		key := fmt.Sprintf("%d:%s", row.Month, row.Name)
		if row.Year == year {
			thisMap[key] = row.This
		} else {
			lastMap[key] = row.Last
		}
	}

	for i := 1; i <= month; i++ {
		var lastAmount float64
		var thisAmount float64
		for product := range productMap {
			key := fmt.Sprintf("%d:%s", i, product)
			if v, ok := lastMap[key]; ok {
				lastAmount += v
			} else {
				lastAmount += 0
			}
			if v, ok := thisMap[key]; ok {
				thisAmount += v
			} else {
				thisAmount += 0
			}
		}
		lastAmounts = append(lastAmounts, lastAmount)
		thisAmounts = append(thisAmounts, thisAmount)

		// 计算同比
		if lastAmount == 0 {
			if thisAmount == 0 {
				yoys = append(yoys, 0)
			} else {
				yoys = append(yoys, 100)
			}
		} else {
			yoys = append(yoys, math.Floor((thisAmount-lastAmount)/lastAmount*100+0.5))
		}

		// 计算环比
		if i == 1 {
			moms = append(moms, 0)
		} else {
			lastAmount = thisAmounts[i-2]
			if lastAmount == 0 {
				if thisAmount == 0 {
					moms = append(moms, 0)
				} else {
					moms = append(moms, 100)
				}
			} else {
				moms = append(moms, math.Floor((thisAmount-lastAmount)/lastAmount*100+0.5))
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
			LastAmounts []float64 `json:"lastAmounts"`
			ThisAmounts []float64 `json:"thisAmounts"`
			YoYs        []float64 `json:"yoys"`
			MoMs        []float64 `json:"moms"`
		}{
			LastAmounts: lastAmounts,
			ThisAmounts: thisAmounts,
			YoYs:        yoys,
			MoMs:        moms,
		},
		Message: "OK",
	}

	c.JSON(http.StatusOK, res)
}

// 各部门产品费用统计
func billOfOrgProduct(c *gin.Context, year, modelId int, treeId string) {
	// 获取部门资源模型
	var m resource.Model
	if err := orm.DB.Where(&resource.Model{ID: modelId}).First(&m).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	// 获取厂商所有产品列表
	var pl []model.BillProduct
	if err := orm.DB.Select("distinct name").Where("tree_id = ?", treeId).Find(&pl).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	var rows []struct {
		ID          int     `json:"id"`
		Name        string  `json:"name"`
		ProductName string  `json:"product_name"`
		Amount      float64 `json:"amount"`
	}
	var sql = fmt.Sprintf(`select org_id as id,org_name as name,product_name,round(sum(amount)) as amount from (
			select t1.org_id,t1.org_name,t3.product_name,(t1.count*(case when t3.amount is null then 0 else t3.amount end)/t2.total) as amount from (
				select org_id,org_name,instance_id,count(instance_id) as count from cmdb_bill_units group by org_id,org_name,instance_id
			) t1 left join (
				select instance_id,count(instance_id) as total from cmdb_bill_units group by instance_id
			) t2 on t1.instance_id = t2.instance_id left join (
				select product_name,instance_id,sum(amount) as amount from cmdb_bill_instances 
				where tree_id = %s and year = %d and instance_id > 0 group by product_name,instance_id
			) t3 on t1.instance_id = t3.instance_id
		) t4
		where product_name != ''
		group by id,name,product_name
		order by amount desc`, treeId, year)
	if err := orm.DB.Raw(sql).Scan(&rows).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	type org struct {
		ID       int                `json:"id"`
		Products map[string]float64 `json:"products"`
	}
	orgs := make(map[string]org)
	for _, row := range rows {
		if _, ok := orgs[row.Name]; !ok {
			orgs[row.Name] = org{
				ID:       row.ID,
				Products: make(map[string]float64),
			}
		}
		orgs[row.Name].Products[row.ProductName] = row.Amount
	}

	// 产品费用统计，用于排序
	var productAmount = make(map[string]float64)
	var items []map[string]interface{}
	for name, org := range orgs {
		item := make(map[string]interface{})
		item["id"] = org.ID
		item["部门"] = name

		var total float64
		/* for _, p := range pl {
			if value, ok := org.Products[p.Name]; ok {
				item[p.Name] = value
				total += value
				productAmount[p.Name] += value
			} else {
				item[p.Name] = 0
				productAmount[p.Name] += 0
			}
		} */

		item["合计"] = total
		items = append(items, item)
	}

	// 产品按费用降序排序
	var products []string
	type kv struct {
		Key   string
		Value float64
	}
	var kvs []kv
	for k, v := range productAmount {
		kvs = append(kvs, kv{Key: k, Value: v})
	}
	sort.Slice(kvs, func(i, j int) bool {
		return kvs[i].Value > kvs[j].Value
	})
	for _, kv := range kvs {
		products = append(products, kv.Key)
	}

	var res = struct {
		Code    int         `json:"code"`
		Data    interface{} `json:"data"`
		Message string      `json:"message"`
	}{
		Code: 20000,
		Data: struct {
			Products []string    `json:"products"`
			Items    interface{} `json:"items"`
		}{
			Products: products,
			Items:    items,
		},
		Message: "OK",
	}

	c.JSON(http.StatusOK, res)
}

// 应用成本统计
func billOfAppCost(c *gin.Context, year, orgId, domainId, appId, clusterId int) {
	var where string
	var wheres []string
	var limit string
	if orgId > 0 {
		wheres = append(wheres, fmt.Sprintf("bu.org_id = %d", orgId))
	}
	if domainId > 0 {
		wheres = append(wheres, fmt.Sprintf("bu.domain_id = %d", domainId))
	}
	if appId > 0 {
		wheres = append(wheres, fmt.Sprintf("bu.app_id = %d", appId))
	}
	if clusterId > 0 {
		wheres = append(wheres, fmt.Sprintf("bu.cluster_id = %d", clusterId))
	}
	if len(wheres) > 0 {
		where = "where " + strings.Join(wheres, " and ")
	}
	if where == "" {
		limit = "limit 20"
	}

	var rows []*struct {
		OrgId       int     `json:"org_id"`
		OrgName     string  `json:"org_name"`
		DomainId    int     `json:"domain_id"`
		DomainName  string  `json:"domain_name"`
		AppId       int     `json:"app_id"`
		AppName     string  `json:"app_name"`
		ClusterId   int     `json:"cluster_id"`
		ClusterName string  `json:"cluster_name"`
		ModelName   string  `json:"model_name"`
		ProductName string  `json:"product_name"`
		Count       int     `json:"count"`
		Amount      float64 `json:"amount"`
	}
	var sql = fmt.Sprintf(`select
			bu.org_id,bu.org_name,bu.domain_id,bu.domain_name,
			bu.app_id,bu.app_name,bu.cluster_id,bu.cluster_name,
			bu.model_name,count(distinct bu.instance_id)
		from
			cmdb_bill_units bu left join cmdb_bill_instances bi on bu.instance_id = bi.instance_id and bi.year = %d %s
		group by bu.org_id,bu.org_name,bu.domain_id,bu.domain_name,bu.app_id,bu.app_name,
			bu.cluster_id,bu.cluster_name,bu.model_name
		order by bu.org_id,bu.domain_id,bu.app_id,bu.cluster_id %s`, year, where, limit)
	if err := orm.DB.Raw(sql).Scan(&rows).Error; err != nil {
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
			Items interface{} `json:"items"`
		}{
			Items: rows,
		},
		Message: "OK",
	}

	c.JSON(http.StatusOK, res)
}
