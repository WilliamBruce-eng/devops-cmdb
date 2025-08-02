package huaweicloud

import (
	"encoding/json"
	"fmt"
	"math"
	"strings"
	"sync"
	"time"

	"Micro/plugin/logger"
	hwConfig "cmdb/api/cloud/huaweicloud/config"
	"cmdb/api/governance/jobrunner/collect/compare"
	"cmdb/api/governance/jobrunner/collect/config"
	"cmdb/model/governance"
	"cmdb/orm"

	"github.com/alibabacloud-go/tea/tea"
	"github.com/gqcn/structs"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/auth/basic"
	cdn "github.com/huaweicloud/huaweicloud-sdk-go-v3/services/cdn/v1"
	cdnModel "github.com/huaweicloud/huaweicloud-sdk-go-v3/services/cdn/v1/model"
	cdnRegion "github.com/huaweicloud/huaweicloud-sdk-go-v3/services/cdn/v1/region"
	dcs "github.com/huaweicloud/huaweicloud-sdk-go-v3/services/dcs/v2"
	dcsModel "github.com/huaweicloud/huaweicloud-sdk-go-v3/services/dcs/v2/model"
	dcsRegion "github.com/huaweicloud/huaweicloud-sdk-go-v3/services/dcs/v2/region"
	ddm "github.com/huaweicloud/huaweicloud-sdk-go-v3/services/ddm/v1"
	ddmModel "github.com/huaweicloud/huaweicloud-sdk-go-v3/services/ddm/v1/model"
	ddmRegion "github.com/huaweicloud/huaweicloud-sdk-go-v3/services/ddm/v1/region"
	ecs "github.com/huaweicloud/huaweicloud-sdk-go-v3/services/ecs/v2"
	ecsModel "github.com/huaweicloud/huaweicloud-sdk-go-v3/services/ecs/v2/model"
	ecsRegion "github.com/huaweicloud/huaweicloud-sdk-go-v3/services/ecs/v2/region"
	elb "github.com/huaweicloud/huaweicloud-sdk-go-v3/services/elb/v3"
	elbModel "github.com/huaweicloud/huaweicloud-sdk-go-v3/services/elb/v3/model"
	elbRegion "github.com/huaweicloud/huaweicloud-sdk-go-v3/services/elb/v3/region"
	nat "github.com/huaweicloud/huaweicloud-sdk-go-v3/services/nat/v2"
	natModel "github.com/huaweicloud/huaweicloud-sdk-go-v3/services/nat/v2/model"
	natRegion "github.com/huaweicloud/huaweicloud-sdk-go-v3/services/nat/v2/region"
	rds "github.com/huaweicloud/huaweicloud-sdk-go-v3/services/rds/v3"
	rdsModel "github.com/huaweicloud/huaweicloud-sdk-go-v3/services/rds/v3/model"
	rdsRegion "github.com/huaweicloud/huaweicloud-sdk-go-v3/services/rds/v3/region"
	vpc "github.com/huaweicloud/huaweicloud-sdk-go-v3/services/vpc/v3"
	vpcModel "github.com/huaweicloud/huaweicloud-sdk-go-v3/services/vpc/v3/model"
	vpcRegion "github.com/huaweicloud/huaweicloud-sdk-go-v3/services/vpc/v3/region"
)

