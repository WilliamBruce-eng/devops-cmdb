package scan

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"Micro/plugin/errno"
	"Micro/plugin/logger"
	"Micro/v"
	"cmdb/api/governance/jobrunner/collect"
	"cmdb/model/governance"
	"cmdb/orm"

	"github.com/gin-gonic/gin"
)

func HandleResult(c *gin.Context) {
	var data struct {
		Instances []struct {
			TaskId int    `json:"task_id" binding:"required"` // 扫描记录ID
			Ip     string `json:"ip" binding:"required"`      // 扫描的IP
			Port   int    `json:"port" binding:"required"`    // 扫描的端口
			Model  int    `json:"model" binding:"required"`   // 资源模型ID
			Action string `json:"action" binding:"required"`  // 处理方式：录入cmdb、暂不处理；加入白名单
		} `json:"instances" binding:"required"`
		ImportConfig []struct {
			ModelId    int    `json:"model_id" binding:"required"`   // 资源模型ID
			ModelName  string `json:"model_name" binding:"required"` // 资源模型名称
			Collectors []struct {
				ID     int    `json:"id" binding:"required"`   // 采集器ID
				Name   string `json:"name" binding:"required"` // 采集器名称
				Params map[string]struct {
					Type  string `json:"type" binding:"required"`  // 参数值类型
					Value string `json:"value" binding:"required"` // 自定义参数值
				} `json:"params"` // 参数值配置
			} `json:"collectors" binding:"required"` // 采集器
		} `json:"import_config" binding:"required"` // 录入配置
	}

	if err := c.Bind(&data); err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	// { model_id|collector_id: instances }
	var models = make(map[string][]map[string]interface{})
	// { model_id: task_id }
	var tasks = make(map[int]int)

	for _, ins := range data.Instances {
		switch ins.Action {
		case "import": // 导入CMDB
			if err := orm.DB.Model(&governance.ScanResult{}).Where(&governance.ScanResult{ID: ins.TaskId}).
				Updates(map[string]interface{}{"model_id": ins.Model, "state": "importing"}).Error; err != nil {
				logger.Error(fmt.Sprintf("更新状态出错(id:%d,ip:%s,port:%d)：%s", ins.TaskId, ins.Ip, ins.Port, err.Error()))
			}

			for _, config := range data.ImportConfig {
				for _, collector := range config.Collectors {
					key := fmt.Sprintf("%d|%d", config.ModelId, collector.ID)
					if _, ok := models[key]; !ok {
						models[key] = make([]map[string]interface{}, 0)
					}

					instance := make(map[string]interface{})
					for k, v := range collector.Params {
						switch v.Type {
						case "ip":
							instance[k] = ins.Ip
						case "port":
							instance[k] = ins.Port
						case "custom":
							instance[k] = v.Value
						}
					}
					models[key] = append(models[key], instance)
				}
			}

			// 记录modelId和taskId关系
			if _, ok := tasks[ins.Model]; !ok {
				tasks[ins.Model] = ins.TaskId
			}

		case "pending": // 暂不处理
			continue

		case "whiten": // 加入白名单
			if err := orm.DB.Model(&governance.ScanResult{}).Where(&governance.ScanResult{ID: ins.TaskId}).
				Update("state", "whiten").Error; err != nil {
				logger.Error(fmt.Sprintf("加入白名单出错(id:%d,ip:%s,port:%d)：%s", ins.TaskId, ins.Ip, ins.Port, err.Error()))
			}
		}
	}

	// 录入
	for key, instances := range models {
		keys := strings.Split(key, "|")
		modelId, _ := strconv.Atoi(keys[0])
		collectorId, _ := strconv.Atoi(keys[1])

		var cs governance.CollectStrategy
		if err := orm.DB.Select("id").Where(&governance.CollectStrategy{ModelId: modelId}).First(&cs).Error; err != nil {
			logger.Error(fmt.Sprintf("获取资源模型(%d)对应的采集任务失败：%s", modelId, err.Error()))
			if err := orm.DB.Model(&governance.ScanResult{}).Where(&governance.ScanResult{ScanTaskId: tasks[modelId], ModelId: modelId}).
				Update("state", "failed").Error; err != nil {
				logger.Error(fmt.Sprintf("更新状态出错(task_id:%d,model_id:%d)：%s", tasks[modelId], modelId, err.Error()))
			}
			continue
		}
		// 扫描录入
		if collectTaskId, err := collect.ScanCollect(c, cs.ID, collectorId, instances); err != nil {
			logger.Error(fmt.Sprintf("创建资源模型(%d)对应的采集任务失败：%s", modelId, err.Error()))
		} else {
			if err := orm.DB.Model(&governance.ScanResult{}).Where(&governance.ScanResult{ScanTaskId: tasks[modelId], ModelId: modelId}).
				Update("collect_task_id", collectTaskId).Error; err != nil {
				logger.Error(fmt.Sprintf("更新状态出错(scan_task_id:%d,model_id:%d,collect_task_id:%d)：%s", tasks[modelId], modelId, collectTaskId, err.Error()))
			}
		}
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
