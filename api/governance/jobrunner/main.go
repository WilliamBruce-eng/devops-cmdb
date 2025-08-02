package jobrunner

import (
	"bytes"
	"fmt"
	"log"
	"runtime/debug"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"Micro/plugin/logger"
	"cmdb/api/governance/jobrunner/collect"
	"cmdb/api/governance/jobrunner/quality"
	"cmdb/model/governance"
	"cmdb/orm"

	"github.com/robfig/cron"
)

var (
	// Singleton instance of the underlying job scheduler.
	Cron *cron.Cron
	// 默认每天6点检查数据完整性
	QualityCron = "0 0 6 * * *"
)

type Job struct {
	inner   cron.Job
	status  uint32
	Status  string `json:"status"`
	Latency string `json:"latency"`
	running sync.Mutex
}

func Start() {
	// 初始化cron任务（精确到秒）
	Cron = cron.New(cron.WithSeconds())

	// 获取数据采集策略
	var ml []governance.CollectStrategy
	if err := orm.DB.Find(&ml).Error; err != nil {
		if err.Error() != "record not found" {
			logger.Error("获取数据采集策略出错：" + err.Error())
		}
	} else {
		// 添加数据采集任务
		for _, m := range ml {
			if entryId, err := AddCollectJob(m.ID, m.Cron); err != nil {
				logger.Error("添加数据采集任务出错：" + err.Error() + "；策略ID：" + strconv.Itoa(m.ID))
			} else {
				// 记录任务ID
				m.EntryId = int(entryId)
				if err := orm.DB.Save(&m).Error; err != nil {
					logger.Error("记录数据采集任务ID出错：" + err.Error() + "；策略ID：" + strconv.Itoa(m.ID) + "；任务ID：" + strconv.Itoa(m.EntryId))
				}
			}
		}
	}

	// 添加数据质量检查任务
	var m governance.QualitySetting
	if err := orm.DB.Select("check_time").First(&m).Error; err != nil {
		logger.Error("获取数据质量检查任务时间出错：" + err.Error() + "。采用默认检查时间：" + QualityCron)
	} else {
		times := strings.Split(m.CheckTime, ":")
		QualityCron = fmt.Sprintf("%s %s %s * * *", times[2], times[1], times[0])
	}
	if _, err := AddQualityJob(QualityCron); err != nil {
		logger.Error("添加数据质量检查任务出错：" + err.Error())
	}

	// 启动定时器
	Cron.Start()
}

// 添加数据采集任务
func AddCollectJob(id int, spec string) (entryId cron.EntryID, err error) {
	var job = &collect.Job{}
	entryId, err = Cron.AddJob(spec, New(job))
	if err == nil {
		job.StrategyId = id
		job.EntryId = int(entryId)
	}

	return
}

// 添加数据完整性检查任务
func AddQualityJob(spec string) (entryId cron.EntryID, err error) {
	var job = &quality.Job{}
	entryId, err = Cron.AddJob(spec, New(job))
	if err == nil {
		job.EntryId = int(entryId)
	}

	return
}

func New(job cron.Job) *Job {
	return &Job{
		inner: job,
	}
}

func (j *Job) Run() {
	start := time.Now()
	// If the job panics, just print a stack trace.
	// Don't let the whole process die.
	defer func() {
		if err := recover(); err != nil {
			var buf bytes.Buffer
			logger := log.New(&buf, "JobRunner Log: ", log.Lshortfile)
			logger.Panic(err, "\n", string(debug.Stack()))
		}
	}()

	atomic.StoreUint32(&j.status, 1)
	j.StatusUpdate()
	defer j.StatusUpdate()
	defer atomic.StoreUint32(&j.status, 0)

	j.inner.Run()

	end := time.Now()
	j.Latency = end.Sub(start).String()
}

func (j *Job) StatusUpdate() {
	if atomic.LoadUint32(&j.status) > 0 {
		j.Status = "RUNNING"
	}
	j.Status = "IDLE"
}

func JobInfo(job cron.Job) *Job {
	return job.(*Job)
}

// Stop ALL active jobs from running at the next scheduled time
func JobStop() {
	go Cron.Stop()
}

// Remove a specific job from running
// Get EntryID from the list job entries jobrunner.Entries()
// If job is in the middle of running, once the process is finished it will be removed
func RemoveJob(id int) {
	Cron.Remove(cron.EntryID(id))
}
