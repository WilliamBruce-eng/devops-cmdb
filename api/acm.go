package api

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

func CreateAcm(c *gin.Context) {
	var m model.Acm
	if err := c.Bind(&m); err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}
	if err := m.Validate(); err != nil {
		errno.Abort(v.ErrValidation, err, c)
		return
	}

	// 加密存储
	// m.Config = secret.Encrypt(m.Config)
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

func GetAcmById(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	var m model.Acm
	if err := orm.DB.Where(&model.Acm{ID: id}).First(&m).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	// 解密
	// m.Config = secret.Decrypt(m.Config)

	var res = struct {
		Code    int       `json:"code"`
		Data    model.Acm `json:"data"`
		Message string    `json:"message"`
	}{
		Code:    20000,
		Data:    m,
		Message: "OK",
	}

	c.JSON(http.StatusOK, res)
}

func GetAcms(c *gin.Context) {
	p, err := url.GetParams(c)
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	var ml []model.Acm
	var cnt int
	if err := orm.DB.Model(&model.Acm{}).Where(p.Where).Count(&cnt).Error; err != nil {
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
			Items []model.Acm `json:"items"`
			Total int         `json:"total"`
		}{
			Items: ml,
			Total: cnt,
		},
		Message: "OK",
	}

	c.JSON(http.StatusOK, res)
}

func DeleteAcm(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	var m model.Acm
	if err := orm.DB.Where(&model.Acm{ID: id}).First(&m).Error; err != nil {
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

func UpdateAcm(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	var m model.Acm
	if err := orm.DB.Where(&model.Acm{ID: id}).First(&m).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}
	c.ShouldBind(&m)

	// 加密存储
	// m.Config = secret.Encrypt(m.Config)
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
