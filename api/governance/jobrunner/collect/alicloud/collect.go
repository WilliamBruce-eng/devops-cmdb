package alicloud

import (
	"encoding/json"
	"fmt"
	"math"
	"strings"
	"sync"
	"time"

	"Micro/plugin/logger"
	"cmdb/api/cloud/alicloud"
	"cmdb/api/governance/jobrunner/collect/compare"
	"cmdb/api/governance/jobrunner/collect/config"
	"cmdb/model/governance"
	"cmdb/orm"

	cdn20180510 "github.com/alibabacloud-go/cdn-20180510/client"
	drds20190123 "github.com/alibabacloud-go/drds-20190123/client"
	ecs20140526 "github.com/alibabacloud-go/ecs-20140526/client"
	redis20150101 "github.com/alibabacloud-go/r-kvstore-20150101/client"
	rds20140815 "github.com/alibabacloud-go/rds-20140815/client"
	resourcemanager20200331 "github.com/alibabacloud-go/resourcemanager-20200331/client"
	slb20140515 "github.com/alibabacloud-go/slb-20140515/client"
	"github.com/alibabacloud-go/tea/tea"
	vpc20160428 "github.com/alibabacloud-go/vpc-20160428/client"
	"github.com/aliyun/aliyun-oss-go-sdk/oss"
	"github.com/gqcn/structs"
)

type collectResult struct {
	Instances []map[string]interface{}          `json:"instances"` // 实例列表
	Exists    map[string]map[string]interface{} `json:"Exists"`    // 已存在的实例：{InstanceId: meta}

	TaskId      int                           `json:"TaskId"`      // 任务ID
	ModelId     int                           `json:"ModelId"`     // 模型ID
	CollectorId int                           `json:"CollectorId"` // 采集器ID
	KV          map[string]config.FieldConfig `json:"kv"`          // 映射关系
	Defaults    map[string]interface{}        `json:"defaults"`    // 默认值

	StartedAt time.Time `json:"started_at"` // 开始时间
	Succeeded int       `json:"succeeded"`  // 入库成功数
	Failed    int       `json:"failed"`     // 入库失败数
}

