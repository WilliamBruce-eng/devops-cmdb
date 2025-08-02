package openapi

import (
	"errors"
	"net/http"

	"Micro/plugin/errno"
	"Micro/v"
	"cmdb/model"
	"cmdb/orm"

	"github.com/gin-gonic/gin"
)

func GetWebBuild(c *gin.Context) {
	customer := c.Query("customer")
	if customer == "" {
		errno.Abort(v.ErrBind, errors.New("参数customer不能为空"), c)
		return
	}
	env := c.Query("env")
	if customer == "" {
		errno.Abort(v.ErrBind, errors.New("参数env不能为空"), c)
		return
	}

	var m model.WebBuild
	if err := orm.DB.Where(&model.WebBuild{Customer: customer}).Where("? = ANY(envs)", env).First(&m).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    20000,
		"data":    m,
		"message": "OK",
	})
}
