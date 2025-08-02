package instance

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"strconv"
	"strings"

	"Micro/plugin/errno"
	"Micro/plugin/logger"
	"Micro/v"
	"cmdb/model/resource"
	"cmdb/orm"

	"github.com/gin-gonic/gin"
)

// appcode与数据库关系
func ImportAppDBRelation(c *gin.Context) {
	f, err := ioutil.ReadFile("./result0413.json")
	if err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	var list []struct {
		AppCode string `json:"app_code"`
		MySQL   []struct {
			IP   string `json:"ip"`
			Port string `json:"port"`
			Name string `json:"name"`
		} `json:"mysql"`
	}
	json.Unmarshal(f, &list)

	var kv1 = make(map[string]int)
	var apps []resource.Instance
	orm.DB.Where(&resource.Instance{ModelId: 48}).Find(&apps)
	for _, app := range apps {
		var meta map[string]interface{}
		json.Unmarshal(app.Meta, &meta)
		kv1[meta["key_1597717353086"].(string)] = app.ID
	}

	var kv2 = make(map[string]int)
	var dbs []resource.Instance
	orm.DB.Where(&resource.Instance{ModelId: 62}).Find(&dbs)
	for _, db := range dbs {
		var meta map[string]interface{}
		json.Unmarshal(db.Meta, &meta)
		kv2[meta["key_1598429158086"].(string)] = db.ID
	}

	var appExists = make(map[string]bool)
	for _, i := range list {
		if _, exist := appExists[i.AppCode]; !exist {
			appExists[i.AppCode] = true
			if appId, ok1 := kv1[i.AppCode]; ok1 {
				for _, mysql := range i.MySQL {
					port, _ := strconv.Atoi(mysql.Port)

					ip0 := strings.Replace(mysql.IP, ".mysql.rds.aliyuncs.com", "", -1)
					ip := strings.Replace(ip0, ".drds.aliyuncs.com", "", -1)
					fmt.Println("ip::::::::::::", ip)

					tx := orm.DB.Begin()

					var dbId int
					if id2, ok2 := kv2[ip]; ok2 {
						// 实例都存在，
						dbId = id2
						// 更新port
						var sql = fmt.Sprintf(`update cmdb_instances set meta = meta::jsonb || '{"key_1598509253311": %d}'::jsonb where id = %d`, port, dbId)
						if err := orm.DB.Exec(sql).Error; err != nil {
							logger.Error(err.Error())
							continue
						}

					} else {

						// mysql实例不存在，创建
						var data = map[string]interface{}{
							"key_1598429158086": ip,
							"key_1598509253311": port,
						}
						meta, _ := json.Marshal(data)
						var db = resource.Instance{
							ModelId: 62,
							Meta:    meta,
						}
						db.BaseModel.Bind(c, "c")
						if err := tx.Create(&db).Error; err != nil {
							logger.Error(err.Error())
							tx.Rollback()
							continue
						}
					}

					// 创建业务库
					var data = map[string]interface{}{
						"key_1598428504205": mysql.Name,
					}
					meta, _ := json.Marshal(data)
					var schema = resource.Instance{
						ModelId: 33,
						Meta:    meta,
					}
					schema.BaseModel.Bind(c, "c")
					if err := tx.Create(&schema).Error; err != nil {
						logger.Error("创建业务库失败：" + err.Error())
						tx.Rollback()
						continue
					}

					// DB与业务库关系
					var dsr = resource.InstanceRelation{
						Relation: 25,
						Source:   schema.ID,
						Target:   dbId,
					}
					dsr.BaseModel.Bind(c, "c")
					if err := tx.Create(&dsr).Error; err != nil {
						logger.Error("创建db与业务库关系失败：" + err.Error())
						tx.Rollback()
						continue
					}

					// 业务库与app关系
					var r = resource.InstanceRelation{
						Relation: 23,
						Source:   appId,
						Target:   schema.ID,
					}
					r.BaseModel.Bind(c, "c")
					if err := tx.Create(&r).Error; err != nil {
						logger.Error("业务库与app关系：" + err.Error())
						tx.Rollback()
						continue
					}
					tx.Commit()

					logger.Info(fmt.Sprintf("建立关系：appcode:%s, db:%s", i.AppCode, mysql.IP))
				}
			}
		}
	}

	c.JSON(http.StatusOK, list)
}

