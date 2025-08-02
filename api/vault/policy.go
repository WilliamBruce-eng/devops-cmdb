package vault

import (
	"net/http"
	"strconv"

	"Micro/plugin/errno"
	"Micro/util/url"
	"Micro/v"
	"cmdb/model"
	"cmdb/orm"

	"github.com/gin-gonic/gin"
)

func CreateVaultPolicy(c *gin.Context) {
	var m model.VaultPolicy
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

	m.Bind(c, "c")
	if err := tx.Create(&m).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	// Write a secret into vault
	if err := client.Sys().PutPolicy(m.Name, m.Rules); err != nil {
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

func GetVaultPolicyById(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	var m model.VaultPolicy
	if err := orm.DB.Where(&model.VaultPolicy{ID: id}).First(&m).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    20000,
		"data":    m,
		"message": "OK",
	})
}

func GetVaultPolicies(c *gin.Context) {
	p, err := url.GetParams(c)
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	var cnt int
	if err := orm.DB.Model(&model.VaultPolicy{}).Where(p.Where).Count(&cnt).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}
	var ml []model.VaultPolicy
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

func DeleteVaultPolicy(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	var m model.VaultPolicy
	if err := orm.DB.Where(&model.VaultPolicy{ID: id}).First(&m).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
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
	if err := client.Sys().DeletePolicy(m.Name); err != nil {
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
