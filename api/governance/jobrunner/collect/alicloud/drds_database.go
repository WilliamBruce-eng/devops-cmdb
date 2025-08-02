package alicloud

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"regexp"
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
type drdsDatabaseResult struct {
	Database []*drds20190123.DescribeDrdsDBsResponseBodyDataDb `json:"Database"` // 阿里云API返回的业务库列表

	// 已录入CMDB的业务库列表：{"drdsInstanceId:dbname": xxx}
	DatabaseInstances map[string]map[string]interface{} `json:"DatabaseInstances"`

	TaskId          int                           `json:"TaskId"`          // 任务ID
	DatabaseModelId int                           `json:"DatabaseModelId"` // 业务库模型ID
	DrdsModelId     int                           `json:"DrdsModelId"`     // DRDS模型ID
	DrdsInstanceId  int                           `json:"DrdsInstanceId"`  // cmdb中DRDS实例ID
	RelationId      int                           `json:"RelationId"`      // DRDS与业务库关联关系ID
	IsSource        bool                          `json:"IsSource"`        // source
	CollectorId     int                           `json:"CollectorId"`     // 采集器ID
	KV              map[string]config.FieldConfig `json:"kv"`              // 业务库映射关系
	Defaults        map[string]interface{}        `json:"defaults"`        // 默认值
	DbNameKey       string                        `json:"DbNameKey"`       // DbName对应的key

	StartedAt time.Time `json:"started_at"` // 开始时间
	Succeeded int       `json:"succeeded"`  // 入库成功数
	Failed    int       `json:"failed"`     // 入库失败数
}

func SyncDrdsDatabase(taskId, modelId, collectorId int, scope, instanceId string, account config.Account,
	kv map[string]config.FieldConfig, dm map[string]interface{}) (succeeded, failed int, err error) {
	var ml []resource.Instance
	if err = orm.DB.Model(&resource.Instance{}).Where(scope).Find(&ml).Error; err != nil {
		return
	}

	if len(ml) == 0 {
		return
	}

	var w = &drdsDatabaseResult{
		TaskId:          taskId,
		DatabaseModelId: modelId,
		CollectorId:     collectorId,
		KV:              kv,
		Defaults:        dm,
		StartedAt:       time.Now(),
	}

	// 获取DbName对应的key
	for k, v := range kv {
		if v.Fields[0] == "DbName" {
			w.DbNameKey = k
			break
		}
	}

	// 获取rds模型ID
	w.DrdsModelId = ml[0].ModelId

	// 业务库与DRDS关联关系
	isSource, relationId, err := config.GetRelation(modelId, w.DrdsInstanceId)
	if err != nil {
		return
	}
	w.RelationId = relationId
	w.IsSource = isSource

	client, err := alicloud.NewDrdsClient(&account.AccessKeyId, &account.AccessKeySecret)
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

		regionId := "cn-hangzhou"
		if value, ok := meta["RegionId"]; ok {
			regionId = value.(string)
		}

		var dbInstanceId string
		if value, ok := meta[instanceId]; ok {
			dbInstanceId = value.(string)
		} else {
			logger.Error(errors.New(fmt.Sprintf("实例（%v）DrdsInstanceId为空", m.Meta)))
			continue
		}

		var request = &drds20190123.DescribeDrdsDBsRequest{
			DrdsInstanceId: &dbInstanceId,
			RegionId:       &regionId,
		}

		w.DrdsInstanceId = m.ID
		response, err1 := client.DescribeDrdsDBs(request)
		if err1 != nil {
			logger.Error("调用client.DescribeDrdsDBs()出错：" + err1.Error())
			var cr = governance.CollectResult{
				TaskId:      w.TaskId,
				CollectorId: w.CollectorId,
				ModelId:     m.ModelId,
				InstanceId:  m.ID,
				State:       "failed",
				StartedAt:   w.StartedAt,
				Duration:    int(math.Floor(time.Now().Sub(w.StartedAt).Seconds() + 0.5)),
			}
			objective := map[string]interface{}{
				"ID": w.DrdsInstanceId,
			}
			cr.Objective, _ = json.Marshal(objective)
			if err := orm.DB.Create(&cr).Error; err != nil {
				w.Failed += 1
				logger.Error("采集数据入库失败：" + err.Error())
			}
			continue
		}
		w.Database = response.Body.Data.Db
		// 格式化采集数据并入库
		w.storeDrdsDatabase(ci)
	}

	return w.Succeeded, w.Failed, nil
}