func Collect(way string, taskId, modelId, collectorId int, regions []interface{}, account config.Account,
	kv map[string]config.FieldConfig, dm map[string]interface{}) (succeeded, failed int, err error) {
	var w = &collectResult{
		Exists:      make(map[string]map[string]interface{}),
		TaskId:      taskId,
		ModelId:     modelId,
		CollectorId: collectorId,
		KV:          kv,
		Defaults:    dm,
		StartedAt:   time.Now(),
	}

	var ci = &compare.CompareInstance{
		InstancesData: sync.Map{},
		IpKeys:        sync.Map{},
		Defaults:      sync.Map{},
		StatsData:     sync.Map{},
	}

	switch way {
	case "ecs":
		client, err := alicloud.NewEcsClient(&account.AccessKeyId, &account.AccessKeySecret)
		if err != nil {
			return succeeded, failed, err
		}

		// 采集数据
		for _, region := range regions {
			regionId := region.(string)
			var request = &ecs20140526.DescribeInstancesRequest{
				RegionId: &regionId,
			}
			var pageNumber = tea.Int32(1)
			var pageSize = tea.Int32(50)
			w.describeEcsInstances(request, client, pageNumber, pageSize)
		}

	case "ecs_disk":
		client, err := alicloud.NewEcsClient(&account.AccessKeyId, &account.AccessKeySecret)
		if err != nil {
			return succeeded, failed, err
		}

		// 采集数据
		for _, region := range regions {
			regionId := region.(string)
			var request = &ecs20140526.DescribeDisksRequest{
				RegionId: &regionId,
			}
			var pageNumber = tea.Int32(1)
			var pageSize = tea.Int32(50)
			w.describeEcsDisks(request, client, pageNumber, pageSize)
		}

	case "drds":
		client, err := alicloud.NewDrdsClient(&account.AccessKeyId, &account.AccessKeySecret)
		if err != nil {
			return succeeded, failed, err
		}

		// 采集数据
		for _, region := range regions {
			regionId := region.(string)
			var request = &drds20190123.DescribeDrdsInstancesRequest{
				RegionId: &regionId,
			}
			var pageNumber = tea.Int32(1)
			var pageSize = tea.Int32(50)
			w.describeDrdsInstances(request, client, pageNumber, pageSize)
		}

	case "rds":
		client, err := alicloud.NewRdsClient(&account.AccessKeyId, &account.AccessKeySecret)
		if err != nil {
			return succeeded, failed, err
		}

		// 采集数据
		for _, region := range regions {
			regionId := region.(string)
			var request = &rds20140815.DescribeDBInstancesRequest{
				RegionId: &regionId,
			}
			var pageNumber = tea.Int32(1)
			var pageSize = tea.Int32(50)
			w.describeRdsInstances(request, client, pageNumber, pageSize)
		}

	case "slb":
		client, err := alicloud.NewSlbClient(&account.AccessKeyId, &account.AccessKeySecret)
		if err != nil {
			return succeeded, failed, err
		}

		// 采集数据
		for _, region := range regions {
			regionId := region.(string)
			var request = &slb20140515.DescribeLoadBalancersRequest{
				RegionId: &regionId,
			}
			var pageNumber = tea.Int32(1)
			var pageSize = tea.Int32(50)
			w.describeSlbInstances(request, client, pageNumber, pageSize)
		}

	case "redis":
		client, err := alicloud.NewRedisClient(&account.AccessKeyId, &account.AccessKeySecret)
		if err != nil {
			return succeeded, failed, err
		}

		// 采集数据
		for _, region := range regions {
			regionId := region.(string)
			var request = &redis20150101.DescribeInstancesRequest{
				RegionId: &regionId,
			}
			var pageNumber = tea.Int32(1)
			var pageSize = tea.Int32(50)
			w.describeRedisInstances(request, client, pageNumber, pageSize)
		}

	case "cdn":
		client, err := alicloud.NewCdnClient(&account.AccessKeyId, &account.AccessKeySecret)
		if err != nil {
			return succeeded, failed, err
		}

		// 采集数据
		var request = &cdn20180510.DescribeUserDomainsRequest{}
		var pageNumber = tea.Int32(1)
		var pageSize = tea.Int32(50)
		w.describeCdnInstances(request, client, pageNumber, pageSize)

	case "resourcemanager":
		client, err := alicloud.NewResourcemanagerClient(&account.AccessKeyId, &account.AccessKeySecret)
		if err != nil {
			return succeeded, failed, err
		}

		// 采集数据
		var request = &resourcemanager20200331.ListResourceGroupsRequest{}
		var pageNumber = tea.Int32(1)
		var pageSize = tea.Int32(50)
		w.describeResourcemanagerInstances(request, client, pageNumber, pageSize)

	case "eip":
		client, err := alicloud.NewEipClient(&account.AccessKeyId, &account.AccessKeySecret)
		if err != nil {
			return succeeded, failed, err
		}

		// 采集数据
		for _, region := range regions {
			regionId := region.(string)
			var request = &vpc20160428.DescribeEipAddressesRequest{
				RegionId: &regionId,
			}
			var pageNumber = tea.Int32(1)
			var pageSize = tea.Int32(50)
			w.describeEipInstances(request, client, pageNumber, pageSize)
		}

	case "vpc":
		client, err := alicloud.NewVpcClient(&account.AccessKeyId, &account.AccessKeySecret)
		if err != nil {
			return succeeded, failed, err
		}

		// 采集数据
		for _, region := range regions {
			regionId := region.(string)
			var request = &vpc20160428.DescribeVpcsRequest{
				RegionId: &regionId,
			}
			var pageNumber = tea.Int32(1)
			var pageSize = tea.Int32(50)
			w.describeVpcInstances(request, client, pageNumber, pageSize)
		}

	case "nat":
		client, err := alicloud.NewVpcClient(&account.AccessKeyId, &account.AccessKeySecret)
		if err != nil {
			return succeeded, failed, err
		}

		// 采集数据
		for _, region := range regions {
			regionId := region.(string)
			var request = &vpc20160428.DescribeNatGatewaysRequest{
				RegionId: &regionId,
			}
			var pageNumber = tea.Int32(1)
			var pageSize = tea.Int32(50)
			w.describeNatInstances(request, client, pageNumber, pageSize)
		}

	case "vswitch":
		client, err := alicloud.NewVpcClient(&account.AccessKeyId, &account.AccessKeySecret)
		if err != nil {
			return succeeded, failed, err
		}

		// 采集数据
		for _, region := range regions {
			regionId := region.(string)
			var request = &vpc20160428.DescribeVSwitchesRequest{
				RegionId: &regionId,
			}
			var pageNumber = tea.Int32(1)
			var pageSize = tea.Int32(50)
			w.describeVSwitchInstances(request, client, pageNumber, pageSize)
		}

	case "oss":
		client, err := alicloud.NewOssClient(&account.AccessKeyId, &account.AccessKeySecret)
		if err != nil {
			return succeeded, failed, err
		}

		w.describeOssInstances(*client)
	}

	// 采集数据入库
	w.storeResult(ci)

	return w.Succeeded, w.Failed, nil
}