type collectResult struct {
	Instances []map[string]interface{}          `json:"instances"` // 实例列表
	Exists    map[string]map[string]interface{} `json:"Exists"`    // 已存在的实例：{InstanceId: meta}

	Type        string                        `json:"Type"`        // Way
	TaskId      int                           `json:"TaskId"`      // 任务ID
	ModelId     int                           `json:"ModelId"`     // 模型ID
	AlicloudKey string                        `json:"AlicloudKey"` // 阿里云对应的InstanceId key
	CMDBKey     string                        `json:"CMDBKey"`     // CMDB对应的InstanceId key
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
		Type:        strings.ToUpper(way),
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

	for _, regionId := range regions {
		projectId, err := hwConfig.GetProjectId(regionId.(string))
		if err != nil {
			logger.Error(err)
			continue
		}

		auth := basic.NewCredentialsBuilder().
			WithAk(account.AccessKeyId).
			WithSk(account.AccessKeySecret).
			WithProjectId(projectId).
			Build()

		switch way {
		case "ecs":
			client := ecs.NewEcsClient(
				ecs.EcsClientBuilder().
					WithRegion(ecsRegion.ValueOf(regionId.(string))).
					WithCredential(auth).
					Build())

			request := &ecsModel.ListServersDetailsRequest{}
			var pageNumber = tea.Int32(0)
			var pageSize = tea.Int32(50)
			w.describeEcsInstances(request, client, pageNumber, pageSize)

		case "ddm":
			client := ddm.NewDdmClient(
				ddm.DdmClientBuilder().
					WithRegion(ddmRegion.ValueOf(regionId.(string))).
					WithCredential(auth).
					Build())

			request := &ddmModel.ListInstancesRequest{}
			var pageNumber = tea.Int32(0)
			var pageSize = tea.Int32(50)
			w.describeDdmInstances(request, client, pageNumber, pageSize)

		case "rds":
			client := rds.NewRdsClient(
				rds.RdsClientBuilder().
					WithRegion(rdsRegion.ValueOf(regionId.(string))).
					WithCredential(auth).
					Build())

			request := &rdsModel.ListInstancesRequest{}
			var pageNumber = tea.Int32(0)
			var pageSize = tea.Int32(50)
			w.describeRdsInstances(request, client, pageNumber, pageSize)

		case "dcs":
			client := dcs.NewDcsClient(
				dcs.DcsClientBuilder().
					WithRegion(dcsRegion.ValueOf(regionId.(string))).
					WithCredential(auth).
					Build())

			request := &dcsModel.ListInstancesRequest{}
			var pageNumber = tea.Int32(0)
			var pageSize = tea.Int32(50)
			w.describeDcsInstances(request, client, pageNumber, pageSize)

		case "cdn":
			client := cdn.NewCdnClient(
				cdn.CdnClientBuilder().
					WithRegion(cdnRegion.ValueOf(regionId.(string))).
					WithCredential(auth).
					Build())

			request := &cdnModel.ListDomainsRequest{}
			var pageNumber = tea.Int32(0)
			var pageSize = tea.Int32(50)
			w.describeCdnInstances(request, client, pageNumber, pageSize)

		case "elb":
			client := elb.NewElbClient(
				elb.ElbClientBuilder().
					WithRegion(elbRegion.ValueOf(regionId.(string))).
					WithCredential(auth).
					Build())

			request := &elbModel.ListLoadBalancersRequest{}
			var pageNumber = tea.Int32(0)
			var pageSize = tea.Int32(2000)
			w.describeElbInstances(request, client, pageNumber, pageSize)

		case "vpc":
			client := vpc.NewVpcClient(
				vpc.VpcClientBuilder().
					WithRegion(vpcRegion.ValueOf(regionId.(string))).
					WithCredential(auth).
					Build())

			request := &vpcModel.ListVpcsRequest{}
			var pageNumber = tea.Int32(0)
			var pageSize = tea.Int32(2000)
			w.describeVpcInstances(request, client, pageNumber, pageSize)

		case "nat":
			client := nat.NewNatClient(
				nat.NatClientBuilder().
					WithRegion(natRegion.ValueOf(regionId.(string))).
					WithCredential(auth).
					Build())

			request := &natModel.ListNatGatewaysRequest{}
			var pageNumber = tea.Int32(0)
			var pageSize = tea.Int32(50)
			w.describeNatInstances(request, client, pageNumber, pageSize)
		}
	}

	// 采集数据入库
	w.storeResult(ci)

	return w.Succeeded, w.Failed, nil
}

