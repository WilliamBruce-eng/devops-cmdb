package bill

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"Micro/plugin/errno"
	"Micro/plugin/logger"
	"Micro/v"
	"cmdb/api/cloud/alicloud"
	"cmdb/model"
	"cmdb/model/resource"
	"cmdb/orm"

	bssopenapi20171214 "github.com/alibabacloud-go/bssopenapi-20171214/client"
	openapi "github.com/alibabacloud-go/darabonba-openapi/client"
	"github.com/alibabacloud-go/tea/tea"
	"github.com/gin-gonic/gin"
	"github.com/lib/pq"
)

// 获取阿里云实例费用
func HandleAlicloudBill(c *gin.Context) {
	go getAlicloudBill(6, "G端", "its_alicloud")
	go getAlicloudBill(6, "B端", "alicloud_access_key")

	c.JSON(http.StatusOK, nil)
}

func getAlicloudBill(treeId int, branch, accountKey string) (err error) {
	// 获取AK&SK
	cfg, err := alicloud.GetConfig(accountKey)
	if err != nil {
		return
	}

	// 初始化
	config := &openapi.Config{
		AccessKeyId:     tea.String(cfg.AccessKeyId),
		AccessKeySecret: tea.String(cfg.AccessKeySecret),
	}
	config.Endpoint = tea.String("business.aliyuncs.com")
	client := &bssopenapi20171214.Client{}
	client, err = bssopenapi20171214.NewClient(config)
	if err != nil {
		err = errors.New("建立连接（bssopenapi20171214.NewClient）失败：" + err.Error())
		return
	}

	// 获取公有云产品名称映射信息
	mappings, err := getMappings(treeId)
	if err != nil {
		err = errors.New("获取公有云产品名称映射信息失败：" + err.Error())
		return
	}

	// 获取公有云实例ID与CMDB实例ID对应关系
	kvs, err := getCloudInstanceIdKVs()
	if err != nil {
		logger.Error(err)
		return
	}

	request := &bssopenapi20171214.DescribeInstanceBillRequest{}
	cycles := []string{
		"2020-02", "2020-03", "2020-04", "2020-05", "2020-06", "2020-07", "2020-08", "2020-09", "2020-10", "2020-11", "2020-12",
		"2021-01", "2021-02", "2021-03", "2021-04", "2021-05", "2021-06", "2021-07", "2021-08", "2021-09", "2021-10", "2021-11", "2021-12",
	}
	cycles = []string{
		"2021-01", "2021-02", "2021-03", "2021-04", "2021-05", "2021-06", "2021-07", "2021-08", "2021-09", "2021-10", "2021-11",
	}
	cycles = []string{
		"2022-01", "2022-02",
	}
	for _, cycle := range cycles {
		cs := strings.Split(cycle, "-")
		year, _ := strconv.Atoi(cs[0])
		month, _ := strconv.Atoi(cs[1])

		// 删除历史数据
		if err = orm.DB.Delete(&model.BillProduct{}, "tree_id in (select id from cmdb_bill_trees where parent_id = ?) and branch = ? and year = ? and month = ?",
			treeId, branch, year, month).Error; err != nil {
			err = errors.New("删除产品历史账单数据失败：" + err.Error())
			return
		}
		if err = orm.DB.Delete(&model.BillInstance{}, "tree_id in (select id from cmdb_bill_trees where parent_id = ?) and branch = ? and year = ? and month = ?",
			treeId, branch, year, month).Error; err != nil {
			err = errors.New("删除实例历史账单数据失败：" + err.Error())
			return
		}

		// 金额统计
		// 产品费用：[ProductName]:amount
		products := make(map[string]float32)
		// 实例费用：[ProductName###InstanceId]:amount
		instances := make(map[string]float32)
		if err = describeAlicloudInstanceBill(request, client, treeId, branch, cycle, year, month, "", products, instances, mappings, kvs); err != nil {
			return
		}
	}

	return
}