// 采集ECS实例
func (w *collectResult) describeEcsInstances(request *ecs20140526.DescribeInstancesRequest, client *ecs20140526.Client,
	pageNumber, pageSize *int32) {
	request.PageNumber = pageNumber
	request.PageSize = pageSize
	response, err := client.DescribeInstances(request)
	if err != nil {
		logger.Error("调用client.DescribeInstances()出错：" + err.Error())
		return
	}

	total := tea.Int32Value(response.Body.TotalCount)
	if total > 0 {
		var instances []map[string]interface{}
		for _, instance := range response.Body.Instances.Instance {
			// struct转化为map
			insMap := structs.Map(instance)
			// 格式化数据
			instances = append(instances, w.formatInstanceData(insMap))
		}
		// 采集的实例
		w.Instances = append(w.Instances, instances...)
		// 已存在的实例
		// w.getExistInstances(instances)

		page := tea.Int32Value(pageNumber)
		size := tea.Int32Value(pageSize)
		if total > page*size {
			request.PageNumber = tea.Int32(page + 1)
			w.describeEcsInstances(request, client, request.PageNumber, request.PageSize)
		}
	}
}

// 采集ECS磁盘
func (w *collectResult) describeEcsDisks(request *ecs20140526.DescribeDisksRequest, client *ecs20140526.Client,
	pageNumber, pageSize *int32) {
	request.PageNumber = pageNumber
	request.PageSize = pageSize
	response, err := client.DescribeDisks(request)
	if err != nil {
		logger.Error("调用client.DescribeDisks()出错：" + err.Error())
		return
	}

	total := tea.Int32Value(response.Body.TotalCount)
	if total > 0 {
		var instances []map[string]interface{}
		for _, instance := range response.Body.Disks.Disk {
			// struct转化为map
			insMap := structs.Map(instance)
			// 格式化数据
			instances = append(instances, w.formatInstanceData(insMap))
		}
		// 采集的实例
		w.Instances = append(w.Instances, instances...)
		// 已存在的实例
		// w.getExistInstances(instances)

		page := tea.Int32Value(pageNumber)
		size := tea.Int32Value(pageSize)
		if total > page*size {
			request.PageNumber = tea.Int32(page + 1)
			w.describeEcsDisks(request, client, request.PageNumber, request.PageSize)
		}
	}
}

// 采集DRDS实例
func (w *collectResult) describeDrdsInstances(request *drds20190123.DescribeDrdsInstancesRequest, client *drds20190123.Client,
	pageNumber, pageSize *int32) {
	request.PageNumber = pageNumber
	request.PageSize = pageSize
	response, err := client.DescribeDrdsInstances(request)
	if err != nil {
		logger.Error("调用client.DescribeDrdsInstances()出错：" + err.Error())
		return
	}

	total := tea.Int32Value(response.Body.Total)
	if total > 0 {
		var instances []map[string]interface{}
		for _, instance := range response.Body.Instances.Instance {
			// struct转化为map
			insMap := structs.Map(instance)
			// 格式化数据
			instances = append(instances, w.formatInstanceData(insMap))
		}
		// 采集的实例
		w.Instances = append(w.Instances, instances...)
		// 已存在的实例
		// w.getExistInstances(instances)

		page := tea.Int32Value(pageNumber)
		size := tea.Int32Value(pageSize)
		if total > page*size {
			request.PageNumber = tea.Int32(page + 1)
			w.describeDrdsInstances(request, client, request.PageNumber, request.PageSize)
		}
	}
}

