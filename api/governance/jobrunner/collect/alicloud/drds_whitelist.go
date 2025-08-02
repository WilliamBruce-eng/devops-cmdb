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

	drds20190123 "github.com/alibabacloud-go/drds-20190123/client"
	"github.com/alibabacloud-go/tea/tea"
	"github.com/gqcn/structs"
)

// 扫描结果（记录扫描到的实例列表）
type drdsWhitelistResult struct {
	IpWhiteList *drds20190123.DescribeDrdsDBIpWhiteListResponseBodyIpWhiteList `json:"Database"` // 阿里云API返回的白名单列表

	// 已录入CMDB的白名单列表：{"drdsInstanceId:dbname": xxx}
	IpWhiteListInstances map[string]map[string]interface{} `json:"IpWhiteListInstances"`

	TaskId         int                           `json:"TaskId"`         // 任务ID
	IpWhiteModelId int                           `json:"IpWhiteModelId"` // 白名单模型ID
	DrdsModelId    int                           `json:"DrdsModelId"`    // DRDS模型ID
	DrdsInstanceId int                           `json:"DrdsInstanceId"` // cmdb中DRDS实例ID
	RelationId     int                           `json:"RelationId"`     // DRDS与白名单关联关系ID
	IsSource       bool                          `json:"IsSource"`       // source
	CollectorId    int                           `json:"CollectorId"`    // 采集器ID
	KV             map[string]config.FieldConfig `json:"kv"`             // 白名单映射关系
	Defaults       map[string]interface{}        `json:"defaults"`       // 默认值
	DbNameKey      string                        `json:"DbNameKey"`      // DbName对应的key

	StartedAt time.Time `json:"started_at"` // 开始时间
	Succeeded int       `json:"succeeded"`  // 入库成功数
	Failed    int       `json:"failed"`     // 入库失败数
}

func SyncDrdsWhitelist(taskId, modelId, collectorId int, scope, instanceId string, account config.Account,
	kv map[string]config.FieldConfig, dm map[string]interface{}) (succeeded, failed int, err error) {
	var ml []resource.Instance
	if err = orm.DB.Model(&resource.Instance{}).Where(scope).Find(&ml).Error; err != nil {
		return
	}

	if len(ml) == 0 {
		return
	}

	var w = &drdsWhitelistResult{
		TaskId:         taskId,
		IpWhiteModelId: modelId,
		CollectorId:    collectorId,
		KV:             kv,
		Defaults:       dm,
		StartedAt:      time.Now(),
	}

	var ci = &compare.CompareInstance{
		InstancesData: sync.Map{},
		IpKeys:        sync.Map{},
		Defaults:      sync.Map{},
		StatsData:     sync.Map{},
	}

	// 获取DbName对应的key
	for k, v := range kv {
		if v.Fields[0] == "DbName" {
			w.DbNameKey = k
			break
		}
	}

	// 获取drds模型ID
	w.DrdsModelId = ml[0].ModelId

	// 白名单与DRDS关联关系
	isSource, relationId, err := config.GetRelation(modelId, w.DrdsModelId)
	if err != nil {
		return
	}
	w.RelationId = relationId
	w.IsSource = isSource

	client, err := alicloud.NewDrdsClient(&account.AccessKeyId, &account.AccessKeySecret)
	if err != nil {
		return
	}

	for _, m := range ml {
		var meta map[string]interface{}
		json.Unmarshal(m.Meta, &meta)
		fmt.Println("meta", meta)

		var dbInstanceId string
		if value, ok := meta[instanceId]; ok {
			dbInstanceId = value.(string)
		} else {
			logger.Error(errors.New(fmt.Sprintf("实例（%v）DrdsInstanceId为空", m.Meta)))
			continue
		}
		/* var dbName string
		if value, ok := meta[instanceId]; ok {
			dbInstanceId = value.(string)
		} else {
			logger.Error(errors.New(fmt.Sprintf("实例（%v）DrdsInstanceId为空", m.Meta)))
			continue
		} */

		dbInstanceId = "drdshbga78yocsxy"
		dbName := "taxtask"

		var request = &drds20190123.DescribeDrdsDBIpWhiteListRequest{
			DrdsInstanceId: &dbInstanceId,
			DbName:         &dbName,
		}

		w.DrdsInstanceId = m.ID
		w.describeDrdsIpWhitelist(request, client, kv, dm, ci)
	}

	return w.Succeeded, w.Failed, nil
}

