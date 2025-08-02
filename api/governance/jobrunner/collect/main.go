package collect

import (
	"errors"
	"fmt"
	"math"
	"net/http"
	"os"
	"strings"
	"time"

	"Micro/plugin/errno"
	"Micro/plugin/logger"
	"Micro/v"
	"cmdb/api/governance/jobrunner/collect/alicloud"
	"cmdb/api/governance/jobrunner/collect/config"
	"cmdb/api/governance/jobrunner/collect/huaweicloud"
	"cmdb/model/governance"
	"cmdb/orm"

	"github.com/gin-gonic/gin"
)

type SafeConfig struct {
	C *config.CollectConfig
}

type Job struct {
	StrategyId int
	EntryId    int
}

type collectTask struct {
	ID            int                      `json:"id"`
	Type          string                   `json:"type"`
	StrategyId    int                      `json:"strategyId"`
	EntryId       int                      `json:"entryId"`
	CollectorId   int                      `json:"collectorId"`
	CollectorName string                   `json:"collectorName"`
	ModelId       int                      `json:"modelId"`
	ModelName     string                   `json:"modelName"`
	Operator      string                   `json:"operator"`
	InstanceIds   []int                    `json:"instanceIds"`
	Instances     []map[string]interface{} `json:"instances"`
	Scope         string                   `json:"scope"`
	Total         int                      `json:"total"`

	CollectorIds []int `json:"collectorIds"` // 扫描录入或手动执行时
}

func (j Job) Run() {
	cronCollect(j.StrategyId, j.EntryId)
}

// 定时采集
func cronCollect(strategyId, entryId int) (err error) {
	var t = collectTask{
		Type:       "cron",
		StrategyId: strategyId,
		EntryId:    entryId,
		Operator:   "cron(自动)",
	}
	err = t.doCollect()

	return
}

// 扫描录入
func ScanCollect(c *gin.Context, strategyId, collectorId int, instances []map[string]interface{}) (taskId int, err error) {
	var t = collectTask{
		Type:         "scan",
		StrategyId:   strategyId,
		CollectorId:  collectorId,
		Operator:     fmt.Sprintf("%s(%s)", c.GetString("username"), c.GetString("nickname")),
		Instances:    instances,
		CollectorIds: []int{collectorId},
	}
	err = t.doCollect()
	taskId = t.ID

	return
}

// 手动执行
func ManualCollect(c *gin.Context) {
	var body struct {
		// 采集策略ID
		StrategyId int `json:"strategyId"`
		// 资源模型ID
		ModelId int `json:"modelId"`
		// 采集器
		CollectorIds []int `json:"collectorIds"`
		// 指定实例ID
		InstanceIds []int `json:"instanceIds"`
		// 指定采集范围
		Scope struct {
			Type     string `json:"type"`
			Relation string `json:"relation"`
			Rules    []struct {
				Key   []interface{} `json:"key"`
				Expr  string        `json:"expr"`
				Value interface{}   `json:"value"`
			} `json:"rules"`
		} `json:"scope"`
	}
	if err := c.Bind(&body); err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	if body.StrategyId == 0 && body.ModelId == 0 {
		errno.Abort(v.ErrBind, errors.New("采集策略ID（strategyId）和资源模型ID（modelId）不能同时为空"), c)
		return
	}

	var scope string
	if body.Scope.Type == "custom" {
		var rules []string
		for _, rule := range body.Scope.Rules {
			var value string
			switch vv := rule.Value.(type) {
			case string:
				value = vv
			case []interface{}:
				var values []string
				for _, v := range vv {
					values = append(values, v.(string))
				}
				value = strings.Join(values, "','")
			}

			switch rule.Expr {
			case "=", "!=":
				rules = append(rules, fmt.Sprintf("meta->>'%s' %s '%s'", rule.Key[1], rule.Expr, value))
			case "in", "not in":
				rules = append(rules, fmt.Sprintf("meta->>'%s' %s ('%s')", rule.Key[1], rule.Expr, value))
			}
		}

		scope = strings.Join(rules, fmt.Sprintf(" %s ", body.Scope.Relation))
	}

	var t = collectTask{
		Type:         "manual",
		StrategyId:   body.StrategyId,
		ModelId:      body.ModelId,
		InstanceIds:  body.InstanceIds,
		Scope:        scope,
		Operator:     fmt.Sprintf("%s(%s)", c.GetString("username"), c.GetString("nickname")),
		CollectorIds: body.CollectorIds,
	}
	if err := t.doCollect(); err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	var res = struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	}{
		Code:    20000,
		Message: "OK",
	}

	c.JSON(http.StatusOK, res)
}