// 采集RDS实例
func (w *collectResult) describeRdsInstances(request *rds20140815.DescribeDBInstancesRequest, client *rds20140815.Client,
	pageNumber, pageSize *int32) {
	request.PageNumber = pageNumber
	request.PageSize = pageSize
	response, err := client.DescribeDBInstances(request)
	if err != nil {
		logger.Error("调用client.DescribeDBInstances()出错：" + err.Error())
		return
	}

	total := tea.Int32Value(response.Body.TotalRecordCount)
	if total > 0 {
		var instances []map[string]interface{}
		for _, instance := range response.Body.Items.DBInstance {
			// struct转化为map
			insMap := structs.Map(instance)
			// 格式化数据
			instances = append(instances, w.formatInstanceData(insMap))
		}
		// 采集的实例
		w.Instances = append(w.Instances, instances...)
		// 已存在的实例
		// w.getExistInstances(instances)

		page := tea.Int32Value(pageNumber)
		size := tea.Int32Value(pageSize)
		if total > page*size {
			request.PageNumber = tea.Int32(page + 1)
			w.describeRdsInstances(request, client, request.PageNumber, request.PageSize)
		}
	}
}

// 采集SLB实例
func (w *collectResult) describeSlbInstances(request *slb20140515.DescribeLoadBalancersRequest, client *slb20140515.Client,
	pageNumber, pageSize *int32) {
	request.PageNumber = pageNumber
	request.PageSize = pageSize
	response, err := client.DescribeLoadBalancers(request)
	if err != nil {
		logger.Error("调用client.DescribeLoadBalancers()出错：" + err.Error())
		return
	}

	total := tea.Int32Value(response.Body.TotalCount)
	if total > 0 {
		var instances []map[string]interface{}
		for _, instance := range response.Body.LoadBalancers.LoadBalancer {
			// struct转化为map
			insMap := structs.Map(instance)
			// 格式化数据
			instances = append(instances, w.formatInstanceData(insMap))
		}
		// 采集的实例
		w.Instances = append(w.Instances, instances...)
		// 已存在的实例
		// w.getExistInstances(instances)

		page := tea.Int32Value(pageNumber)
		size := tea.Int32Value(pageSize)
		if total > page*size {
			request.PageNumber = tea.Int32(page + 1)
			w.describeSlbInstances(request, client, request.PageNumber, request.PageSize)
		}
	}
}

// 采集Redis实例
func (w *collectResult) describeRedisInstances(request *redis20150101.DescribeInstancesRequest, client *redis20150101.Client,
	pageNumber, pageSize *int32) {
	request.PageNumber = pageNumber
	request.PageSize = pageSize
	response, err := client.DescribeInstances(request)
	if err != nil {
		logger.Error("调用client.DescribeInstances()出错：" + err.Error())
		return
	}

	total := tea.Int32Value(response.Body.TotalCount)
	if total > 0 {
		var instances []map[string]interface{}
		for _, instance := range response.Body.Instances.KVStoreInstance {
			// struct转化为map
			insMap := structs.Map(instance)
			// 格式化数据
			instances = append(instances, w.formatInstanceData(insMap))
		}
		// 采集的实例
		w.Instances = append(w.Instances, instances...)
		// 已存在的实例
		// w.getExistInstances(instances)

		page := tea.Int32Value(pageNumber)
		size := tea.Int32Value(pageSize)
		if total > page*size {
			request.PageNumber = tea.Int32(page + 1)
			w.describeRedisInstances(request, client, request.PageNumber, request.PageSize)
		}
	}
}

// 采集CDN实例
func (w *collectResult) describeCdnInstances(request *cdn20180510.DescribeUserDomainsRequest, client *cdn20180510.Client,
	pageNumber, pageSize *int32) {
	request.PageNumber = pageNumber
	request.PageSize = pageSize
	response, err := client.DescribeUserDomains(request)
	if err != nil {
		logger.Error("调用client.DescribeUserDomains()出错：" + err.Error())
		return
	}

	total := tea.Int64Value(response.Body.TotalCount)
	if total > 0 {
		var instances []map[string]interface{}
		for _, instance := range response.Body.Domains.PageData {
			// struct转化为map
			insMap := structs.Map(instance)
			// 格式化数据
			instances = append(instances, w.formatInstanceData(insMap))
		}
		// 采集的实例
		w.Instances = append(w.Instances, instances...)
		// 已存在的实例
		// w.getExistInstances(instances)

		page := tea.Int32Value(pageNumber)
		size := tea.Int32Value(pageSize)
		if total > int64(page*size) {
			request.PageNumber = tea.Int32(page + 1)
			w.describeCdnInstances(request, client, request.PageNumber, request.PageSize)
		}
	}
}

