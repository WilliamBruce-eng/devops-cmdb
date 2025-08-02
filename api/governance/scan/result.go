package scan

import (
	"errors"
	"net/http"
	"strconv"

	"Micro/plugin/errno"
	"Micro/util/url"
	"Micro/v"
	"cmdb/model/governance"
	"cmdb/orm"

	"github.com/gin-gonic/gin"
)

func GetScanResults(c *gin.Context) {
	p, err := url.GetParams(c)
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	var ml []*governance.ScanResult
	var cnt int
	if err := orm.DB.Model(&governance.ScanResult{}).Where(p.Where).Count(&cnt).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}
	if err := orm.DB.Where(p.Where).Order(p.Order).
		Limit(p.Limit).Offset(p.Offset).Find(&ml).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	// 获取端口对应的资源信息
	p2m, err := getPortModels()
	if err != nil {
		errno.Abort(v.ErrDatabase, errors.New("获取端口对应的资源列表时出错："+err.Error()), c)
	}
	for _, m := range ml {
		port := strconv.Itoa(int(m.Port))
		if models, ok := p2m[port]; ok {
			m.Models = models
		} else {
			m.Models = append(m.Models, map[string]interface{}{
				"id":   0,
				"name": "未知资源",
				"icon": "",
			})
		}
	}

	var res = struct {
		Code    int         `json:"code"`
		Data    interface{} `json:"data"`
		Message string      `json:"message"`
	}{
		Code: 20000,
		Data: struct {
			Items interface{} `json:"items"`
			Total int         `json:"total"`
		}{
			Items: ml,
			Total: cnt,
		},
		Message: "OK",
	}

	c.JSON(http.StatusOK, res)
}
