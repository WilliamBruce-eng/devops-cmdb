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

	rds20140815 "github.com/alibabacloud-go/rds-20140815/client"
	"github.com/gqcn/structs"
)

// 扫描结果（记录扫描到的实例列表）
type rdsResourceUsageResult struct {
	ResourceUsage *rds20140815.DescribeResourceUsageResponseBody `json:"Database"` // 阿里云API返回的业务库列表

	TaskId          int                           `json:"TaskId"`          // 任务ID
	DatabaseModelId int                           `json:"DatabaseModelId"` // 业务库模型ID
	RdsModelId      int                           `json:"RdsModelId"`      // RDS模型ID
	RdsInstanceId   int                           `json:"RdsInstanceId"`   // cmdb中RDS实例ID
	RelationId      int                           `json:"RelationId"`      // RDS与业务库关联关系ID
	IsSource        bool                          `json:"IsSource"`        // source
	CollectorId     int                           `json:"CollectorId"`     // 采集器ID
	KV              map[string]config.FieldConfig `json:"kv"`              // 业务库映射关系
	Defaults        map[string]interface{}        `json:"defaults"`        // 默认值

	StartedAt time.Time `json:"started_at"` // 开始时间
	Succeeded int       `json:"succeeded"`  // 入库成功数
	Failed    int       `json:"failed"`     // 入库失败数
}

func SyncRdsResourceUsage(taskId, modelId, collectorId int, scope, instanceId string, account config.Account,
	kv map[string]config.FieldConfig, dm map[string]interface{}) (succeeded, failed int, err error) {
	var ml []resource.Instance
	if err = orm.DB.Model(&resource.Instance{}).Where(scope).Find(&ml).Error; err != nil {
		return
	}

	if len(ml) == 0 {
		return
	}

	var w = &rdsResourceUsageResult{
		TaskId:      taskId,
		CollectorId: collectorId,
		KV:          kv,
		Defaults:    dm,
		StartedAt:   time.Now(),
	}

	// 获取rds模型ID
	w.RdsModelId = ml[0].ModelId

	client, err := alicloud.NewRdsClient(&account.AccessKeyId, &account.AccessKeySecret)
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

		var dbInstanceId string
		if value, ok := meta[instanceId]; ok {
			dbInstanceId = value.(string)
		} else {
			logger.Error(errors.New(fmt.Sprintf("SyncRdsResourceUsage()实例（%v）DBInstanceId为空", m.Meta)))
			continue
		}

		var request = &rds20140815.DescribeResourceUsageRequest{
			DBInstanceId: &dbInstanceId,
		}

		w.RdsInstanceId = m.ID
		w.describeRdsResourceUsage(request, client, kv, dm, ci)
	}

	return w.Succeeded, w.Failed, nil
}

func (m *rdsResourceUsageResult) describeRdsResourceUsage(request *rds20140815.DescribeResourceUsageRequest, client *rds20140815.Client,
	kv map[string]config.FieldConfig, dm map[string]interface{}, ci *compare.CompareInstance) {
	response, err := client.DescribeResourceUsage(request)
	if err != nil {
		logger.Error("调用client.DescribeResourceUsage()出错：" + err.Error())
		return
	}
	m.ResourceUsage = response.Body
	// 格式化采集数据并入库
	m.storeRdsResourceUsage(ci)
}

// 比对数据
func (m *rdsResourceUsageResult) storeRdsResourceUsage(ci *compare.CompareInstance) {
	// 格式化数据
	new := m.formatResourceUsage(m.ResourceUsage)

	// 采集数据入库
	meta, _ := json.Marshal(new)
	var cr = governance.CollectResult{
		TaskId:      m.TaskId,
		CollectorId: m.CollectorId,
		ModelId:     m.RdsModelId,
		InstanceId:  m.RdsInstanceId,
		Data:        meta,
		State:       "succeeded",
		StartedAt:   m.StartedAt,
		Duration:    int(math.Floor(time.Now().Sub(m.StartedAt).Seconds() + 0.5)),
	}
	objective := map[string]interface{}{
		"ID": m.RdsInstanceId,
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
func (m *rdsResourceUsageResult) formatResourceUsage(db *rds20140815.DescribeResourceUsageResponseBody) (data map[string]interface{}) {
	data = make(map[string]interface{})

	// struct转化为map
	insMap := structs.Map(db)

	// 循环获取自动采集字段并转换赋值
	for k, v := range m.KV {
		// 默认值赋值
		for defK, defV := range m.Defaults {
			if k == defK {
				data[k] = defV
			}
		}
		// 采集值处理
		config.ValueFormatter(insMap, k, v, data)
	}

	return
}