func (m *drdsWhitelistResult) describeDrdsIpWhitelist(request *drds20190123.DescribeDrdsDBIpWhiteListRequest, client *drds20190123.Client,
	kv map[string]config.FieldConfig, dm map[string]interface{}, ci *compare.CompareInstance) {
	response, err := client.DescribeDrdsDBIpWhiteList(request)
	fmt.Println("response", response)
	if err != nil {
		logger.Error("调用client.DescribeDrdsDBIpWhiteList()出错：" + err.Error())
		return
	}
	m.IpWhiteList = response.Body.IpWhiteList
	// 格式化采集数据并入库
	m.storeDrdsIpWhitelist(ci)

	/* // 获取已录入的白名单
	var instances []resource.Instance
	var sel string
	var where string
	if m.IsSource {
		sel = "source"
		where = fmt.Sprintf("relation = %d and target = %d", m.RelationId, m.DrdsInstanceId)
	} else {
		sel = "target"
		where = fmt.Sprintf("relation = %d and source = %d", m.RelationId, m.DrdsInstanceId)
	}
	var sql = fmt.Sprintf(`select id,meta from cmdb_instances where id in
		(select %s from cmdb_instance_relations where %s)`, sel, where)
	if err := orm.DB.Raw(sql).Scan(&instances).Error; err != nil {
		logger.Error(err.Error())
	} else {
		m.IpWhiteListInstances = make(map[string]map[string]interface{})
		for _, instance := range instances {
			var meta map[string]interface{}
			json.Unmarshal(instance.Meta, &meta)
			meta["id"] = instance.ID

			key := fmt.Sprintf("%d:%v", m.DrdsInstanceId, meta[m.DbNameKey])
			m.IpWhiteListInstances[key] = meta
		}

		m.storeDrdsIpWhitelist(ci)
	} */
}

// 格式化数据并入库
func (m *drdsWhitelistResult) storeDrdsIpWhitelist(ci *compare.CompareInstance) {
	for _, ip := range m.IpWhiteList.Ip {
		// 格式化数据
		new := make(map[string]interface{})

		// 采集数据入库
		meta, _ := json.Marshal(new)
		var cr = governance.CollectResult{
			TaskId:             m.TaskId,
			CollectorId:        m.CollectorId,
			ModelId:            m.IpWhiteModelId,
			RelationModelId:    m.DrdsModelId,
			RelationInstanceId: m.DrdsInstanceId,
			Data:               meta,
			State:              "succeeded",
			StartedAt:          m.StartedAt,
			Duration:           int(math.Floor(time.Now().Sub(m.StartedAt).Seconds() + 0.5)),
		}
		objective := map[string]interface{}{
			"ID": m.DrdsInstanceId,
		}
		cr.Objective, _ = json.Marshal(objective)
		if err := orm.DB.Create(&cr).Error; err != nil {
			m.Failed += 1
			logger.Error("采集数据入库失败：" + err.Error())
		} else {
			m.Succeeded += 1
		}

		key := fmt.Sprintf("%d:%s", m.DrdsInstanceId, tea.StringValue(ip))
		if _, ok := m.IpWhiteListInstances[key]; ok {
			// 数据比对
			go compare.CompareResult(cr, ci)

		} else {
			// 新增
			// 开启事务
			tx := orm.DB.Begin()

			// 创建实例
			mb, _ := json.Marshal(new)
			var w = resource.Instance{
				ModelId: m.IpWhiteModelId,
				Meta:    mb,
			}
			if err := tx.Create(&w).Error; err != nil {
				tx.Rollback()
				logger.Error(fmt.Sprintf("创建实例白名单出错。数据：%v；错误信息：%s", new, err.Error()))
			}

			// 创建关联关系
			var r = resource.InstanceRelation{
				Relation: m.RelationId,
			}
			if m.IsSource {
				r.Source = w.ID
				r.Target = m.DrdsInstanceId
			} else {
				r.Source = m.DrdsInstanceId
				r.Target = w.ID
			}
			if err := tx.Create(&r).Error; err != nil {
				tx.Rollback()
				logger.Error(fmt.Sprintf("创建实例与白名单关联关系出错。数据：%v；错误信息：%s", r, err.Error()))
			}

			tx.Commit()
		}
	}
}

// 格式化白名单数据
func (m *drdsWhitelistResult) formatDatabase(white *drds20190123.DescribeDrdsDBIpWhiteListResponseBodyIpWhiteList) (data map[string]interface{}) {
	data = make(map[string]interface{})

	// struct转化为map
	insMap := structs.Map(white)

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
