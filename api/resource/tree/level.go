package tree

import (
	"errors"
	"net/http"
	"strconv"

	"Micro/plugin/errno"
	"Micro/util/url"
	"Micro/v"
	"cmdb/model/resource"
	"cmdb/orm"

	"github.com/gin-gonic/gin"
)

func CreateTreeLevel(c *gin.Context) {
	var m resource.TreeLevel
	if err := c.Bind(&m); err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}
	if err := m.Validate(); err != nil {
		errno.Abort(v.ErrValidation, err, c)
		return
	}

	// 开启事务
	tx := orm.DB.Begin()

	if err := tx.Create(&m).Error; err != nil {
		tx.Rollback()
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	if m.IsDefault {
		// 将之前的默认层级置为非默认
		sql := "update cmdb_tree_levels set is_default = false where id <> ? and is_default = true"
		if err := tx.Exec(sql, m.ID).Error; err != nil {
			tx.Rollback()
			errno.Abort(v.ErrDatabase, err, c)
			return
		}
	}

	tx.Commit()

	var res = struct {
		Code    int                `json:"code"`
		Data    resource.TreeLevel `json:"data"`
		Message string             `json:"message"`
	}{
		Code:    20000,
		Data:    m,
		Message: "OK",
	}

	c.JSON(http.StatusOK, res)
}

func GetTreeLevels(c *gin.Context) {
	p, err := url.GetParams(c)
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	var ml []resource.TreeLevel
	var cnt int
	if err := orm.DB.Model(&resource.TreeLevel{}).Where(p.Where).Count(&cnt).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}
	if err := orm.DB.Where(p.Where).Order(p.Order).
		Limit(p.Limit).Offset(p.Offset).Find(&ml).Error; err != nil {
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
			Items []resource.TreeLevel `json:"items"`
			Total int                  `json:"total"`
		}{
			Items: ml,
			Total: cnt,
		},
		Message: "OK",
	}

	c.JSON(http.StatusOK, res)
}

func DeleteTreeLevel(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	var m resource.TreeLevel
	if err := orm.DB.Where(&resource.TreeLevel{ID: id}).First(&m).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	// 判断是否为默认层级，默认层级不能删除
	if m.IsDefault {
		errno.Abort(v.ErrDatabase, errors.New("该层级为默认层级，不能删除！"), c)
		return
	}

	if err := orm.DB.Delete(&m).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}
	type result struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	}

	var res = result{Code: 20000, Message: "OK"}

	c.JSON(http.StatusOK, res)
}

func UpdateTreeLevel(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	var m resource.TreeLevel
	if err := orm.DB.Where(&resource.TreeLevel{ID: id}).First(&m).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}
	c.BindJSON(&m)

	// 开启事务
	tx := orm.DB.Begin()

	if err := tx.Save(&m).Error; err != nil {
		tx.Rollback()
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	if m.IsDefault {
		sql := "update cmdb_tree_levels set is_default = false where id <> ? and is_default = true"
		if err := tx.Exec(sql, m.ID).Error; err != nil {
			tx.Rollback()
			errno.Abort(v.ErrDatabase, err, c)
			return
		}
	}

	tx.Commit()

	var res = struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	}{Code: 20000, Message: "OK"}

	c.JSON(http.StatusOK, res)
}