func describeAlicloudInstanceBill(request *bssopenapi20171214.DescribeInstanceBillRequest, client *bssopenapi20171214.Client,
	treeId int, branch, billingCycle string, year, month int, nextToken string, products, instances map[string]float32, mappings map[string]int, kvs map[string]int) (err error) {
	request.BillingCycle = tea.String(billingCycle)
	request.MaxResults = tea.Int32(300)
	request.NextToken = tea.String(nextToken)
	response, err := client.DescribeInstanceBill(request)
	if err != nil {
		err = errors.New("调用（client.DescribeInstanceBill()）失败：" + err.Error())
		return
	}

	total := tea.Int32Value(response.Body.Data.TotalCount)
	if total > 0 {
		for _, item := range response.Body.Data.Items {
			productKey := tea.StringValue(item.ProductName)
			instanceKey := fmt.Sprintf("%s###%s", productKey, tea.StringValue(item.InstanceID))
			if _, ok := products[productKey]; ok {
				products[productKey] += tea.Float32Value(item.PretaxAmount)
			} else {
				products[productKey] = tea.Float32Value(item.PretaxAmount)
			}
			if _, ok := instances[instanceKey]; ok {
				instances[instanceKey] += tea.Float32Value(item.PretaxAmount)
			} else {
				instances[instanceKey] = tea.Float32Value(item.PretaxAmount)
			}
		}

		// 当NextToken不为空时，说明还未获取完，继续获取
		nextToken = tea.StringValue(response.Body.Data.NextToken)
		if nextToken != "" {
			describeAlicloudInstanceBill(request, client, treeId, branch, billingCycle, year, month, nextToken, products, instances, mappings, kvs)
		} else {
			// 数据入库
			// 产品费用
			for k, v := range products {
				var id int
				key := fmt.Sprintf("%s:%s", "阿里云", k)
				if value, ok := mappings[key]; ok {
					id = value
				} else {
					id, err = createCloudProduct(treeId, k)
					if err != nil {
						logger.Error(fmt.Sprintf("创建产品（%v）失败：%s", key, err.Error()))
					}
				}
				var m = model.BillProduct{
					TreeId: id,
					Year:   year,
					Month:  month,
					Amount: float64(v),
					Branch: branch,
				}
				if err := orm.DB.Create(&m).Error; err != nil {
					logger.Error(fmt.Sprintf("产品费用（%v）入库失败：%s", m, err.Error()))
				}
			}
			// 实例费用
			for k, v := range instances {
				keys := strings.SplitN(k, "###", 2)
				product := keys[0]
				instanceId := keys[1]

				var id int
				key := fmt.Sprintf("%s:%s", "阿里云", product)
				if value, ok := mappings[key]; ok {
					id = value
				} else {
					id, err = createCloudProduct(treeId, product)
					if err != nil {
						logger.Error(fmt.Sprintf("创建产品（%v）失败：%s", key, err.Error()))
					}
				}

				var m = model.BillInstance{
					TreeId:          id,
					InstanceId:      kvs[instanceId],
					CloudInstanceId: instanceId,
					Year:            year,
					Month:           month,
					Amount:          float64(v),
					Branch:          branch,
				}
				if err := orm.DB.Create(&m).Error; err != nil {
					logger.Error(fmt.Sprintf("实例费用（%v）入库失败：%s", m, err.Error()))
				}
			}
		}
	}

	return
}

// 创建产品
func createCloudProduct(treeId int, name string) (id int, err error) {
	var m = model.BillTree{
		ParentId: treeId,
		Name:     name,
	}
	if err = orm.DB.Create(&m).Error; err != nil {
		return
	}

	return
}

// 获取公有云实例ID与CMDB实例ID对应关系
func getCloudInstanceIdKVs() (kvs map[string]int, err error) {
	var ml []resource.Model
	if err = orm.DB.Find(&ml).Error; err != nil {
		err = errors.New("获取资源模型列表失败：" + err.Error())
		return
	}

	var keys [][]interface{}
	for _, m := range ml {
		var attr struct {
			FormDesc map[string]struct {
				Name string `json:"name"`
			} `json:"formDesc"`
		}
		json.Unmarshal(m.Attribute, &attr)
		for k, v := range attr.FormDesc {
			if v.Name == "公有云实例ID" {
				keys = append(keys, []interface{}{m.ID, k})
			}
		}
	}

	kvs = make(map[string]int)
	if len(keys) > 0 {
		var sqls []string
		for _, key := range keys {
			sql := fmt.Sprintf(`select id,meta->>'%v' as instance_id from cmdb_instances
				where model_id = %v and meta->>'%v' != ''`, key[1], key[0], key[1])
			sqls = append(sqls, sql)
		}

		var rows []struct {
			ID         int    `json:"id"`
			InstanceId string `json:"instance_id"`
		}
		if err = orm.DB.Raw(strings.Join(sqls, " union all ")).Scan(&rows).Error; err != nil {
			err = errors.New("获取实例列表失败：" + err.Error())
			return
		}

		for _, row := range rows {
			kvs[row.InstanceId] = row.ID
		}
	}

	return
}

// CMDB实例与费用映射
func HandleBillInstances(c *gin.Context) {
	kvs, err := getCloudInstanceIdKVs()
	if err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	for k, v := range kvs {
		if err := orm.DB.Model(&model.BillInstance{}).Where(&model.BillInstance{CloudInstanceId: k}).
			Update(&model.BillInstance{InstanceId: v}).Error; err != nil {
			logger.Error(fmt.Sprintf("更新实例(id:%d, instanceId: %s)费用关系失败：%s", v, k, err.Error()))
		}
	}

	c.JSON(http.StatusOK, nil)
}

