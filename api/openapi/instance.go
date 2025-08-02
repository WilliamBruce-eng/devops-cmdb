package openapi

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/ioutil"
	"net/http"
	"regexp"
	"strconv"
	"strings"

	"Micro/plugin/errno"
	"Micro/plugin/logger"
	"Micro/util/url"
	"Micro/v"
	"cmdb/api/resource/instance"
	"cmdb/api/resource/model"
	"cmdb/model/resource"
	"cmdb/orm"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

var (
	cmsServer = "http://127.0.0.1:8886"
)

func GetInstanceOne(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}
	modelKey := c.DefaultQuery("model_key", "")
	if modelKey == "" {
		errno.Abort(v.ErrBind, errors.New("参数model_key(资源模型key)不能为空"), c)
		return
	}
	// 字段格式
	format := c.DefaultQuery("format", "key")

	// 获取instance对应的model信息
	modelId, modelKV, modelConfig, err := instance.GetModelInfoByKey(modelKey, format)
	if err != nil {
		errno.Abort(v.ErrDatabase, errors.New("获取资源模型信息失败："+err.Error()), c)
	}

	// 获取instance信息
	var ri resource.Instance
	if id < 1 { // 数据消费测试
		if err := orm.DB.Where(&resource.Instance{ModelId: modelId}).First(&ri).Error; err != nil {
			errno.Abort(v.ErrDatabase, err, c)
			return
		}
	} else {
		if err := orm.DB.Where(&resource.Instance{ID: id}).First(&ri).Error; err != nil {
			errno.Abort(v.ErrDatabase, err, c)
			return
		}
	}
	ri.FormatMeta(orm.DB, format, modelConfig)

	// 公共基础属性
	var ipKeys []string
	public := c.DefaultQuery("public", "")
	if public != "" {
		// 获取模型所有IP地址字段key列表
		ipKeys, err = model.GetIpKeysByModelKey(modelKey)
		if err != nil {
			logger.Error("获取模型IP地址字段key列表失败：" + err.Error())
		}
	}

	// 关联资源属性
	var modelKeys []string
	var modelFields map[string][]string
	var trace []int
	var relModelIds []int
	var relModelIdKey map[int]string
	var relModelAttr map[string]resource.Model
	fields := c.DefaultQuery("fields", "")
	if fields != "" {
		// 处理fields参数
		modelKeys, modelFields = instance.HandleFields(modelKey, fields)
		// 获取关联模型信息
		trace, relModelIds, relModelIdKey, relModelAttr, err = instance.GetRelationInfo(modelId, modelKeys, modelKV)
		if err != nil {
			errno.Abort(v.ErrDatabase, err, c)
			return
		}
	}

	// 获取关联资源实例
	if fields != "" {
		ri.Data, err = instance.GetInstanceWithFields(ri.Data, modelKey, modelFields, trace, relModelIds, relModelIdKey, relModelAttr, format)
		if err != nil {
			errno.Abort(v.ErrDatabase, err, c)
			return
		}
	}
	// 获取公共基础属性
	if public != "" && len(ipKeys) > 0 {
		infos, err := instance.GetIpPublicInfo(ri.ID, ri.Data, ipKeys)
		if err != nil {
			logger.Error("获取公共属性失败：" + err.Error())
		} else {
			pfs := strings.Split(public, ";")
			for _, pf := range pfs {
				var values []string
				for _, info := range infos {
					if info[pf] != "" {
						values = append(values, info[pf].(string))
					}
				}
				ri.Data[pf] = strings.Join(values, " | ")
			}
		}
	}

	data := make(map[string]interface{})
	data["item"] = ri.Data
	data["kv"] = modelKV

	var res = struct {
		Code    int         `json:"code"`
		Data    interface{} `json:"data"`
		Message string      `json:"message"`
	}{
		Code:    20000,
		Data:    data,
		Message: "OK",
	}

	c.JSON(http.StatusOK, res)
}

