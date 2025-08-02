package api

import (
	"fmt"
	"net/http"
	"strconv"

	"Micro/plugin/errno"
	"Micro/plugin/logger"
	"Micro/util/url"
	"Micro/v"
	"cmdb/model"
	"cmdb/orm"

	"github.com/gin-gonic/gin"
)

func CreateConfig(c *gin.Context) {
	var m model.Config
	if err := c.Bind(&m); err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}
	if err := m.Validate(); err != nil {
		errno.Abort(v.ErrValidation, err, c)
		return
	}

	m.BaseModel.Bind(c, "c")
	if err := orm.DB.Create(&m).Error; err != nil {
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

func GetConfigs(c *gin.Context) {
	p, err := url.GetParams(c)
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	var ml []model.Config
	var cnt int
	if err := orm.DB.Model(&model.Config{}).Where(p.Where).Count(&cnt).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}
	if err := orm.DB.Where(p.Where).Order(p.Order).
		Limit(p.Limit).Offset(p.Offset).Find(&ml).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	type data struct {
		Items []model.Config `json:"items"`
		Total int            `json:"total"`
	}

	type result struct {
		Code    int    `json:"code"`
		Data    data   `json:"data"`
		Message string `json:"message"`
	}

	var res = result{
		Code: 20000,
		Data: data{
			Items: ml,
			Total: cnt,
		},
		Message: "OK",
	}

	c.JSON(http.StatusOK, res)
}

func DeleteConfig(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	var m model.Config
	if err := orm.DB.Where(&model.Config{ID: id}).First(&m).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	m.BaseModel.Bind(c, "d", m.ID, orm.DB.NewScope(m).TableName())
	if err := orm.DB.Delete(&m).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}
	logger.Info(fmt.Sprintf("The deleted information is {ID:%d Type:%s Name:%s Categories:%s Filename:%s Content:%s Params:%s Status:%s BaseModel:%+v}",
		m.ID, m.Type, m.Name, string(m.Categories), m.Filename, m.Content, string(m.Params), m.Status, m.BaseModel))
	type result struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	}

	var res = result{Code: 20000, Message: "OK"}

	c.JSON(http.StatusOK, res)
}

func UpdateConfig(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	var m model.Config
	if err := orm.DB.Where(&model.Config{ID: id}).First(&m).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}
	c.BindJSON(&m)

	m.BaseModel.Bind(c, "u")
	if err := orm.DB.Save(&m).Error; err != nil {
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