// 导入APPcode
func ImportAppinfo(c *gin.Context) {
	var rows []struct {
		Meta json.RawMessage `json:"meta"`
	}
	if err := orm.DB.Raw("select meta from cmdb_services where meta->>'app_code' != ''").Scan(&rows).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	var m resource.Model
	if err := orm.DB.Model(&resource.Model{}).Where(&resource.Model{ID: 48}).First(&m).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}
	var attr struct {
		FormDesc map[string]struct {
			Field string `json:"field"`
		}
	}
	json.Unmarshal(m.Attribute, &attr)

	var instances []map[string]interface{}
	for _, row := range rows {
		var meta map[string]interface{}
		var instance = make(map[string]interface{})
		json.Unmarshal(row.Meta, &meta)
		for k, v := range meta {
			for k1, v1 := range attr.FormDesc {
				if k == v1.Field {
					instance[k1] = v
				}
			}
		}
		instances = append(instances, instance)
		data, _ := json.Marshal(instance)

		var n = resource.Instance{
			ModelId: 48,
			Meta:    data,
		}
		n.BaseModel.Bind(c, "c")
		orm.DB.Create(&n)
	}

	c.JSON(http.StatusOK, instances)
}

// 导入MySQL业务库与应用集群关系
var (
	appModelId     = 77
	clusterModelId = 34
	dbModelId      = 33

	appNameKey     = "key_1597720083602" // 应用集群名称对应的Key
	clusterNameKey = "key_1603263187028" // mysql集群名称对应的Key
	dbNameKey      = "key_1598428504205" // mysql业务库名称对应的Key

	clusterDbRelation = 33
	appDbRelation     = 69
)

func ImportMySQLAppCodeRelation(c *gin.Context) {
	lines, err := ioutil.ReadFile("mysql.txt")
	if err != nil {
		fmt.Println(err)
	} else {
		var appIds = make(map[string]int)
		var clusterIds = make(map[string]int)
		var dbIds = make(map[string][]int)
		var clusterDbIds = make(map[string]int)

		contents := string(lines)
		lines := strings.Split(contents, "\n")
		for _, line := range lines {
			var ok bool

			fields := strings.Split(line, ";")
			if len(fields) < 5 {
				continue
			}
			appName := fmt.Sprintf("%s-%s", fields[0], fields[1])
			clusterName := fields[4]
			dbName := fields[3]

			// 获取应用集群信息
			var appId int
			if appId, ok = appIds[appName]; !ok {
				var app resource.Instance
				if err := orm.DB.Select("id").Where("model_id = ? and meta->>? = ?", appModelId, appNameKey, appName).First(&app).Error; err != nil {
					logger.Error("获取应用集群信息失败：" + err.Error())
					fmt.Println(appName, clusterName, dbName)
					continue
				}
				appIds[appName] = app.ID
				appId = app.ID
			}

			// 获取mysql集群信息
			var clusterId int
			if clusterId, ok = clusterIds[clusterName]; !ok {
				var cluster resource.Instance
				if err := orm.DB.Select("id").Where("model_id = ? and meta->>? = ?", clusterModelId, clusterNameKey, clusterName).First(&cluster).Error; err != nil {
					logger.Error("获取mysql集群信息失败：" + err.Error())
					fmt.Println(appName, clusterName, dbName)
					continue
				}
				clusterIds[clusterName] = cluster.ID
				clusterId = cluster.ID
			}

			// 获取mysql业务库信息
			var clusterDbId int
			clusterDbName := fmt.Sprintf("%s/%s", clusterName, dbName)
			if value, ok := clusterDbIds[clusterDbName]; !ok {
				if _, found := dbIds[dbName]; !found {
					var dbi resource.Instance
					if err := orm.DB.Select("id").Where("model_id = ? and meta->>? = ?", dbModelId, dbNameKey, dbName).
						Where("id in (select source from cmdb_instance_relations where relation = ? and target = ?)", clusterDbRelation, clusterId).
						First(&dbi).Error; err != nil {
						logger.Error("获取mysql业务库信息失败：" + err.Error())
						fmt.Println(appName, clusterName, dbName)
						continue
					}

					clusterDbId = dbi.ID
				}
			} else {
				clusterDbId = value
			}

			// 创建关联关系
			if clusterDbId > 0 {
				if err := orm.DB.Create(&resource.InstanceRelation{Relation: appDbRelation, Source: appId, Target: clusterDbId}).Error; err != nil {
					logger.Error(fmt.Sprintf("创建appcode与db(%s ↔ %s)关联关系失败：%s", appName, clusterDbName, err.Error()))
				}
			}
		}
	}

	c.String(http.StatusOK, "OK")
}
