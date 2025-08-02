package alicloud

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"sync"
	"time"

	"Micro/plugin/logger"
	"cmdb/api/cloud/alicloud"
	"cmdb/api/governance/jobrunner/collect/compare"
	"cmdb/api/governance/jobrunner/collect/config"
	"cmdb/model/governance"
	"cmdb/model/resource"
	"cmdb/orm"

	ecs20140526 "github.com/alibabacloud-go/ecs-20140526/client"
	"github.com/alibabacloud-go/tea/tea"
)

// 扫描结果（记录扫描到的实例列表）
type ecsDiskResultCount struct {
	Disk []*ecs20140526.DescribeDisksResponseBodyDisksDisk `json:"Database"` // 阿里云API返回的业务库列表

	TaskId       int                           `json:"TaskId"`       // 任务ID
	EcsModelId   int                           `json:"EcsModelId"`   // ECS模型ID
	InstanceId   int                           `json:"InstanceId"`   // cmdb中ECS实例ID
	InstanceMeta map[string]interface{}        `json:"InstanceMeta"` // cmdb中ECS实例数据
	CollectorId  int                           `json:"CollectorId"`  // 采集器ID
	KV           map[string]config.FieldConfig `json:"kv"`           // 映射关系
	Defaults     map[string]interface{}        `json:"defaults"`     // 默认值

	StartedAt time.Time `json:"started_at"` // 开始时间
	Succeeded int       `json:"succeeded"`  // 入库成功数
	Failed    int       `json:"failed"`     // 入库失败数
}

func SyncEcsDiskCount(taskId, modelId, collectorId int, account config.Account, kv map[string]config.FieldConfig,
	dm map[string]interface{}, scope string) (succeeded, failed int, err error) {
	var ml []resource.Instance
	if err = orm.DB.Where(&resource.Instance{ModelId: modelId}).Where(scope).Find(&ml).Error; err != nil {
		return
	}

	if len(ml) == 0 {
		return
	}

	var w = &ecsDiskResultCount{
		TaskId:      taskId,
		CollectorId: collectorId,
		KV:          kv,
		Defaults:    dm,
		StartedAt:   time.Now(),
	}

	// 获取ecs模型ID
	w.EcsModelId = ml[0].ModelId

	client, err := alicloud.NewEcsClient(&account.AccessKeyId, &account.AccessKeySecret)
	if err != nil {
		return
	}

	var ci = &compare.CompareInstance{
		InstancesData: sync.Map{},
		IpKeys:        sync.Map{},
		Defaults:      sync.Map{},
		StatsData:     sync.Map{},
	}

	for _, m := range ml {
		var meta map[string]interface{}
		json.Unmarshal(m.Meta, &meta)
		meta["id"] = m.ID

		regionId := "cn-hangzhou"
		if value, ok := meta["RegionId"]; ok {
			regionId = value.(string)
		}

		var instanceId string
		if value, ok := meta[alicloud.InstanceIdKeyMap["ecs"].([]string)[1]]; ok {
			instanceId = value.(string)
		} else {
			logger.Error(errors.New(fmt.Sprintf("实例（%v）InstanceId为空", m.Meta)))
			continue
		}

		var request = &ecs20140526.DescribeDisksRequest{
			InstanceId: &instanceId,
			RegionId:   &regionId,
		}

		w.InstanceId = m.ID
		w.InstanceMeta = meta
		response, err1 := client.DescribeDisks(request)
		if err1 != nil {
			logger.Error("调用client.DescribeDisks()出错：" + err1.Error())
			var cr = governance.CollectResult{
				TaskId:      w.TaskId,
				CollectorId: w.CollectorId,
				ModelId:     w.EcsModelId,
				InstanceId:  w.InstanceId,
				State:       "failed",
				StartedAt:   w.StartedAt,
				Duration:    int(math.Floor(time.Now().Sub(w.StartedAt).Seconds() + 0.5)),
			}
			objective := map[string]interface{}{
				"ID": w.InstanceId,
			}
			cr.Objective, _ = json.Marshal(objective)
			if err := orm.DB.Create(&cr).Error; err != nil {
				w.Failed += 1
				logger.Error("采集数据入库失败：" + err.Error())
			}
			continue
		}
		w.Disk = response.Body.Disks.Disk
		// 格式化采集数据并入库
		w.storeEcsDisk(ci)
	}

	return w.Succeeded, w.Failed, nil
}

// 格式化数据并入库
func (m *ecsDiskResultCount) storeEcsDisk(ci *compare.CompareInstance) {
	// 计算系统盘和数据盘大小
	var systemDisk int32
	var dataDisk int32
	for _, disk := range m.Disk {
		switch tea.StringValue(disk.Type) {
		case "system":
			systemDisk += tea.Int32Value(disk.Size)
		case "data":
			dataDisk += tea.Int32Value(disk.Size)
		}
	}
	count := map[string]interface{}{
		"SystemDisk": systemDisk,
		"DataDisk":   dataDisk,
	}

	// 格式化数据
	new := m.formatDatabase(count)

	// 采集数据入库
	meta, _ := json.Marshal(new)
	var cr = governance.CollectResult{
		TaskId:      m.TaskId,
		CollectorId: m.CollectorId,
		ModelId:     m.EcsModelId,
		InstanceId:  m.InstanceId,
		Data:        meta,
		State:       "succeeded",
		StartedAt:   m.StartedAt,
		Duration:    int(math.Floor(time.Now().Sub(m.StartedAt).Seconds() + 0.5)),
	}
	objective := map[string]interface{}{
		"ID": m.InstanceId,
	}
	cr.Objective, _ = json.Marshal(objective)
	if err := orm.DB.Create(&cr).Error; err != nil {
		m.Failed += 1
		logger.Error("采集数据入库失败：" + err.Error())
	} else {
		m.Succeeded += 1
	}

	// 数据比对
	go compare.CompareResult(cr, ci)
}

// 格式化数据
func (m *ecsDiskResultCount) formatDatabase(count map[string]interface{}) (data map[string]interface{}) {
	data = make(map[string]interface{})

	// 循环获取自动采集字段并转换赋值
	for k, v := range m.KV {
		// 默认值赋值
		for defK, defV := range m.Defaults {
			if k == defK {
				data[k] = defV
			}
		}
		// 采集值处理
		config.ValueFormatter(count, k, v, data)
	}

	return
}
