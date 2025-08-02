package quality

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"Micro/plugin/errno"
	"Micro/util/url"
	"Micro/v"
	"cmdb/api/governance/jobrunner"
	"cmdb/model"
	"cmdb/model/governance"
	"cmdb/model/resource"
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

// 数据质量规则列表
func GetRules(c *gin.Context) {
	var ml []resource.Model
	var sql = `select p.name as parent_name, m.name, m.icon, mc.attribute 
		from cmdb_models m 
		left join cmdb_models p on m.parent_id = p.id
		left join cmdb_model_configs mc on m.id = mc.model_id 
		where m.parent_id <> -1 and mc.release = true order by p.sort,m.sort`
	if err := orm.DB.Raw(sql).Scan(&ml).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	// 获取校验规则列表
	var vl []model.Validator
	if err := orm.DB.Select("id,name").Model(&model.Validator{}).Find(&vl).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}
	// 校验规则id与name映射
	var vm = make(map[int]string)
	for _, v := range vl {
		vm[v.ID] = v.Name
	}

	type data struct {
		Class string   `json:"class"`
		Name  string   `json:"name"`
		Icon  string   `json:"icon"`
		Field string   `json:"field"`
		Rules []string `json:"rules"`
	}
	var dl []*data
	for _, m := range ml {
		var attr struct {
			FormDesc map[string]struct {
				Field        string
				Label        string
				Required     bool
				IsConstraint bool
				Validators   []int // 与rules对应
				DataSource   struct {
					Method int
				}
			}
			Constraint []string
		}
		json.Unmarshal(m.Attribute, &attr)
		for _, v := range attr.FormDesc {
			var d = &data{
				Class: m.ParentName,
				Name:  m.Name,
				Icon:  m.Icon,
				Field: v.Label,
			}
			// 必填
			if v.Required {
				d.Rules = append(d.Rules, "必填")
			}
			// 联合唯一
			if v.IsConstraint {
				d.Rules = append(d.Rules, "联合唯一")
			}
			// 校验规则
			if len(v.Validators) > 0 {
				for _, id := range v.Validators {
					d.Rules = append(d.Rules, vm[id])
				}
			}
			// 自动采集
			if v.DataSource.Method == 3 {
				d.Rules = append(d.Rules, "自动采集")
			}

			if len(d.Rules) > 0 {
				dl = append(dl, d)
			}
		}
	}

	var res = struct {
		Code    int         `json:"code"`
		Data    interface{} `json:"data"`
		Message string      `json:"massge"`
	}{
		Code:    20000,
		Data:    dl,
		Message: "OK",
	}

	c.JSON(http.StatusOK, res)
}

func GetRulesByInstanceId(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}
	rule := c.DefaultQuery("rule", "")
	if rule == "" {
		errno.Abort(v.ErrBind, errors.New("请求参数rule不能为空"), c)
		return
	}

	var ml []governance.QualityResult
	if err := orm.DB.Where(&governance.QualityResult{InstanceId: id, Rule: rule, Date: time.Now()}).Find(&ml).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	var res = struct {
		Code    int         `json:"code"`
		Data    interface{} `json:"data"`
		Message string      `json:"message"`
	}{
		Code:    20000,
		Data:    ml,
		Message: "OK",
	}

	c.JSON(http.StatusOK, res)
}