func GetInstanceList(c *gin.Context) {
	modelKey := c.DefaultQuery("model_key", "")
	if modelKey == "" {
		errno.Abort(v.ErrBind, errors.New("参数model_key(资源模型key)不能为空"), c)
		return
	}
	p, err := url.GetParams(c)
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}
	// 字段格式
	format := c.DefaultQuery("format", "key")

	// 获取instance对应的model信息
	modelId, modelKV, modelConfig, err := instance.GetModelInfoByKey(modelKey, format)
	if err != nil {
		errno.Abort(v.ErrDatabase, errors.New("获取资源模型信息失败："+err.Error()), c)
	}

	// 获取instance列表
	var cnt int
	if err := orm.DB.Model(&resource.Instance{}).Where(&resource.Instance{ModelId: modelId}).
		Where(p.Where).Count(&cnt).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}
	var ml []*resource.Instance
	if err := orm.DB.Where(&resource.Instance{ModelId: modelId}).Where(p.Where).Order(p.Order).
		Limit(p.Limit).Offset(p.Offset).Find(&ml).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	// 公共基础属性
	var ipKeys []string
	public := c.DefaultQuery("public", "")
	if public != "" {
		// 获取模型所有IP地址字段key列表
		ipKeys, err = model.GetIpKeysByModelKey(modelKey)
		if err != nil {
			logger.Error("获取模型IP地址字段key列表失败：" + err.Error())
		}
	}

	// 关联资源属性
	var modelKeys []string
	var modelFields map[string][]string
	var trace []int
	var relModelIds []int
	var relModelIdKey map[int]string
	var relModelAttr map[string]resource.Model
	fields := c.DefaultQuery("fields", "")
	if fields != "" {
		// 处理fields参数
		modelKeys, modelFields = instance.HandleFields(modelKey, fields)
		// 获取关联模型信息
		trace, relModelIds, relModelIdKey, relModelAttr, err = instance.GetRelationInfo(modelId, modelKeys, modelKV)
		if err != nil {
			errno.Abort(v.ErrDatabase, err, c)
			return
		}
	}

	items := make([]map[string]interface{}, 0)
	for _, m := range ml {
		m.FormatMeta(orm.DB, format, modelConfig)
		// 获取关联资源实例
		if fields != "" {
			if len(relModelIds) > 0 {
				if m.Data, err = instance.GetInstanceWithFields(m.Data, modelKey, modelFields, trace, relModelIds,
					relModelIdKey, relModelAttr, format); err != nil {
					errno.Abort(v.ErrDatabase, err, c)
					return
				}
			}
		}
		// 获取公共基础属性
		if public != "" && len(ipKeys) > 0 {
			infos, err := instance.GetIpPublicInfo(m.ID, m.Data, ipKeys)
			if err != nil {
				logger.Error("获取公共属性失败：" + err.Error())
			} else {
				pfs := strings.Split(public, ";")
				for _, pf := range pfs {
					var values []string
					for _, info := range infos {
						if info[pf] != "" {
							values = append(values, info[pf].(string))
						}
					}
					m.Data[pf] = strings.Join(values, " | ")
				}
			}
		}

		items = append(items, m.Data)
	}

	var res = struct {
		Code    int         `json:"code"`
		Data    interface{} `json:"data"`
		Message string      `json:"message"`
	}{
		Code: 20000,
		Data: map[string]interface{}{
			"items": items,
			"total": cnt,
			"kv":    modelKV,
		},
		Message: "OK",
	}

	c.JSON(http.StatusOK, res)
}

/*
	通过应用名称和StageName获取处理人钉钉UserId列表

	业务域模型ID：2
	业务应用模型ID：3
	应用app_code：key_1597717353086
	应用产品经理：key_1626769170243
	业务域负责人：key_1647844100604
	应用运维：key_1626769198606
*/
func GetExecuteDingtalkUserIds(c *gin.Context) {
	appCode := c.Query("app_code")
	if appCode == "" {
		errno.Abort(v.ErrBind, errors.New("参数app_code不能为空"), c)
		return
	}
	stageName := c.Query("stage_name")
	if stageName == "" {
		errno.Abort(v.ErrBind, errors.New("参数stage_name不能为空"), c)
		return
	}
	// 申请人
	proposer := c.Query("proposer")

	var rows []struct {
		User interface{} `json:"user"`
	}
	switch stageName {
	case "UAT验证", "功能验收":
		// 获取应用产品经理
		var sql = `select meta->>'key_1626769170243' as user from cmdb_instances 
			where model_id = 3 and meta->>'key_1597717353086' = ?`
		if err := orm.DB.Debug().Raw(sql, appCode).Find(&rows).Error; err != nil {
			errno.Abort(v.ErrDatabase, err, c)
			return
		}

	case "主管审批":
		// 1、获取业务域与业务应用关联关系
		var mr resource.ModelRelation
		if err := orm.DB.Where(&resource.ModelRelation{Source: 2, Target: 3}).
			Or(&resource.ModelRelation{Source: 3, Target: 2}).First(&mr).Error; err != nil {
			errno.Abort(v.ErrDatabase, err, c)
			return
		}
		// 获取应用对应的业务域负责人
		// i1为业务域，i2为业务应用
		var sql string
		if mr.Source == 2 {
			// 业务域为source，业务应用为target
			sql = `select i1.meta->>'key_1647844100604' as user from cmdb_instances i1,cmdb_instance_relations ir,cmdb_instances i2 
				where i1.id = ir.source and ir.target = i2.id and ir.relation = ? and i2.meta->>'key_1597717353086' = ?`
		} else {
			// 业务域为target，业务应用为source
			sql = `select i1.meta->>'key_1647844100604' as user from cmdb_instances i1,cmdb_instance_relations ir,cmdb_instances i2 
				where i1.id = ir.target and ir.source = i2.id and ir.relation = ? and i2.meta->>'key_1597717353086' = ?`
		}
		if err := orm.DB.Debug().Raw(sql, mr.ID, appCode).Scan(&rows).Error; err != nil {
			errno.Abort(v.ErrDatabase, err, c)
			return
		}

	case "应用发布":
		// 获取应用运维
		var sql = `select meta->>'key_1626769198606' as user from cmdb_instances 
			where model_id = 3 and meta->>'key_1597717353086' = ?`
		if err := orm.DB.Debug().Raw(sql, appCode).Find(&rows).Error; err != nil {
			errno.Abort(v.ErrDatabase, err, c)
			return
		}
	}

	// 提取nickname
	var users []string
	var nicknames []string

	for _, row := range rows {
		switch vv := row.User.(type) {
		case string:
			users = append(users, vv)
		case []string:
			users = vv
		}
	}

	re := regexp.MustCompile(`\((.+?)\)`)
	for _, user := range users {
		matchs := re.FindAllStringSubmatch(user, -1)
		for _, match := range matchs {
			nicknames = append(nicknames, match[1])
		}
	}

	// 当stageName为功能验收时，将发布申请人也作为验收人
	if stageName == "功能验收" {
		nicknames = append(nicknames, proposer)
	}

	// 通过用户nickname获取用户的钉钉UserId
	userids, err := getDingtalkUserIds(nicknames)
	if err != nil {
		errno.Abort(v.ErrDatabase, errors.New("通过用户nickname获取用户的钉钉UserId失败："+err.Error()), c)
		return
	}

	var res = struct {
		Code    int         `json:"code"`
		Data    interface{} `json:"data"`
		Message string      `json:"message"`
	}{
		Code:    20000,
		Data:    userids,
		Message: "OK",
	}

	c.JSON(http.StatusOK, res)
}