// 采集资源组Resourcemanager实例
func (w *collectResult) describeResourcemanagerInstances(request *resourcemanager20200331.ListResourceGroupsRequest,
	client *resourcemanager20200331.Client, pageNumber, pageSize *int32) {
	request.PageNumber = pageNumber
	request.PageSize = pageSize
	response, err := client.ListResourceGroups(request)
	if err != nil {
		logger.Error("调用client.ListResourceGroups()出错：" + err.Error())
		return
	}

	total := tea.Int32Value(response.Body.TotalCount)
	if total > 0 {
		var instances []map[string]interface{}
		for _, instance := range response.Body.ResourceGroups.ResourceGroup {
			// struct转化为map
			insMap := structs.Map(instance)
			// 格式化数据
			instances = append(instances, w.formatInstanceData(insMap))
		}
		// 采集的实例
		w.Instances = append(w.Instances, instances...)
		// 已存在的实例
		// w.getExistInstances(instances)

		page := tea.Int32Value(pageNumber)
		size := tea.Int32Value(pageSize)
		if total > page*size {
			request.PageNumber = tea.Int32(page + 1)
			w.describeResourcemanagerInstances(request, client, request.PageNumber, request.PageSize)
		}
	}
}

// 采集弹性公网IP实例
func (w *collectResult) describeEipInstances(request *vpc20160428.DescribeEipAddressesRequest, client *vpc20160428.Client,
	pageNumber, pageSize *int32) {
	request.PageNumber = pageNumber
	request.PageSize = pageSize
	response, err := client.DescribeEipAddresses(request)
	if err != nil {
		logger.Error("调用client.DescribeEipAddresses()出错：" + err.Error())
		return
	}

	total := tea.Int32Value(response.Body.TotalCount)
	if total > 0 {
		var instances []map[string]interface{}
		for _, instance := range response.Body.EipAddresses.EipAddress {
			// struct转化为map
			insMap := structs.Map(instance)
			// 格式化数据
			instances = append(instances, w.formatInstanceData(insMap))
		}
		// 采集的实例
		w.Instances = append(w.Instances, instances...)
		// 已存在的实例
		// w.getExistInstances(instances)

		page := tea.Int32Value(pageNumber)
		size := tea.Int32Value(pageSize)
		if total > page*size {
			request.PageNumber = tea.Int32(page + 1)
			w.describeEipInstances(request, client, request.PageNumber, request.PageSize)
		}
	}
}

// 采集专有网络VPC实例
func (w *collectResult) describeVpcInstances(request *vpc20160428.DescribeVpcsRequest, client *vpc20160428.Client,
	pageNumber, pageSize *int32) {
	request.PageNumber = pageNumber
	request.PageSize = pageSize
	response, err := client.DescribeVpcs(request)
	if err != nil {
		logger.Error("调用client.DescribeVpcs()出错：" + err.Error())
		return
	}

	total := tea.Int32Value(response.Body.TotalCount)
	if total > 0 {
		var instances []map[string]interface{}
		for _, instance := range response.Body.Vpcs.Vpc {
			// struct转化为map
			insMap := structs.Map(instance)
			// 格式化数据
			instances = append(instances, w.formatInstanceData(insMap))
		}
		// 采集的实例
		w.Instances = append(w.Instances, instances...)
		// 已存在的实例
		// w.getExistInstances(instances)

		page := tea.Int32Value(pageNumber)
		size := tea.Int32Value(pageSize)
		if total > page*size {
			request.PageNumber = tea.Int32(page + 1)
			w.describeVpcInstances(request, client, request.PageNumber, request.PageSize)
		}
	}
}

