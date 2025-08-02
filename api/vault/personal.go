package vault

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"Micro/plugin/errno"
	"Micro/plugin/logger"
	"Micro/util/url"
	"Micro/v"
	"cmdb/model"
	"cmdb/orm"

	"github.com/gin-gonic/gin"
)

const personalCreatorRules = `# %s
path "personal/data/%s/%s/%s" {
  capabilities = ["list", "create", "read", "delete"]
}
`
const personalReaderRules = `# %s
path "personal/data/%s/%s/%s" {
  capabilities = ["list", "read"]
}
`

func CreateVaultPersonalSecret(c *gin.Context) {
	var m model.VaultPersonalSecret
	if err := c.Bind(&m); err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	// 账号信息处理
	// m.Data格式: [{name:'xxx',value:'yyy'},{}]
	keys, secretData, err := parseVaultPersonalSecretData(m.Data, 0)
	if err != nil {
		errno.Abort(v.ErrDataParse, err, c)
		return
	}
	m.Keys = keys

	client, err := createVaultClient("s.1oSauw6s9PkqYwKx8ghe6xVn")
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	// 开启事务
	tx := orm.DB.Begin()

	m.CreatedBy = getCurrentUser(c)
	if err := tx.Create(&m).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	// 创建policy
	name := genPersonalPolicyName(m.ID)
	var vp = model.VaultPolicy{
		Name:  name,
		Rules: fmt.Sprintf(personalReaderRules, name, c.GetString("username"), m.Type, m.Title),
	}
	vp.BaseModel.Bind(c, "c")
	if err := tx.Create(&vp).Error; err != nil {
		tx.Rollback()
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	// Write a secret into vault
	path := genVaultPersonalSecretPath(c, m.Type, m.Title)
	logger.Info(path)
	if _, err := client.Logical().Write(path, secretData); err != nil {
		tx.Rollback()
		errno.Abort(v.ErrBind, err, c)
		return
	}

	// Write a policy into vault
	if err := client.Sys().PutPolicy(vp.Name, vp.Rules); err != nil {
		tx.Rollback()
		errno.Abort(v.ErrBind, err, c)
		return
	}

	tx.Commit()

	c.JSON(http.StatusOK, gin.H{
		"code":    20000,
		"message": "OK",
	})
}

func GetVaultPersonalSecretById(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}
	version := c.Query("version")

	var m model.VaultPersonalSecret
	if err := orm.DB.Where(&model.VaultPersonalSecret{ID: id}).First(&m).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	// 权限判断
	if m.CreatedBy != getCurrentUser(c) {
		errno.Abort(v.ErrValidation, errors.New("你不是私密信息所有者，无权查看"), c)
		return
	}

	if version == "" {
		version = strconv.Itoa(m.Version)
	}
	data, err := getVaultPersonalSecretData(c, "s.1oSauw6s9PkqYwKx8ghe6xVn", m.Type, m.Title, version)
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}
	logger.Info(data)

	// data数据处理：{key:value} -> [{name:'key',value:'value'}]
	dl := make([]map[string]interface{}, len(m.Keys))
	for i, key := range m.Keys {
		if value, ok := data[key]; ok {
			dl[i] = map[string]interface{}{
				"name":  key,
				"value": value,
			}
		}
	}
	m.Data, _ = json.Marshal(dl)

	c.JSON(http.StatusOK, gin.H{
		"code":    20000,
		"data":    m,
		"message": "OK",
	})
}

func GetVaultPersonalSecrets(c *gin.Context) {
	token := c.Query("token")
	// 通过token获取账号详细信息
	if token != "" {
		getVaultPersonalSecretByToken(c, token)
		return
	}

	p, err := url.GetParams(c)
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	var cnt int
	if err := orm.DB.Model(&model.VaultPersonalSecret{}).Where(p.Where).Count(&cnt).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}
	var ml []*model.VaultPersonalSecret
	if err := orm.DB.Where(p.Where).Order(p.Order).
		Limit(p.Limit).Offset(p.Offset).Find(&ml).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 20000,
		"data": map[string]interface{}{
			"items": ml,
			"total": cnt,
		},
		"message": "OK",
	})
}

// 通过Token获取账号信息
func getVaultPersonalSecretByToken(c *gin.Context, token string) {
	var t model.VaultCustomerToken
	if err := orm.DB.Where(&model.VaultCustomerToken{ClientToken: token}).First(&t).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	// 获取账号信息
	var a model.VaultPersonalSecret
	if err := orm.DB.Where(&model.VaultPersonalSecret{ID: t.AccountId}).First(&a).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	// 更新Token使用时间
	if err := orm.DB.Model(&model.VaultCustomerToken{}).Where(&model.VaultCustomerToken{ClientToken: token}).
		Update(&model.VaultCustomerToken{UsedAt: time.Now()}).Error; err != nil {
		logger.Error(fmt.Sprintf("更新Token(%s)使用时间失败：%s", token, err.Error()))
	}

	version := strconv.Itoa(a.Version)
	data, err := getVaultPersonalSecretData(c, token, a.Type, a.Title, version)
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    20000,
		"data":    data,
		"message": "OK",
	})
}