// 采集ECS实例
func (w *collectResult) describeEcsInstances(request *ecsModel.ListServersDetailsRequest, client *ecs.EcsClient,
	pageNumber, pageSize *int32) {
	request.Offset = pageNumber
	request.Limit = pageSize
	response, err := client.ListServersDetails(request)
	if err != nil {
		logger.Error("调用client.ListServersDetails()出错：" + err.Error())
		return
	}

	total := tea.Int32Value(response.Count)
	if total > 0 {
		var instances []map[string]interface{}
		for _, instance := range *response.Servers {
			// struct转化为map
			insMap := structs.Map(instance)
			// 处理IP地址
			addresses := insMap["Addresses"].(map[string]interface{})
			var addrs []string
			for _, v := range addresses {
				for _, vv := range v.([]interface{}) {
					vvv := vv.(map[string]interface{})
					if vvv["Addr"] != nil {
						addrs = append(addrs, vvv["Addr"].(string))
					}
				}
			}
			insMap["Addresses"] = addrs
			// 格式化数据
			instances = append(instances, w.formatInstanceData(insMap))
		}
		// 采集的实例
		w.Instances = append(w.Instances, instances...)

		page := tea.Int32Value(pageNumber)
		size := tea.Int32Value(pageSize)
		if total > page*size {
			request.Offset = tea.Int32(page + 1)
			w.describeEcsInstances(request, client, request.Offset, request.Limit)
		}
	}
}

// 采集DDM实例
func (w *collectResult) describeDdmInstances(request *ddmModel.ListInstancesRequest, client *ddm.DdmClient,
	pageNumber, pageSize *int32) {
	request.Offset = pageNumber
	request.Limit = pageSize
	response, err := client.ListInstances(request)
	if err != nil {
		logger.Error("调用client.ListInstances()出错：" + err.Error())
		return
	}

	total := tea.Int32Value(response.TotalRecord)
	if total > 0 {
		var instances []map[string]interface{}
		for _, instance := range *response.Instances {
			// struct转化为map
			insMap := structs.Map(instance)
			// 格式化数据
			instances = append(instances, w.formatInstanceData(insMap))
		}
		// 采集的实例
		w.Instances = append(w.Instances, instances...)

		page := tea.Int32Value(pageNumber)
		size := tea.Int32Value(pageSize)
		if total > page*size {
			request.Offset = tea.Int32(page + 1)
			w.describeDdmInstances(request, client, request.Offset, request.Limit)
		}
	}
}

// 采集RDS实例
func (w *collectResult) describeRdsInstances(request *rdsModel.ListInstancesRequest, client *rds.RdsClient,
	pageNumber, pageSize *int32) {
	request.Offset = pageNumber
	request.Limit = pageSize
	response, err := client.ListInstances(request)
	if err != nil {
		logger.Error("调用client.ListInstances()出错：" + err.Error())
		return
	}

	total := tea.Int32Value(response.TotalCount)
	if total > 0 {
		var instances []map[string]interface{}
		for _, instance := range *response.Instances {
			// struct转化为map
			insMap := structs.Map(instance)
			// 格式化数据
			instances = append(instances, w.formatInstanceData(insMap))
		}
		// 采集的实例
		w.Instances = append(w.Instances, instances...)

		page := tea.Int32Value(pageNumber)
		size := tea.Int32Value(pageSize)
		if total > page*size {
			request.Offset = tea.Int32(page + 1)
			w.describeRdsInstances(request, client, request.Offset, request.Limit)
		}
	}
}

// 采集DCS实例
func (w *collectResult) describeDcsInstances(request *dcsModel.ListInstancesRequest, client *dcs.DcsClient,
	pageNumber, pageSize *int32) {
	request.Offset = pageNumber
	request.Limit = pageSize
	response, err := client.ListInstances(request)
	if err != nil {
		logger.Error("调用client.ListInstances()出错：" + err.Error())
		return
	}

	total := tea.Int32Value(response.InstanceNum)
	if total > 0 {
		var instances []map[string]interface{}
		for _, instance := range *response.Instances {
			// struct转化为map
			insMap := structs.Map(instance)
			// 格式化数据
			instances = append(instances, w.formatInstanceData(insMap))
		}
		// 采集的实例
		w.Instances = append(w.Instances, instances...)

		page := tea.Int32Value(pageNumber)
		size := tea.Int32Value(pageSize)
		if total > page*size {
			request.Offset = tea.Int32(page + 1)
			w.describeDcsInstances(request, client, request.Offset, request.Limit)
		}
	}
}