func HandleBillUnits(c *gin.Context) {
	level := c.DefaultQuery("level", "")
	if level == "" {
		errno.Abort(v.ErrBind, errors.New("服务树层级(level)不能为空"), c)
		return
	}
	ss := strings.Split(level, ",")
	var levels []int
	for _, s := range ss {
		id, err := strconv.Atoi(s)
		if err != nil {
			errno.Abort(v.ErrBind, errors.New("服务树层级(level)错误，含有非数字"), c)
			return
		}
		levels = append(levels, id)
	}
	if len(levels) < 2 {
		errno.Abort(v.ErrBind, errors.New("服务树层级(level)元素至少有两个及以上"), c)
		return
	}

	// 获取所有模型信息
	modelsMap := make(map[int]resource.Model)
	var rml []resource.Model
	if err := orm.DB.Find(&rml).Error; err != nil {
		errno.Abort(v.ErrBind, errors.New("获取资源模型信息失败："+err.Error()), c)
		return
	}
	for _, rm := range rml {
		modelsMap[rm.ID] = rm
	}

	// 获取levels对应的所有实例信息
	var ril []resource.Instance
	if err := orm.DB.Where("model_id in (?)", levels).Find(&ril).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}
	instancesMap := make(map[int]resource.Instance)
	for _, ri := range ril {
		instancesMap[ri.ID] = ri
	}

	// 递归获取关联模型列表
	var rows []struct {
		ID int `json:"id"`
	}
	rootId := levels[0]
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
	if err := orm.DB.Raw(sql, rootId, rootId, levels).Scan(&rows).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	// 递归获取关联实例列表
	var levelLen = len(levels)
	var trace []int
	for _, row := range rows {
		trace = append(trace, row.ID)
	}

	var rels []struct {
		Trace  pq.Int64Array `json:"trace"`  // 实例id路径
		Mtrace pq.Int64Array `json:"mtrace"` // 模型id路径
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
		select ss.trace,ss.mtrace from sourcestream ss where ss.lvl = ?
				union all
		select ts.trace,ts.mtrace from targetstream ts where ts.lvl = ?`
	if err := orm.DB.Raw(sql, rootId, trace, rootId, trace, levelLen, levelLen).Scan(&rels).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	// 获取应用集群模型所有关联关系
	/* var mrl []resource.ModelRelation
	appModelId := levels[levelLen-2]
	clusterModelId := levels[levelLen-1]
	if err := orm.DB.Select("id").Where("source = ? and target != ?", clusterModelId, appModelId).
		Or("target = ? and source != ?", clusterModelId, appModelId).Find(&mrl).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	} */

	// 1.先删除已有记录
	if err := orm.DB.Delete(&model.BillUnit{}).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	// 2.创建关联记录
	for _, rel := range rels {
		/* for _, mr := range mrl {
			// 获取应用集群所有关联实例
			clusterInstanceId := int(rel.Trace[3])
			var insl []struct {
				ID int `json:"id"`
			}
			var sql = `select source as id from cmdb_instance_relations where relation = ? and target = ?
				union select target as id from cmdb_instance_relations where relation = ? and source = ?`
			if err := orm.DB.Raw(sql, mr.ID, clusterInstanceId, mr.ID, clusterInstanceId).Scan(&insl).Error; err != nil {
				logger.Error(err)
				continue
			}

			for _, ins := range insl {
				var m = resource.BillUnit{
					OrgId:      int(rel.Trace[0]),
					DomainId:   int(rel.Trace[1]),
					AppId:      int(rel.Trace[2]),
					ClusterId:  int(rel.Trace[3]),
					InstanceId: ins.ID,
				}
				if err := orm.DB.Create(&m).Error; err != nil {
					if err.Error() != `pq: duplicate key value violates unique constraint "uni_bill_units"` {
						logger.Error(err)
					}
				}
			}
		} */

		var m = model.BillUnit{
			OrgId:      int(rel.Trace[0]),
			DomainId:   int(rel.Trace[1]),
			AppId:      int(rel.Trace[2]),
			ClusterId:  int(rel.Trace[3]),
			InstanceId: int(rel.Trace[4]),
		}

		// 实例名
		for index, level := range levels {
			switch index {
			case 0:
				m.OrgName = resource.GetInstanceLabel(orm.DB, level, m.OrgId, modelsMap[level].Label, instancesMap[m.OrgId].Meta)
			case 1:
				m.DomainName = resource.GetInstanceLabel(orm.DB, level, m.DomainId, modelsMap[level].Label, instancesMap[m.DomainId].Meta)
			case 2:
				m.AppName = resource.GetInstanceLabel(orm.DB, level, m.AppId, modelsMap[level].Label, instancesMap[m.AppId].Meta)
			case 3:
				m.ClusterName = resource.GetInstanceLabel(orm.DB, level, m.ClusterId, modelsMap[level].Label, instancesMap[m.ClusterId].Meta)
			}
		}

		// m.InstanceId对应的模型名称
		modelId := int(rel.Mtrace[4])
		m.ModelName = modelsMap[modelId].Name

		if err := orm.DB.Create(&m).Error; err != nil {
			if err.Error() != `pq: duplicate key value violates unique constraint "uni_bill_units"` {
				logger.Error(err)
			}
		}
	}

	var res = struct {
		Code    int         `json:"code"`
		Data    interface{} `json:"data"`
		Message string      `json:"message"`
	}{
		Code:    20000,
		Data:    len(rels),
		Message: "OK",
	}

	c.JSON(http.StatusOK, res)
}