// 采集NAT网关实例
func (w *collectResult) describeNatInstances(request *vpc20160428.DescribeNatGatewaysRequest, client *vpc20160428.Client,
	pageNumber, pageSize *int32) {
	request.PageNumber = pageNumber
	request.PageSize = pageSize
	response, err := client.DescribeNatGateways(request)
	if err != nil {
		logger.Error("调用client.DescribeVpcs()出错：" + err.Error())
		return
	}

	total := tea.Int32Value(response.Body.TotalCount)
	if total > 0 {
		var instances []map[string]interface{}
		for _, instance := range response.Body.NatGateways.NatGateway {
			// struct转化为map
			insMap := structs.Map(instance)
			// 格式化数据
			instances = append(instances, w.formatInstanceData(insMap))
		}
		// 采集的实例
		w.Instances = append(w.Instances, instances...)
		// 已存在的实例
		// w.getExistInstances(instances)

		page := tea.Int32Value(pageNumber)
		size := tea.Int32Value(pageSize)
		if total > page*size {
			request.PageNumber = tea.Int32(page + 1)
			w.describeNatInstances(request, client, request.PageNumber, request.PageSize)
		}
	}
}

// 采集VSwitch实例
func (w *collectResult) describeVSwitchInstances(request *vpc20160428.DescribeVSwitchesRequest, client *vpc20160428.Client,
	pageNumber, pageSize *int32) {
	request.PageNumber = pageNumber
	request.PageSize = pageSize
	response, err := client.DescribeVSwitches(request)
	if err != nil {
		logger.Error("调用client.DescribeVpcs()出错：" + err.Error())
		return
	}

	total := tea.Int32Value(response.Body.TotalCount)
	if total > 0 {
		var instances []map[string]interface{}
		for _, instance := range response.Body.VSwitches.VSwitch {
			// struct转化为map
			insMap := structs.Map(instance)
			// 格式化数据
			instances = append(instances, w.formatInstanceData(insMap))
		}
		// 采集的实例
		w.Instances = append(w.Instances, instances...)
		// 已存在的实例
		// w.getExistInstances(instances)

		page := tea.Int32Value(pageNumber)
		size := tea.Int32Value(pageSize)
		if total > page*size {
			request.PageNumber = tea.Int32(page + 1)
			w.describeVSwitchInstances(request, client, request.PageNumber, request.PageSize)
		}
	}
}

// 采集OSS实例
func (w *collectResult) describeOssInstances(client oss.Client) {
	// 列举存储空间
	marker := ""
	for {
		lsRes, err := client.ListBuckets(oss.Marker(marker))
		if err != nil {
			logger.Error("调用client.ListBuckets()出错：" + err.Error())
			break
		}

		var instances []map[string]interface{}
		for _, instance := range lsRes.Buckets {
			instance.Location = strings.Replace(instance.Location, "oss-", "", 1)
			// struct转化为map
			insMap := structs.Map(instance)
			// 格式化数据
			instances = append(instances, w.formatInstanceData(insMap))
		}
		// 采集的实例
		w.Instances = append(w.Instances, instances...)
		// 已存在的实例
		// w.getExistInstances(instances)

		if lsRes.IsTruncated {
			marker = lsRes.NextMarker
		} else {
			break
		}
	}
}

// 格式化数据
func (w *collectResult) formatInstanceData(insMap map[string]interface{}) (data map[string]interface{}) {
	data = make(map[string]interface{})

	// 循环获取自动采集字段并转换赋值
	for k, v := range w.KV {
		// 默认值赋值
		for defK, defV := range w.Defaults {
			if k == defK {
				data[k] = defV
			}
		}
		if _, ok := insMap["RegionId"]; ok {
			data["RegionId"] = insMap["RegionId"]
		}
		// 采集值处理
		config.ValueFormatter(insMap, k, v, data)
	}

	return
}

// 数据入库
func (w *collectResult) storeResult(ci *compare.CompareInstance) {
	for _, instance := range w.Instances {
		meta, _ := json.Marshal(instance)
		var cr = governance.CollectResult{
			TaskId:      w.TaskId,
			CollectorId: w.CollectorId,
			ModelId:     w.ModelId,
			Data:        meta,
			State:       "succeeded",
			StartedAt:   w.StartedAt,
			Duration:    int(math.Floor(time.Now().Sub(w.StartedAt).Seconds() + 0.5)),
		}
		if err := orm.DB.Create(&cr).Error; err != nil {
			w.Failed += 1
			logger.Error(fmt.Sprintf("采集数据入库(%v)失败：%s", cr, err.Error()))
		} else {
			w.Succeeded += 1
		}
		// 数据比对
		go compare.CompareResult(cr, ci)
	}
}