// 采集DCS实例
func (w *collectResult) describeCdnInstances(request *cdnModel.ListDomainsRequest, client *cdn.CdnClient,
	pageNumber, pageSize *int32) {
	request.PageNumber = pageNumber
	request.PageSize = pageSize
	response, err := client.ListDomains(request)
	if err != nil {
		logger.Error("调用client.ListDomains()出错：" + err.Error())
		return
	}

	total := tea.Int32Value(response.Total)
	if total > 0 {
		var instances []map[string]interface{}
		for _, instance := range *response.Domains {
			// struct转化为map
			insMap := structs.Map(instance)
			// 格式化数据
			instances = append(instances, w.formatInstanceData(insMap))
		}
		// 采集的实例
		w.Instances = append(w.Instances, instances...)

		page := tea.Int32Value(pageNumber)
		size := tea.Int32Value(pageSize)
		if total > page*size {
			request.PageNumber = tea.Int32(page + 1)
			w.describeCdnInstances(request, client, request.PageNumber, request.PageSize)
		}
	}
}

// 采集ELB实例
func (w *collectResult) describeElbInstances(request *elbModel.ListLoadBalancersRequest, client *elb.ElbClient,
	pageNumber, pageSize *int32) {
	request.Limit = pageSize
	response, err := client.ListLoadBalancers(request)
	if err != nil {
		logger.Error("调用client.ListLoadBalancers()出错：" + err.Error())
		return
	}

	total := tea.Int32Value(&response.PageInfo.CurrentCount)
	if total > 0 {
		var instances []map[string]interface{}
		for _, instance := range *response.Loadbalancers {
			// struct转化为map
			insMap := structs.Map(instance)
			// 格式化数据
			instances = append(instances, w.formatInstanceData(insMap))
		}
		// 采集的实例
		w.Instances = append(w.Instances, instances...)

		/* page := tea.Int32Value(pageNumber)
		size := tea.Int32Value(pageSize)
		if total > page*size {
			w.describeElbInstances(request, client, pageNumber, request.Limit)
		} */
	}
}

// 采集VPC实例
func (w *collectResult) describeVpcInstances(request *vpcModel.ListVpcsRequest, client *vpc.VpcClient,
	pageNumber, pageSize *int32) {
	request.Limit = pageSize
	response, err := client.ListVpcs(request)
	if err != nil {
		logger.Error("调用client.ListVpcs()出错：" + err.Error())
		return
	}

	total := tea.Int32Value(&response.PageInfo.CurrentCount)
	if total > 0 {
		var instances []map[string]interface{}
		for _, instance := range *response.Vpcs {
			// struct转化为map
			insMap := structs.Map(instance)
			// 格式化数据
			instances = append(instances, w.formatInstanceData(insMap))
		}
		// 采集的实例
		w.Instances = append(w.Instances, instances...)

		/* page := tea.Int32Value(pageNumber)
		size := tea.Int32Value(pageSize)
		if total > page*size {
			w.describeVpcInstances(request, client, pageNumber, request.Limit)
		} */
	}
}

// 采集NAT实例
func (w *collectResult) describeNatInstances(request *natModel.ListNatGatewaysRequest, client *nat.NatClient,
	pageNumber, pageSize *int32) {
	request.Limit = pageSize
	response, err := client.ListNatGateways(request)
	if err != nil {
		logger.Error("调用client.ListNatGateways()出错：" + err.Error())
		return
	}

	var instances []map[string]interface{}
	for _, instance := range *response.NatGateways {
		// struct转化为map
		insMap := structs.Map(instance)
		// 格式化数据
		instances = append(instances, w.formatInstanceData(insMap))
	}
	// 采集的实例
	w.Instances = append(w.Instances, instances...)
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
		if value, ok := insMap["RegionId"]; ok {
			data["RegionId"] = value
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
