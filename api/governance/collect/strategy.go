package collect

import (
	"errors"
	"net/http"
	"strconv"

	"Micro/plugin/errno"
	"Micro/v"
	"cmdb/api/governance/jobrunner"
	"cmdb/model/governance"
	"cmdb/orm"

	"github.com/gin-gonic/gin"
	"github.com/robfig/cron"
)

var (
	// cron表达式parser（支持秒级配置）
	parser = cron.NewParser(
		cron.Second | cron.Minute | cron.Hour | cron.Dom | cron.Month | cron.Dow | cron.Descriptor,
	)
)

func CreateStrategy(c *gin.Context) {
	var m governance.CollectStrategy
	if err := c.Bind(&m); err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}
	if err := m.Validate(); err != nil {
		errno.Abort(v.ErrValidation, err, c)
		return
	}

	if _, err := parser.Parse(m.Cron); err != nil {
		errno.Abort(v.ErrValidation, errors.New("cron表达式错误："+err.Error()), c)
		return
	}

	m.BaseModel.Bind(c, "c")
	if err := orm.DB.Create(&m).Error; err != nil {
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

func GetStrategies(c *gin.Context) {
	type strategy struct {
		ID      int    `json:"id"`
		ModelId int    `json:"model_id"`
		Class   string `json:"class"`
		Name    string `json:"name"`
		Icon    string `json:"icon"`
		Cron    string `json:"cron"`
		Enable  bool   `json:"enable"`
	}
	var sql = `select cs.id,cs.cron,cs.enable,p.name as class,m.id as model_id,m.name,m.icon
		from cmdb_collect_strategies cs, cmdb_models m, cmdb_models p 
		where cs.model_id = m.id and m.parent_id = p.id order by class, cs.id`
	var sl []strategy
	if err := orm.DB.Raw(sql).Scan(&sl).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	var res = struct {
		Code    int         `json:"code"`
		Data    interface{} `json:"data"`
		Message string      `json:"message"`
	}{
		Code: 20000,
		Data: struct {
			Items interface{} `json:"items"`
		}{
			Items: sl,
		},
		Message: "OK",
	}

	c.JSON(http.StatusOK, res)
}

func GetStrategyById(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	var m governance.CollectStrategy
	if err := orm.DB.Where(&governance.CollectStrategy{ID: id}).First(&m).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	var res = struct {
		Code    int         `json:"code"`
		Data    interface{} `json:"data"`
		Message string      `json:"message"`
	}{
		Code:    20000,
		Data:    m,
		Message: "OK",
	}

	c.JSON(http.StatusOK, res)
}

func DeleteStrategy(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	var m governance.CollectStrategy
	if err := orm.DB.Where(&governance.CollectStrategy{ID: id}).First(&m).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	m.BaseModel.Bind(c, "d", m.ID, orm.DB.NewScope(m).TableName())
	if err := orm.DB.Delete(&m).Error; err != nil {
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

func UpdateStrategy(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	var m governance.CollectStrategy
	if err := orm.DB.Where(&governance.CollectStrategy{ID: id}).First(&m).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}
	oldCron := m.Cron
	c.BindJSON(&m)

	if _, err := parser.Parse(m.Cron); err != nil {
		errno.Abort(v.ErrValidation, errors.New("cron表达式错误："+err.Error()), c)
		return
	}

	if oldCron != m.Cron {
		// 更新定时任务
		// 1.先删除任务
		jobrunner.RemoveJob(m.EntryId)
		// 2.创建新任务
		entryId, err := jobrunner.AddCollectJob(m.ID, m.Cron)
		if err != nil {
			errno.Abort(v.ErrDatabase, err, c)
			return
		}
		m.EntryId = int(entryId)
	}

	m.BaseModel.Bind(c, "u")
	if err := orm.DB.Save(&m).Error; err != nil {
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