func getDingtalkUserIds(nicknames []string) (userids []string, err error) {
	url := fmt.Sprintf("%s/v1/openapi/dingtalk/userid?user=%s", cmsServer, strings.Join(nicknames, ","))
	reqData, _ := http.NewRequest("GET", url, bytes.NewBuffer(nil))
	reqData.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resData, err := client.Do(reqData)
	if err != nil {
		logger.Errorf("发送获取用户的钉钉UserId请求失败！", logrus.Fields{
			"err": err,
		})
		return
	}
	defer resData.Body.Close()

	var response struct {
		Data   map[string]string `json:"data"`
		Detail string            `json:"detail"`
	}
	resBody, _ := ioutil.ReadAll(resData.Body)
	if err = json.Unmarshal([]byte(resBody), &response); err != nil {
		logger.Errorf("接口返回数据序列化失败！", logrus.Fields{
			"err": err,
		})
		return
	}

	if response.Detail == "" {
		for _, v := range response.Data {
			userids = append(userids, v)
		}
	} else {
		err = errors.New(response.Detail)
	}

	return userids, nil
}

/*
	通过app_code获取应用信息

	业务应用模型ID：3
	app_code：key_1597717353086
	应用名称：key_1597717363847
*/
func GetAppNameByAppCode(c *gin.Context) {
	appCode := c.Query("app_code")
	if appCode == "" {
		errno.Abort(v.ErrBind, errors.New("参数app_code不能为空"), c)
		return
	}

	var row struct {
		Name string `json:"name"`
	}
	var sql = `select meta->>'key_1597717363847' as name from cmdb_instances 
		where model_id = 3 and meta->>'key_1597717353086' = ? limit 1`
	if err := orm.DB.Debug().Raw(sql, appCode).Scan(&row).Error; err != nil {
		errno.Abort(v.ErrDatabase, errors.New(fmt.Sprintf("获取app_code(%s)对应的应用名称失败：%s", appCode, err.Error())), c)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    20000,
		"data":    row.Name,
		"message": "OK",
	})
}