// 初始化采集任务
func (t *collectTask) New(collector *config.Collector) (task governance.CollectTask, err error) {
	task = governance.CollectTask{
		Type:          t.Type,
		StrategyId:    t.StrategyId,
		EntryId:       t.EntryId,
		CollectorId:   collector.ID,
		CollectorName: collector.Name,
		ModelId:       t.ModelId,
		ModelName:     t.ModelName,
		Total:         len(collector.Instances),
		StartedAt:     time.Now(),
		State:         "collecting",
		CreatedBy:     t.Operator,
	}
	if err := orm.DB.Create(&task).Error; err != nil {
		return task, errors.New("采集任务创建失败：" + err.Error())
	}

	return
}

// 采集
func (t *collectTask) doCollect() (err error) {
	cfg := config.Init()
	if t.StrategyId == 0 {
		var m governance.CollectStrategy
		if err = orm.DB.Where(&governance.CollectStrategy{ModelId: t.ModelId}).First(&m).Error; err != nil {
			err = errors.New(fmt.Sprintf("获取资源模型(id:%d)对应的采集策略失败：%s", t.ModelId, err.Error()))
			return
		}
		t.StrategyId = m.ID
	}
	t.ModelId, t.ModelName, err = cfg.LoadStrategy(t.StrategyId)
	if err != nil {
		err = errors.New("采集策略加载失败：" + err.Error())
		return
	}

	// 获取collector配置
	isScan := t.Type == "scan"
	if err = cfg.LoadCollectors(t.ModelId, t.CollectorIds, t.InstanceIds, t.Instances, t.Scope, isScan); err != nil {
		err = errors.New("采集器配置加载失败：" + err.Error())
		return
	}

	// 同步K8S资源
	if len(cfg.K8Ss) > 0 {
		t.syncK8S(cfg)
	}

	// 同步阿里云资源
	if len(cfg.Aliclouds) > 0 {
		t.syncAlicloud(cfg)
	}

	// 同步华为云资源
	if len(cfg.Huaweiclouds) > 0 {
		t.syncHuaweicloud(cfg)
	}

	// 常规采集
	if len(cfg.Routines) > 0 {
		t.routineCollect(cfg)
	}

	return
}

// K8S数据同步
func (t *collectTask) syncK8S(cfg *config.CollectConfig) {
	for _, collector := range cfg.K8Ss {
		// 创建任务
		task, err := t.New(collector)
		if err != nil {
			logger.Error(err.Error())
			continue
		}

		// 异步获取采集结果并入库
		go func(collector *config.Collector) {
			// 同步数据
			accountKey := fmt.Sprintf("%d:%d", t.ModelId, collector.ID)
			account := cfg.Account[accountKey]
			switch collector.Way {
			case "cluster":
				regions := collector.Input["regions"].Value.([]interface{})
				task.Succeeded, task.Failed, err = alicloud.Collect(collector.Way, task.ID,
					t.ModelId, collector.ID, regions, account, cfg.Mappings[collector.ID], cfg.Defaults)
			}

			task.Total = task.Succeeded + task.Failed
			task.Duration = int(math.Floor(time.Now().Sub(task.StartedAt).Seconds() + 0.5))
			if err != nil {
				task.State = "failed"
			} else {
				task.State = "finished"
			}
			if err := orm.DB.Save(&task).Error; err != nil {
				logger.Error(fmt.Sprintf("更新采集任务(ID:%d)结果失败：%s", task.ID, err.Error()))
			}
		}(collector)
	}
}