// 获取数据质量检查结果
func GetResults(c *gin.Context) {
	p, err := url.GetParams(c)
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}
	classId, err := strconv.Atoi(c.DefaultQuery("class_id", "0"))
	if err != nil {
		errno.Abort(v.ErrBind, errors.New("请求参数class_id格式错误："+err.Error()), c)
		return
	}
	modelId, err := strconv.Atoi(c.DefaultQuery("model_id", "0"))
	if err != nil {
		errno.Abort(v.ErrBind, errors.New("请求参数model_id格式错误："+err.Error()), c)
		return
	}
	rule := c.DefaultQuery("rule", "")

	var wheres []string
	wheres = append(wheres, "qr.date = CURRENT_DATE")
	if classId > 0 {
		wheres = append(wheres, fmt.Sprintf("m.parent_id = %d", classId))
	}
	if modelId > 0 {
		wheres = append(wheres, fmt.Sprintf("m.id = %d", modelId))
	}
	if rule != "" {
		wheres = append(wheres, fmt.Sprintf("qr.rule = '%s'", rule))
	}

	var sql = fmt.Sprintf(`select count(distinct qr.instance_id) 
		from cmdb_models m,cmdb_quality_results qr 
		where m.id = qr.model_id and %s`, strings.Join(wheres, " and "))
	var cnt struct {
		Count int `json:"count"`
	}
	if err := orm.DB.Raw(sql).Scan(&cnt).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}
	sql = fmt.Sprintf(`select distinct qr.model_id,qr.instance_id 
		from cmdb_models m,cmdb_quality_results qr where m.id = qr.model_id and %s 
		order by qr.model_id limit %d offset %d`, strings.Join(wheres, " and "), p.Limit, p.Offset)
	var ml []governance.QualityResult
	if err := orm.DB.Raw(sql).Find(&ml).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	var rows []*struct {
		Class        string          `json:"class"`
		ModelId      int             `json:"model_id"`
		ModelName    string          `json:"model_name"`
		InstanceId   int             `json:"instance_id"`
		InstanceName string          `json:"instance_name"`
		Label        json.RawMessage `json:"-"`
		Meta         json.RawMessage `json:"-"`
		Rules        string          `json:"-"`
		RulesCount   map[string]int  `json:"rules_count"`
	}

	if len(ml) > 0 {
		var ids []int
		for _, m := range ml {
			ids = append(ids, m.InstanceId)
		}
		var sql = `select a.instance_id, a.rules, b.meta, c.id as model_id, c.name as model_name, mc.label, d.name as class 
			from (
				select instance_id, array_to_string(array_agg(rule),',') as rules from cmdb_quality_results 
				where date = CURRENT_DATE and instance_id in (?) group by instance_id
			) as a 
			left join cmdb_instances b on a.instance_id = b.id 
			left join cmdb_models c on b.model_id = c.id 
			left join cmdb_models d on c.parent_id = d.id
			left join cmdb_model_configs mc on c.id = mc.model_id and mc.release = true`
		if err := orm.DB.Raw(sql, ids).Scan(&rows).Error; err != nil {
			errno.Abort(v.ErrDatabase, err, c)
			return
		}

		for _, row := range rows {
			// 实例名
			row.InstanceName = resource.GetInstanceLabel(orm.DB, row.ModelId, row.InstanceId, row.Label, row.Meta)
			// 问题统计
			var count = make(map[string]int)
			var rules = strings.Split(row.Rules, ",")
			for _, rule := range rules {
				if _, ok := count[rule]; ok {
					count[rule] += 1
				} else {
					count[rule] = 1
				}
			}
			row.RulesCount = count
		}
	}

	var res = struct {
		Code    int         `json:"code"`
		Data    interface{} `json:"data"`
		Message string      `json:"message"`
	}{
		Code: 20000,
		Data: struct {
			Items interface{} `json:"items"`
			Total int         `json:"total"`
		}{
			Items: rows,
			Total: cnt.Count,
		},
		Message: "OK",
	}

	c.JSON(http.StatusOK, res)
}

// 获取数据质量检查配置
func GetSettingById(c *gin.Context) {
	var m governance.QualitySetting
	if err := orm.DB.First(&m).Error; err != nil {
		if err.Error() == "record not found" {
			m.BaseModel.Bind(c, "c")
			orm.DB.Create(&m)
		}
	}

	var res = struct {
		Code    int     		`json:"code"`
		Data    interface{} `json:"data"`
		Message string      `json:"message"`
	}{
		Code:    20000,
		Data:    m,
		Message: "OK",
	}

	c.JSON(http.StatusOK, res)
}

// 修改数据质量检查配置
func UpdateSetting(c *gin.Context) {
	var res = struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	}{
		Code:    20000,
		Message: "OK",
	}

	var m governance.QualitySetting
	if err := orm.DB.First(&m).Error; err != nil {
		if err.Error() == "record not found" {
			// 创建
			if err := c.Bind(&m); err != nil {
				errno.Abort(v.ErrBind, err, c)
				return
			}
			m.BaseModel.Bind(c, "c")
			if err := orm.DB.Create(&m).Error; err != nil {
				errno.Abort(v.ErrDatabase, err, c)
				return
			}

			c.JSON(http.StatusOK, res)
			return
		}

		errno.Abort(v.ErrDatabase, err, c)
		return
	}
	// 记录修改前的检查时间
	oldCheckTime := m.CheckTime

	// 绑定修改数据
	c.ShouldBind(&m)

	if oldCheckTime != m.CheckTime {
		// 更新定时任务
		// 1.先删除任务
		jobrunner.RemoveJob(m.EntryId)
		// 2.创建新任务
		times := strings.Split(m.CheckTime, ":")
		cronSpec := fmt.Sprintf("%s %s %s * * *", times[2], times[1], times[0])
		entryId, err := jobrunner.AddQualityJob(cronSpec)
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

	c.JSON(http.StatusOK, res)
}