/*
	通过repository(业务应用仓库地址)获取应用信息

	业务应用模型ID: 3
	repository: key_1600772945162
	app_code: key_1597717353086
	app_name: key_1597717363847
	language: key_1601171491466
	build_params: key_1649314545931
	deploment_path: key_1597719210423
	app_type: key_1597718654662
	reviewer: key_1652059322865
	so: key_1626769046019 // 开发负责人
*/
func GetAppInfoByRepository(c *gin.Context) {
	repository := c.Query("repository")
	if repository == "" {
		errno.Abort(v.ErrBind, errors.New("参数业务应用仓库地址repository不能为空"), c)
		return
	}

	var row struct {
		AppCode        string          `json:"app_code"`
		AppName        string          `json:"app_name"`
		AppType        string          `json:"app_type"`
		Language       string          `json:"language"`
		BuildParams    string          `json:"build_params"`
		DeploymentPath string          `json:"deployment_path"`
		Reviewer       json.RawMessage `json:"reviewer"`
		SO             json.RawMessage `json:"so"`
	}
	var sql = `select
		meta->>'key_1597717353086' as app_code,
		meta->>'key_1597717363847' as app_name,
		meta->>'key_1597718654662' as app_type,
		meta->>'key_1601171491466' as language,
		meta->>'key_1649314545931' as build_params,
		meta->>'key_1597719210423' as deployment_path,
		(meta->>'key_1652059322865')::jsonb as reviewer,
		(meta->>'key_1626769046019')::jsonb as so
		from cmdb_instances where model_id = 3 and meta->>'key_1600772945162' = ? limit 1`
	if err := orm.DB.Raw(sql, repository).Scan(&row).Error; err != nil {
		errno.Abort(v.ErrDatabase, errors.New(fmt.Sprintf("获取repository(%s)对应的应用信息失败：%s", repository, err.Error())), c)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    20000,
		"data":    row,
		"message": "OK",
	})
}

/*
	获取用户所能发布的应用列表

	业务域模型ID：2
	负责人：key_1647844100604
	业务应用模型ID：3
	业务域与业务应用关联关系ID：1
	开发负责人：key_1626769046019
	开发人员：key_1626769250748
	运维OPS：拥有全部权限（角色名称：ops）
*/
func GetDeployAppsByUser(c *gin.Context) {
	/* user := c.Query("user")
	if user == "" {
		errno.Abort(v.ErrBind, errors.New("参数user不能为空"), c)
		return
	} */

	user := fmt.Sprintf("%s(%s)", c.GetString("username"), c.GetString("nickname"))

	var where string
	ops := map[string]bool{
		"zhaozhouxing(赵周行)": true,
		"yinjunbao(殷俊堡)":    true,
		"xiangjing(向靖)":     true,
	}
	// 判断是否为运维OPS
	if _, ok := ops[user]; ok {
		where = "model_id = 3"
	} else {
		// 判断用户是否为业务域负责人
		var ril []resource.Instance
		if err := orm.DB.Where("model_id = 2 and meta->>'key_1647844100604' = ?", user).Find(&ril).Error; err != nil {
			errno.Abort(v.ErrDatabase, errors.New(fmt.Sprintf("获取用户%s负责的业务域列表失败：%s", user, err.Error())), c)
			return
		}

		var wheres []string
		wheres = append(wheres, fmt.Sprintf(`((meta->>'key_1626769046019')::jsonb @> '["%s"]' 
			OR (meta->>'key_1626769250748')::jsonb @> '["%s"]')`, user, user))
		if len(ril) > 0 {
			// 业务域负责人拥有域下所有业务应用的权限
			var domainIds []string
			for _, ri := range ril {
				domainIds = append(domainIds, strconv.Itoa(ri.ID))
			}
			wheres = append(wheres, fmt.Sprintf(`id IN (select target from cmdb_instance_relations 
				where relation = 1 and source in (%s))`, strings.Join(domainIds, ",")))
		}
		where = fmt.Sprintf("model_id = 3 and (%s)", strings.Join(wheres, " OR "))
	}

	var ml []*resource.Instance
	if err := orm.DB.Where(where).Order("meta->>'key_1597717353086'").Find(&ml).Error; err != nil {
		errno.Abort(v.ErrDatabase, errors.New(fmt.Sprintf("获取%s所能发布的应用列表失败：%s", user, err.Error())), c)
		return
	}

	// 获取应用对应的业务域负责人
	var ids []int
	for _, m := range ml {
		ids = append(ids, m.ID)
	}
	var rows []struct {
		ID     int    `json:"id"`
		Leader string `json:"leader"`
	}
	var sql = `select i2.id,i1.meta->>'key_1647844100604' as leader
		from cmdb_instances i1,cmdb_instance_relations ir,cmdb_instances i2
		where i1.id = ir.source and ir.target = i2.id and relation = 1 and i2.id in (?)`
	if err := orm.DB.Raw(sql, ids).Scan(&rows).Error; err != nil {
		errno.Abort(v.ErrDatabase, errors.New(fmt.Sprintf("获取应用列表对应的业务域负责人信息失败：%s", err.Error())), c)
		return
	}
	var leaderMap = make(map[int]string)
	for _, row := range rows {
		leaderMap[row.ID] = row.Leader
	}
	for _, m := range ml {
		m.Additional = map[string]interface{}{"leader": leaderMap[m.ID]}
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 20000,
		"data": map[string]interface{}{
			"items": ml,
		},
		"message": "OK",
	})
}