// 阿里云数据同步
func (t *collectTask) syncAlicloud(cfg *config.CollectConfig) {
	for _, collector := range cfg.Aliclouds {
		// 创建任务
		task, err := t.New(collector)
		if err != nil {
			logger.Error(err.Error())
			continue
		}

		// 异步获取采集结果并入库
		go func(collector *config.Collector) {
			// 同步数据
			accountKey := fmt.Sprintf("%d:%d", t.ModelId, collector.ID)
			account := cfg.Account[accountKey]
			switch collector.Way {
			case "ecs", "ecs_disk", "drds", "rds", "slb", "redis", "eip", "vpc", "nat", "vswitch":
				regions := collector.Input["regions"].Value.([]interface{})
				task.Succeeded, task.Failed, err = alicloud.Collect(collector.Way, task.ID,
					t.ModelId, collector.ID, regions, account, cfg.Mappings[collector.ID], cfg.Defaults)
			case "cdn", "resourcemanager", "oss":
				task.Succeeded, task.Failed, err = alicloud.Collect(collector.Way, task.ID,
					t.ModelId, collector.ID, nil, account, cfg.Mappings[collector.ID], cfg.Defaults)
			case "ecs_disk_count": // ECS磁盘大小
				task.Succeeded, task.Failed, err = alicloud.SyncEcsDiskCount(task.ID, t.ModelId,
					collector.ID, account, cfg.Mappings[collector.ID], cfg.Defaults, collector.Scope)
			case "drds_database": // DRDS业务库
				instanceId := collector.Input["instanceId"].Value.(string)
				task.Succeeded, task.Failed, err = alicloud.SyncDrdsDatabase(task.ID, t.ModelId,
					collector.ID, collector.Scope, instanceId, account, cfg.Mappings[collector.ID], cfg.Defaults)
			case "rds_resource_usage": // RDS空间利用信息
				instanceId := collector.Input["instanceId"].Value.(string)
				task.Succeeded, task.Failed, err = alicloud.SyncRdsResourceUsage(task.ID, t.ModelId,
					collector.ID, collector.Scope, instanceId, account, cfg.Mappings[collector.ID], cfg.Defaults)
			case "rds_database": // RDS业务库
				instanceId := collector.Input["instanceId"].Value.(string)
				task.Succeeded, task.Failed, err = alicloud.SyncRdsDatabase(task.ID, t.ModelId,
					collector.ID, collector.Scope, instanceId, account, cfg.Mappings[collector.ID], cfg.Defaults)
			case "drds_whitelist": // DRDS白名单
				instanceId := collector.Input["instanceId"].Value.(string)
				task.Succeeded, task.Failed, err = alicloud.SyncDrdsWhitelist(task.ID, t.ModelId,
					collector.ID, collector.Scope, instanceId, account, cfg.Mappings[collector.ID], cfg.Defaults)
			case "rds_whitelist": // RDS白名单
				instanceId := collector.Input["instanceId"].Value.(string)
				task.Succeeded, task.Failed, err = alicloud.SyncRdsWhitelist(task.ID, t.ModelId,
					collector.ID, collector.Scope, instanceId, account, cfg.Mappings[collector.ID], cfg.Defaults)
			}

			task.Total = task.Succeeded + task.Failed
			task.Duration = int(math.Floor(time.Now().Sub(task.StartedAt).Seconds() + 0.5))
			if err != nil {
				task.State = "failed"
			} else {
				task.State = "finished"
			}
			if err := orm.DB.Save(&task).Error; err != nil {
				logger.Error(fmt.Sprintf("更新采集任务(ID:%d)结果失败：%s", task.ID, err.Error()))
			}
		}(collector)
	}
}

// 华为云数据同步
func (t *collectTask) syncHuaweicloud(cfg *config.CollectConfig) {
	for _, collector := range cfg.Huaweiclouds {
		// 创建任务
		task, err := t.New(collector)
		if err != nil {
			logger.Error(err.Error())
			continue
		}

		// 异步获取采集结果并入库
		go func(collector *config.Collector) {
			// 同步数据
			accountKey := fmt.Sprintf("%d:%d", t.ModelId, collector.ID)
			account := cfg.Account[accountKey]
			switch collector.Way {
			case "ecs", "ddm", "rds", "elb", "dcs", "vpc", "nat":
				regions := collector.Input["regions"].Value.([]interface{})
				task.Succeeded, task.Failed, err = huaweicloud.Collect(collector.Way, task.ID,
					t.ModelId, collector.ID, regions, account, cfg.Mappings[collector.ID], cfg.Defaults)
			}

			task.Total = task.Succeeded + task.Failed
			task.Duration = int(math.Floor(time.Now().Sub(task.StartedAt).Seconds() + 0.5))
			if err != nil {
				task.State = "failed"
			} else {
				task.State = "finished"
			}
			if err := orm.DB.Save(&task).Error; err != nil {
				logger.Error(fmt.Sprintf("更新采集任务(ID:%d)结果失败：%s", task.ID, err.Error()))
			}
		}(collector)
	}
}

// 常规采集
func (t *collectTask) routineCollect(cfg *config.CollectConfig) {
	for _, collector := range cfg.Routines {
		// 创建任务
		task, err := t.New(collector)
		if err != nil {
			logger.Error(err.Error())
			continue
		}
		t.ID = task.ID

		// 异步获取采集结果并入库
		go func(collector *config.Collector) {
			succeeded, failed := execute(t.ID, t.ModelId, cfg, collector)
			task.Duration = int(math.Floor(time.Now().Sub(task.StartedAt).Seconds() + 0.5))
			task.Succeeded = succeeded
			task.Failed = failed
			if task.Succeeded+task.Failed == task.Total {
				task.State = "finished"
			} else {
				task.State = "abnormal"
			}
			// 删除脚本文件
			if collector.ScriptFile != "" {
				os.Remove(collector.ScriptFile)
			}
			/* for _, routine := range cfg.Routines {
				if routine.ScriptFile != "" {
					os.Remove(routine.ScriptFile)
				}
			} */
			// 更新任务
			if err := orm.DB.Save(&task).Error; err != nil {
				logger.Error(fmt.Sprintf("采集任务(ID:%d)结果更新失败：%s", t.ID, err.Error()))
			}
		}(collector)
	}
}
