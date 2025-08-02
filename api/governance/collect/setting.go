package collect

import (
	"net/http"

	"Micro/plugin/errno"
	"Micro/v"
	"cmdb/model/governance"
	"cmdb/orm"

	"github.com/gin-gonic/gin"
)

func GetSettingById(c *gin.Context) {
	var m governance.CollectSetting
	if err := orm.DB.First(&m).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	var res = struct {
		Code    int         `json:"code"`
		Data    interface{} `json:"data"`
		Message string      `json:"message"`
	}{
		Code:    20000,
		Data:    m,
		Message: "OK",
	}

	c.JSON(http.StatusOK, res)
}

func UpdateSetting(c *gin.Context) {
	var res = struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	}{
		Code:    20000,
		Message: "OK",
	}

	var m governance.CollectSetting
	if err := orm.DB.First(&m).Error; err != nil {
		if err.Error() == "record not found" {
			// 创建
			if err := c.Bind(&m); err != nil {
				errno.Abort(v.ErrBind, err, c)
				return
			}

			m.BaseModel.Bind(c, "c")
			if err := orm.DB.Create(&m).Error; err != nil {
				errno.Abort(v.ErrDatabase, err, c)
				return
			}

			c.JSON(http.StatusOK, res)
			return
		}

		errno.Abort(v.ErrDatabase, err, c)
		return
	}
	c.ShouldBind(&m)

	m.BaseModel.Bind(c, "u")
	if err := orm.DB.Save(&m).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	c.JSON(http.StatusOK, res)
}