func DeleteVaultPersonalSecret(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	var m model.VaultPersonalSecret
	if err := orm.DB.Where(&model.VaultPersonalSecret{ID: id}).First(&m).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	// 权限判断
	if m.CreatedBy != getCurrentUser(c) {
		errno.Abort(v.ErrValidation, errors.New("你不是私密信息所有者，无权删除"), c)
		return
	}

	client, err := createVaultClient("s.1oSauw6s9PkqYwKx8ghe6xVn")
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	// 开启事务
	tx := orm.DB.Begin()

	if err := tx.Delete(&m).Error; err != nil {
		tx.Rollback()
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	// 删除vault数据
	path := genVaultPersonalSecretPath(c, m.Type, m.Title)
	if _, err := client.Logical().Delete(path); err != nil {
		tx.Rollback()
		errno.Abort(v.ErrBind, err, c)
		return
	}

	tx.Commit()

	// 删除对应的policy
	name := genPersonalPolicyName(m.ID)
	if err := orm.DB.Delete(&model.VaultPolicy{}, &model.VaultPolicy{Name: name}).Error; err != nil {
		logger.Error("删除数据库vault policy记录失败：" + err.Error())
	}
	if err := client.Sys().DeletePolicy(name); err != nil {
		logger.Error("删除vault policy数据失败：" + err.Error())
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    20000,
		"message": "OK",
	})
}

func UpdateVaultPersonalSecret(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	var m model.VaultPersonalSecret
	if err := orm.DB.Where(&model.VaultPersonalSecret{ID: id}).First(&m).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	// 权限判断
	if m.CreatedBy != getCurrentUser(c) {
		errno.Abort(v.ErrValidation, errors.New("你不是私密信息所有者，无权修改"), c)
		return
	}

	client, err := createVaultClient("s.1oSauw6s9PkqYwKx8ghe6xVn")
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	// 开启事务
	tx := orm.DB.Begin()

	// 更新数据库记录
	c.BindJSON(&m)
	keys, secretData, err := parseVaultPersonalSecretData(m.Data, m.Version)
	if err != nil {
		errno.Abort(v.ErrDataParse, err, c)
		return
	}
	m.Keys = keys
	m.Version += 1
	if err := tx.Save(&m).Error; err != nil {
		tx.Rollback()
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	// 更新vault数据
	path := genVaultPersonalSecretPath(c, m.Type, m.Title)
	if _, err := client.Logical().Write(path, secretData); err != nil {
		tx.Rollback()
		errno.Abort(v.ErrBind, err, c)
		return
	}

	tx.Commit()

	c.JSON(http.StatusOK, gin.H{
		"code":    20000,
		"message": "OK",
	})
}

// 获取vault数据
func getVaultPersonalSecretData(c *gin.Context, token, typ, title, version string) (secretData map[string]interface{}, err error) {
	client, err := createVaultClient(token)
	if err != nil {
		return
	}

	path := genVaultPersonalSecretPath(c, typ, title)
	data := map[string][]string{
		"version": []string{version},
	}
	secret, err := client.Logical().ReadWithData(path, data)
	if err != nil {
		return
	}
	var dm struct {
		Data     map[string]interface{} `json:"data"`
		Metadata struct {
			Version int `json:"version"`
		} `json:"metadata"`
	}
	dbtye, _ := json.Marshal(secret.Data)
	if err = json.Unmarshal(dbtye, &dm); err != nil {
		return
	}
	secretData = dm.Data

	return
}

// 解析处理私密信息
func parseVaultPersonalSecretData(data json.RawMessage, cas int) (keys []string, secretData map[string]interface{}, err error) {
	var dl []map[string]interface{}
	if err = json.Unmarshal(data, &dl); err != nil {
		return
	}

	dataKV := make(map[string]interface{})
	for _, d := range dl {
		key := d["name"].(string)
		keys = append(keys, key)
		dataKV[key] = d["value"]
	}
	secretData = map[string]interface{}{
		"data": dataKV,
		"options": map[string]int{
			"cas": cas,
		},
	}

	return
}

// 生成路径
func genVaultPersonalSecretPath(c *gin.Context, typ, name string) string {
	return fmt.Sprintf("personal/data/%s/%s/%s", c.GetString("username"), typ, name)
}

// 生成策略名称
func genPersonalPolicyName(secretId int) string {
	return fmt.Sprintf("personal_secrets_%d_reader", secretId)
}
