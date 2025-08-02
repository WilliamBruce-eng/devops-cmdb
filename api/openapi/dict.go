package openapi

import (
	"net/http"

	"Micro/plugin/errno"
	"Micro/v"
	"cmdb/model"
	"cmdb/orm"

	"github.com/gin-gonic/gin"
)

func GetDictByKey(c *gin.Context) {
	key := c.Param("key")

	var m model.Dict
	if err := orm.DB.Where(&model.Dict{Key: key}).First(&m).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	var res = struct {
		Code    int        `json:"code"`
		Data    model.Dict `json:"data"`
		Message string     `json:"message"`
	}{
		Code:    20000,
		Data:    m,
		Message: "OK",
	}

	c.JSON(http.StatusOK, res)
}