func (m *drdsDatabaseResult) describeDrdsDatabase(request *drds20190123.DescribeDrdsDBsRequest, client *drds20190123.Client,
	kv map[string]config.FieldConfig, dm map[string]interface{}, ci *compare.CompareInstance) {
	response, err := client.DescribeDrdsDBs(request)
	if err != nil {
		logger.Error("调用client.DescribeDrdsDBs()出错：" + err.Error())
		return
	}
	m.Database = response.Body.Data.Db

	m.storeDrdsDatabase(ci)

	/* // 获取已录入的业务库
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
		m.DatabaseInstances = make(map[string]map[string]interface{})
		for _, instance := range instances {
			var meta map[string]interface{}
			json.Unmarshal(instance.Meta, &meta)
			meta["id"] = instance.ID

			key := fmt.Sprintf("%d:%v", m.DrdsInstanceId, meta[m.DbNameKey])
			m.DatabaseInstances[key] = meta
		}

		m.storeDrdsDatabase()
	} */
}

// 格式化数据并入库
func (m *drdsDatabaseResult) storeDrdsDatabase(ci *compare.CompareInstance) {
	for _, db := range m.Database {
		if ok, _ := regexp.Match(`_[\d]{4}$`, []byte(tea.StringValue(db.DbName))); ok {
			// 跳过名称后缀类似于_0001（下划线+4为数字）的实例
			continue
		}

		// 格式化数据
		new := m.formatDatabase(db)

		// 采集数据入库
		meta, _ := json.Marshal(new)
		var cr = governance.CollectResult{
			TaskId:             m.TaskId,
			CollectorId:        m.CollectorId,
			ModelId:            m.DatabaseModelId,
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
		// 数据比对
		go compare.CompareResult(cr, ci)

		/* key := fmt.Sprintf("%d:%s", m.DrdsInstanceId, tea.StringValue(db.DbName))
		if old, ok := m.DatabaseInstances[key]; ok {
			// 比对更新
			if compares, sets := compareData(old, new); len(compares) > 0 {
				comp, _ := json.Marshal(compares)
				instanceId := old["id"].(int)
				var cm = governance.CollectMediate{
					TaskId:      m.TaskId,
					ModelId:    m.DatabaseModelId,
					InstanceId: instanceId,
					Data:       comp,
				}

				// 更新实例数据
				if err := updateInstance(instanceId, sets); err != nil {
					cm.State = "failed"
					cm.Message = err.Error()
				}

				// 比对结果入库
				if err := orm.DB.Create(&cm).Error; err != nil {
					logger.Error("采集数据比对结果入库失败：" + err.Error())
				}
			}

		} else {
			// 新增
			// 开启事务
			tx := orm.DB.Begin()

			// 创建实例
			mb, _ := json.Marshal(new)
			var w = resource.Instance{
				ModelId: m.DatabaseModelId,
				Meta:    mb,
			}
			if err := tx.Create(&w).Error; err != nil {
				tx.Rollback()
				logger.Error(fmt.Sprintf("创建实例业务库出错。数据：%v；错误信息：%s", new, err.Error()))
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
				logger.Error(fmt.Sprintf("创建实例与业务库关联关系出错。数据：%v；错误信息：%s", r, err.Error()))
			}

			tx.Commit()
		} */
	}
}

// 格式化业务库数据
func (m *drdsDatabaseResult) formatDatabase(db *drds20190123.DescribeDrdsDBsResponseBodyDataDb) (data map[string]interface{}) {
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
