package net

import (
	"errors"
	"fmt"
	"net"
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

func GetNetIps(c *gin.Context) {
	cidr := c.DefaultQuery("cidr", "")
	if cidr != "" {
		getNetIps(c, cidr)
		return
	}

	p, err := url.GetParams(c)
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	var ml []*model.NetIp
	var cnt int
	if err := orm.DB.Model(&model.NetIp{}).Where(p.Where).Count(&cnt).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}
	if err := orm.DB.Where(p.Where).Order(p.Order).
		Limit(p.Limit).Offset(p.Offset).Find(&ml).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	// 获取关联资源实例ID列表
	var ipIds []int
	for _, m := range ml {
		ipIds = append(ipIds, m.ID)
	}
	var ul []model.NetIpUsage
	if err := orm.DB.Where("ip_id in (?)", ipIds).Find(&ul).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}
	// 数据处理
	// ipId:[]instanceId
	ipInstances := make(map[int][]int)
	for _, u := range ul {
		if _, ok := ipInstances[u.IpId]; !ok {
			ipInstances[u.IpId] = []int{u.InstanceId}
		} else {
			ipInstances[u.IpId] = append(ipInstances[u.IpId], u.InstanceId)
		}
	}

	// 赋值
	for _, m := range ml {
		if _, ok := ipInstances[m.ID]; ok {
			m.InstanceIds = ipInstances[m.ID]
		} else {
			m.InstanceIds = make([]int, 0)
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

func getNetIps(c *gin.Context, cidr string) {
	if _, _, err := net.ParseCIDR(cidr); err != nil {
		errno.Abort(v.ErrValidation, errors.New(cidr+"不是正确的CIDR"), c)
		return
	}
	minIp, maxIp := getCidrIpRange(cidr)
	min := ip2Uint(minIp)
	max := ip2Uint(maxIp)

	var ips = make([]string, 0)
	for i := min; i <= max; i++ {
		ips = append(ips, int2Ip(int64(i)))
	}

	var res = struct {
		Code    int         `json:"code"`
		Data    interface{} `json:"data"`
		Message string      `json:"message"`
	}{
		Code: 20000,
		Data: struct {
			Items []string `json:"items"`
		}{
			Items: ips,
		},
		Message: "OK",
	}

	c.JSON(http.StatusOK, res)
}

func GetNetIpById(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	var m model.NetIp
	if err := orm.DB.Where(&model.NetIp{ID: id}).First(&m).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	var res = struct {
		Code    int         `json:"code"`
		Data    model.NetIp `json:"data"`
		Message string      `json:"message"`
	}{
		Code:    20000,
		Data:    m,
		Message: "OK",
	}

	c.JSON(http.StatusOK, res)
}

func DeleteNetIp(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	var m model.NetIp
	if err := orm.DB.Where(&model.NetIp{ID: id}).First(&m).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	if err := orm.DB.Delete(&m).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}
	logger.Info(fmt.Sprintf("The deleted information is %+v", m))

	var res = struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	}{
		Code:    20000,
		Message: "OK",
	}

	c.JSON(http.StatusOK, res)
}

func UpdateNetIp(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	var m model.NetIp
	if err := orm.DB.Where(&model.NetIp{ID: id}).First(&m).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}
	c.BindJSON(&m)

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
