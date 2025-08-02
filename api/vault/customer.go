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
	govault "github.com/hashicorp/vault/api"
)

const creatorRules = `# %s
path "customer/%s/%s" {
  capabilities = ["list", "create", "read", "delete"]
}
`
const readerRules = `# %s
path "customer/%s/%s" {
  capabilities = ["list", "read"]
}
`

func CreateVaultCustomerAccount(c *gin.Context) {
	var m model.VaultCustomerAccount
	if err := c.Bind(&m); err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	// 账号信息处理
	// m.Data格式: [{name:'xxx',value:'yyy'},{}]
	keys, secretData, err := parseAccountData(m.Data)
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

	// 管理员
	m.Admin = getCurrentUser(c)
	m.BaseModel.Bind(c, "c")
	if err := tx.Create(&m).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	// 创建policy
	name := genCustomerPolicyName(m.ID)
	var vp = model.VaultPolicy{
		Name:  name,
		Rules: fmt.Sprintf(readerRules, name, m.Customer, m.Name),
	}
	vp.BaseModel.Bind(c, "c")
	if err := tx.Create(&vp).Error; err != nil {
		tx.Rollback()
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	// Write a secret into vault
	path := genVaultCustomerAccountPath(m.Customer, m.Name)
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

func GetVaultCustomerAccountById(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	var m model.VaultCustomerAccount
	if err := orm.DB.Where(&model.VaultCustomerAccount{ID: id}).First(&m).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	// 权限判断
	if m.Admin != getCurrentUser(c) {
		errno.Abort(v.ErrValidation, errors.New("你不是账号管理员，无权查看"), c)
		return
	}

	data, err := getVaultSecretData(m.Customer, m.Name, "s.1oSauw6s9PkqYwKx8ghe6xVn")
	if err != nil {
		errno.Abort(v.ErrPermission, err, c)
		return
	}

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

func GetVaultCustomerAccounts(c *gin.Context) {
	token := c.Query("token")
	// 通过token获取账号信息
	if token != "" {
		getVaultCustomerAccountByToken(c, token)
		return
	}

	p, err := url.GetParams(c)
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	var cnt int
	if err := orm.DB.Model(&model.VaultCustomerAccount{}).Where(p.Where).Count(&cnt).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}
	var ml []*model.VaultCustomerAccount
	if err := orm.DB.Where(p.Where).Order(p.Order).
		Limit(p.Limit).Offset(p.Offset).Find(&ml).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	// 统计token数量
	var accountIds []int
	for _, m := range ml {
		accountIds = append(accountIds, m.ID)
	}
	var rows []struct {
		AccountId int `json:"account_id"`
		Count     int `json:"count"`
	}
	if err := orm.DB.Model(&model.VaultCustomerToken{}).Select("account_id,count(*) AS count").
		Where("account_id IN (?)", accountIds).Group("account_id").Scan(&rows).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}
	accountTokens := make(map[int]int)
	for _, row := range rows {
		accountTokens[row.AccountId] = row.Count
	}
	for _, m := range ml {
		m.Tokens = accountTokens[m.ID]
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
func getVaultCustomerAccountByToken(c *gin.Context, token string) {
	var t model.VaultCustomerToken
	if err := orm.DB.Where(&model.VaultCustomerToken{ClientToken: token}).First(&t).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	// 获取账号信息
	var a model.VaultCustomerAccount
	if err := orm.DB.Where(&model.VaultCustomerAccount{ID: t.AccountId}).First(&a).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	// 更新Token使用时间
	if err := orm.DB.Model(&model.VaultCustomerToken{}).Where(&model.VaultCustomerToken{ClientToken: token}).
		Update(&model.VaultCustomerToken{UsedAt: time.Now()}).Error; err != nil {
		logger.Error(fmt.Sprintf("更新Token(%s)使用时间失败：%s", token, err.Error()))
	}

	data, err := getVaultSecretData(a.Customer, a.Name, token)
	if err != nil {
		errno.Abort(v.ErrPermission, err, c)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    20000,
		"data":    data,
		"message": "OK",
	})
}

func DeleteVaultCustomerAccount(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	var m model.VaultCustomerAccount
	if err := orm.DB.Where(&model.VaultCustomerAccount{ID: id}).First(&m).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	// 权限判断
	if m.Admin != getCurrentUser(c) {
		errno.Abort(v.ErrValidation, errors.New("你不是账号管理员，无权删除"), c)
		return
	}

	client, err := createVaultClient("s.1oSauw6s9PkqYwKx8ghe6xVn")
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	// 开启事务
	tx := orm.DB.Begin()

	m.BaseModel.Bind(c, "d", m.ID, orm.DB.NewScope(m).TableName())
	if err := tx.Delete(&m).Error; err != nil {
		tx.Rollback()
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	// 删除vault数据
	path := genVaultCustomerAccountPath(m.Customer, m.Name)
	if _, err := client.Logical().Delete(path); err != nil {
		tx.Rollback()
		errno.Abort(v.ErrBind, err, c)
		return
	}

	tx.Commit()

	// 删除对应的policy
	name := genCustomerPolicyName(m.ID)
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

func UpdateVaultCustomerAccount(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	var m model.VaultCustomerAccount
	if err := orm.DB.Where(&model.VaultCustomerAccount{ID: id}).First(&m).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	// 权限判断
	if m.Admin != getCurrentUser(c) {
		errno.Abort(v.ErrValidation, errors.New("你不是账号管理员，无权修改"), c)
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
	keys, secretData, err := parseAccountData(m.Data)
	if err != nil {
		errno.Abort(v.ErrDataParse, err, c)
		return
	}
	m.Keys = keys
	m.BaseModel.Bind(c, "u")
	if err := tx.Save(&m).Error; err != nil {
		tx.Rollback()
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	// 更新vault数据
	path := genVaultCustomerAccountPath(m.Customer, m.Name)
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

// 转让管理员
func TransferVaultCustomerAccountAdmin(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	var body struct {
		Admin string `json:"admin" binding:"required"`
	}
	if err := c.Bind(&body); err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	var m model.VaultCustomerAccount
	if err := orm.DB.Where(&model.VaultCustomerAccount{ID: id}).First(&m).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	// 权限判断
	if m.Admin != getCurrentUser(c) {
		errno.Abort(v.ErrValidation, errors.New("你不是账号管理员，无权修改"), c)
		return
	}

	// 更新admin
	m.Admin = body.Admin
	m.BaseModel.Bind(c, "u")
	if err := orm.DB.Save(&m).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    20000,
		"message": "OK",
	})
}

// 创建第三方账号信息Token（查询用）
func CreateVaultCustomerToken(c *gin.Context) {
	var m model.VaultCustomerToken
	if err := c.Bind(&m); err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	client, err := createVaultClient("s.1oSauw6s9PkqYwKx8ghe6xVn")
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	now := time.Now()
	displayName := fmt.Sprintf("CA%d_%s", m.AccountId, now.Format("2006-01-02 15:04:05"))
	policy := fmt.Sprintf("customer_accounts_%d_reader", m.AccountId)
	if m.LeaseDuration == 0 {
		m.LeaseDuration = 300
	}
	ttl := fmt.Sprintf("%ds", m.LeaseDuration)
	opts := &govault.TokenCreateRequest{
		DisplayName: displayName,
		Policies:    []string{policy},
		NumUses:     1,
		TTL:         ttl,
	}
	secret, err := client.Auth().Token().Create(opts)
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	m.DisplayName = displayName
	m.ClientToken, _ = secret.TokenID()
	m.Accessor, _ = secret.TokenAccessor()
	// 计算Token超时时间
	duration, _ := time.ParseDuration(ttl)
	m.ExpiredAt = now.Add(duration)
	if err := orm.DB.Create(&m).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 20000,
		"data": map[string]interface{}{
			"token": m.ClientToken,
			"ttl":   m.LeaseDuration,
		},
		"message": "OK",
	})
}

// 获取token列表
func GetVaultCustomerTokens(c *gin.Context) {
	p, err := url.GetParams(c)
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	var cnt int
	if err := orm.DB.Model(&model.VaultCustomerToken{}).Where(p.Where).Count(&cnt).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}
	var ml []model.VaultCustomerToken
	if err := orm.DB.Select("id,display_name,lease_duration,expired_at,used_at").Where(p.Where).
		Order(p.Order).Limit(p.Limit).Offset(p.Offset).Find(&ml).Error; err != nil {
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

// 获取vault数据
func getVaultSecretData(customer, name, token string) (data map[string]interface{}, err error) {
	client, err := createVaultClient(token)
	if err != nil {
		return
	}

	path := genVaultCustomerAccountPath(customer, name)
	secret, err := client.Logical().Read(path)
	if err != nil {
		return
	}

	return secret.Data, nil
}

// 解析处理账号信息
func parseAccountData(data json.RawMessage) (keys []string, secretData map[string]interface{}, err error) {
	var dl []map[string]interface{}
	if err = json.Unmarshal(data, &dl); err != nil {
		return
	}
	secretData = make(map[string]interface{})
	for _, d := range dl {
		key := d["name"].(string)
		keys = append(keys, key)
		secretData[key] = d["value"]
	}

	return
}

// 生成第三方账号路径
func genVaultCustomerAccountPath(customer, name string) string {
	return fmt.Sprintf("customer/%s/%s", customer, name)
}

// 生成第三方账号策略名称
func genCustomerPolicyName(accountId int) string {
	return fmt.Sprintf("customer_accounts_%d_reader", accountId)
}
