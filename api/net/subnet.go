package net

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"net"
	"net/http"
	"strconv"
	"strings"

	"Micro/plugin/errno"
	"Micro/v"
	"cmdb/model"
	"cmdb/orm"

	"github.com/gin-gonic/gin"
)

func CreateNetSubnet(c *gin.Context) {
	var m model.NetSubnet
	if err := c.Bind(&m); err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}
	if err := m.Validate(); err != nil {
		errno.Abort(v.ErrValidation, err, c)
		return
	}

	m.BaseModel.Bind(c, "c")
	if err := createSubnet(m); err != nil {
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

func createSubnet(m model.NetSubnet) error {
	if _, _, err := net.ParseCIDR(m.Name); err != nil {
		return errors.New(m.Name + "不是正确的CIDR")
	}

	// 开启事务
	tx := orm.DB.Begin()

	if err := tx.Create(&m).Error; err != nil {
		tx.Rollback()
		return errors.New("添加子网失败：" + err.Error())
	}

	// 创建IP(批量)
	minIp, maxIp := getCidrIpRange(m.Name)
	min := ip2Uint(minIp)
	max := ip2Uint(maxIp)

	var isReserved = make(map[string]bool)
	for _, ip := range m.Reserves {
		isReserved[ip] = true
	}

	var values []string
	for i := min; i <= max; i++ {
		ip := int2Ip(int64(i))
		value := fmt.Sprintf("(%d, '%s', %v)", m.ID, ip, isReserved[ip])
		values = append(values, value)
	}

	var sql = "insert into cmdb_net_ips(subnet_id, address, reserve) values" + strings.Join(values, ",")
	if err := tx.Exec(sql).Error; err != nil {
		tx.Rollback()
		return errors.New("创建子网IP列表失败：" + err.Error())
	}

	tx.Commit()

	return nil
}

func GetNetSubnetById(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	var m model.NetSubnet
	if err := orm.DB.Where(&model.NetSubnet{ID: id}).First(&m).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	// 获取保留地址
	var ips []model.NetIp
	if err := orm.DB.Select("address").Where(&model.NetIp{SubnetId: id, Reserve: true}).Find(&ips).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}
	for _, ip := range ips {
		m.Reserves = append(m.Reserves, ip.Address)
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

func DeleteNetSubnet(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	var m model.NetSubnet
	if err := orm.DB.Where(&model.NetSubnet{ID: id}).First(&m).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	// 判断网段中IP是否有被使用
	var ips []model.NetIp
	var sql = "select ip.id from cmdb_net_ips ip,cmdb_net_ip_usages us where ip.id = us.ip_id and ip.subnet_id = ?"
	if err := orm.DB.Raw(sql, m.ID).Scan(&ips).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	if len(ips) > 0 {
		errno.Abort(v.ErrDatabase, errors.New("该网段下有IP已在使用，不能删除"), c)
		return
	}

	// 开启事务
	tx := orm.DB.Begin()

	// 删除网段
	m.BaseModel.Bind(c, "d", m.ID, orm.DB.NewScope(m).TableName())
	if err := tx.Delete(&m).Error; err != nil {
		tx.Rollback()
		errno.Abort(v.ErrDatabase, err, c)
		return
	}
	// 删除网段对应的IP
	if err := tx.Delete(&model.NetIp{}, &model.NetIp{SubnetId: id}).Error; err != nil {
		tx.Rollback()
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	tx.Commit()

	var res = struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	}{Code: 20000, Message: "OK"}

	c.JSON(http.StatusOK, res)
}

func UpdateNetSubnet(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	var m model.NetSubnet
	if err := orm.DB.Where(&model.NetSubnet{ID: id}).First(&m).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}
	c.BindJSON(&m)

	// 开启事务
	tx := orm.DB.Begin()

	// 保留地址处理
	if err := tx.Model(&model.NetIp{}).Where("subnet_id = ? AND reserve = true AND address NOT IN (?)", m.ID, m.Reserves).
		Update("reserve", false).Error; err != nil {
		tx.Rollback()
		errno.Abort(v.ErrDatabase, err, c)
		return
	}
	if err := tx.Model(&model.NetIp{}).Where("subnet_id = ? AND reserve = false AND address IN (?)", m.ID, m.Reserves).
		Update("reserve", true).Error; err != nil {
		tx.Rollback()
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	m.BaseModel.Bind(c, "u")
	if err := tx.Save(&m).Error; err != nil {
		tx.Rollback()
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	tx.Commit()

	var res = struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	}{
		Code:    20000,
		Message: "OK",
	}

	c.JSON(http.StatusOK, res)
}

// 获取CIDR最大最小IP
func getCidrIpRange(cidr string) (string, string) {
	ip := strings.Split(cidr, "/")[0]
	ipSegs := strings.Split(ip, ".")
	maskLen, _ := strconv.Atoi(strings.Split(cidr, "/")[1])
	seg3MinIp, seg3MaxIp := getIpSeg3Range(ipSegs, maskLen)
	seg4MinIp, seg4MaxIp := getIpSeg4Range(ipSegs, maskLen)
	ipPrefix := ipSegs[0] + "." + ipSegs[1] + "."

	return ipPrefix + strconv.Itoa(seg3MinIp) + "." + strconv.Itoa(seg4MinIp),
		ipPrefix + strconv.Itoa(seg3MaxIp) + "." + strconv.Itoa(seg4MaxIp)
}

// 计算CIDR地址范围内可拥有的IP数量
func getCidrIpNum(maskLen int) uint {
	cidrIpNum := uint(0)
	var i uint = uint(32 - maskLen - 1)
	for ; i >= 1; i-- {
		cidrIpNum += 1 << i
	}
	return cidrIpNum
}

// 获取Cidr的掩码
func getCidrIpMask(maskLen int) string {
	// ^uint32(0)二进制为32个比特1，通过向左位移，得到CIDR掩码的二进制
	cidrMask := ^uint32(0) << uint(32-maskLen)
	// 计算CIDR掩码的四个片段，将想要得到的片段移动到内存最低8位后，将其强转为8位整型，从而得到
	cidrMaskSeg1 := uint8(cidrMask >> 24)
	cidrMaskSeg2 := uint8(cidrMask >> 16)
	cidrMaskSeg3 := uint8(cidrMask >> 8)
	cidrMaskSeg4 := uint8(cidrMask & uint32(255))

	return fmt.Sprint(cidrMaskSeg1) + "." + fmt.Sprint(cidrMaskSeg2) + "." + fmt.Sprint(cidrMaskSeg3) + "." + fmt.Sprint(cidrMaskSeg4)
}

// 得到第三段IP的区间（第一片段.第二片段.第三片段.第四片段）
func getIpSeg3Range(ipSegs []string, maskLen int) (int, int) {
	if maskLen > 24 {
		segIp, _ := strconv.Atoi(ipSegs[2])
		return segIp, segIp
	}
	ipSeg, _ := strconv.Atoi(ipSegs[2])
	return getIpSegRange(uint8(ipSeg), uint8(24-maskLen))
}

// 得到第四段IP的区间（第一片段.第二片段.第三片段.第四片段）
func getIpSeg4Range(ipSegs []string, maskLen int) (int, int) {
	ipSeg, _ := strconv.Atoi(ipSegs[3])
	segMinIp, segMaxIp := getIpSegRange(uint8(ipSeg), uint8(32-maskLen))
	return segMinIp + 1, segMaxIp - 1
}

// 根据用户输入的基础IP地址和CIDR掩码计算一个IP片段的区间
func getIpSegRange(userSegIp, offset uint8) (int, int) {
	var ipSegMax uint8 = 255
	netSegIp := ipSegMax << offset
	segMinIp := netSegIp & userSegIp
	segMaxIp := userSegIp&(255<<offset) | ^(255 << offset)
	return int(segMinIp), int(segMaxIp)
}

// IP到数字
func ip2Uint(ip string) uint32 {
	var long uint32
	binary.Read(bytes.NewBuffer(net.ParseIP(ip).To4()), binary.BigEndian, &long)
	return long
}

// 数字到IP
func int2Ip(ipInt int64) string {
	// need to do two bit shifting and “0xff” masking
	b0 := strconv.FormatInt((ipInt>>24)&0xff, 10)
	b1 := strconv.FormatInt((ipInt>>16)&0xff, 10)
	b2 := strconv.FormatInt((ipInt>>8)&0xff, 10)
	b3 := strconv.FormatInt((ipInt & 0xff), 10)
	return b0 + "." + b1 + "." + b2 + "." + b3
}
