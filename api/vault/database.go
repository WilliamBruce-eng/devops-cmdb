package vault

import (
	"errors"
	"fmt"
	"net/http"
	"strings"

	"Micro/plugin/errno"
	"Micro/util/url"
	"Micro/v"
	"cmdb/model"
	"cmdb/orm"

	"github.com/gin-gonic/gin"
)

// 创建数据库连接
func CreateVaultDatabaseConnection(c *gin.Context) {
	var m model.VaultDatabaseConnection
	if err := c.Bind(&m); err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	client, err := createVaultClient("s.1oSauw6s9PkqYwKx8ghe6xVn")
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	// 开启事务
	tx := orm.DB.Begin()

	// 入库
	m.BaseModel.Bind(c, "c")
	if err := tx.Create(&m).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	var pluginName string
	var connectionURL string
	switch strings.ToLower(m.Type) {
	case "postgresql":
		pluginName = "postgresql-database-plugin"
		connectionURL = fmt.Sprintf("postgresql://{{username}}:{{password}}@%s:%d/%s?sslmode=disable", m.Host, m.Port, m.DbName)
	}

	secretData := map[string]interface{}{
		"backend":                 "database",
		"plugin_name":             pluginName,
		"name":                    m.DbName,
		"connection_url":          connectionURL,
		"username":                m.Username,
		"password":                m.Password,
		"max_open_connections":    4,
		"max_idle_connections":    0,
		"max_connection_lifetime": "0s",
		"verify_connection":       true,
	}

	secret, err := client.Logical().Write("database/config/"+m.DbName, secretData)
	if err != nil {
		tx.Rollback()
		errno.Abort(v.ErrBind, err, c)
		return
	}

	tx.Commit()

	c.JSON(http.StatusOK, gin.H{
		"code":    20000,
		"data":    secret,
		"message": "OK",
	})
}

func TestConnect(c *gin.Context) {
	var dac DbAccount
	if err := c.Bind(&dac); err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	if _, err := dac.Connect(); err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    20000,
		"message": "OK",
	})
}

// 获取数据库连接列表
func GetVaultDatabaseConnections(c *gin.Context) {
	p, err := url.GetParams(c)
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	var cnt int
	if err := orm.DB.Model(&model.VaultDatabaseConnection{}).Where(p.Where).Count(&cnt).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}
	var ml []model.VaultDatabaseConnection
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

func GetVaultDatabaseConnections1(c *gin.Context) {
	path := c.Query("path")
	if path == "" {
		errno.Abort(v.ErrBind, errors.New("请求参数path不能为空"), c)
		return
	}

	client, err := createVaultClient("s.1oSauw6s9PkqYwKx8ghe6xVn")
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	secret, err := client.Logical().List(path)
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    20000,
		"data":    secret,
		"message": "OK",
	})
}

// 创建数据库角色
func CreateVaultDatabaseRole(c *gin.Context) {
	var m model.VaultDatabaseRole
	if err := c.Bind(&m); err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}
	fmt.Println("body", m)

	client, err := createVaultClient("s.1oSauw6s9PkqYwKx8ghe6xVn")
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	// 开启事务
	tx := orm.DB.Begin()

	// 入库
	m.BaseModel.Bind(c, "c")
	if err := tx.Create(&m).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	secretData := map[string]interface{}{
		"backend":             "database",
		"path":                "roles",
		"db_name":             m.DbName,
		"name":                m.Name,
		"type":                m.Type,
		"default_ttl":         m.DefaultTTL,
		"max_ttl":             m.MaxTTL,
		"creation_statements": m.CreationStatements,
		"revocation_sql":      m.RevocationSql,
	}

	secret, err := client.Logical().Write("database/roles/"+m.Name, secretData)
	if err != nil {
		tx.Rollback()
		errno.Abort(v.ErrBind, err, c)
		return
	}

	tx.Commit()

	c.JSON(http.StatusOK, gin.H{
		"code":    20000,
		"data":    secret,
		"message": "OK",
	})
}

// 获取数据库角色列表
func GetVaultDatabaseRoles(c *gin.Context) {
	path := c.Query("path")
	if path == "" {
		errno.Abort(v.ErrBind, errors.New("请求参数path不能为空"), c)
		return
	}

	client, err := createVaultClient("s.1oSauw6s9PkqYwKx8ghe6xVn")
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	logical := client.Logical()
	secret, err := logical.List(path)
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}
	fmt.Println("secret", secret)

	keys, ok := secret.Data["keys"].([]interface{})
	if !ok {
		errno.Abort(v.ErrDataParse, err, c)
		return
	}
	fmt.Println("keys", keys)

	// 获取role详情
	roles := make([]interface{}, len(keys))
	for i, key := range keys {
		if resp, err := logical.Read("database/roles/" + key.(string)); err == nil {
			roles[i] = resp.Data
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 20000,
		"data": map[string]interface{}{
			"items": roles,
			"total": len(keys),
		},
		"message": "OK",
	})
}

// 生成database credential
func GenerateVaultDatabaseCredential(c *gin.Context) {
	path := c.Query("path")
	if path == "" {
		errno.Abort(v.ErrBind, errors.New("请求参数path不能为空"), c)
		return
	}

	client, err := createVaultClient("s.1oSauw6s9PkqYwKx8ghe6xVn")
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	secret, err := client.Logical().Read(path)
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    20000,
		"data":    secret,
		"message": "OK",
	})
}
