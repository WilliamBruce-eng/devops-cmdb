package collect

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"Micro/plugin/errno"
	"Micro/plugin/logger"
	"Micro/util/url"
	"Micro/v"
	"cmdb/model/governance"
	"cmdb/model/resource"
	"cmdb/orm"

	"github.com/gin-gonic/gin"
)

func CreateCollector(c *gin.Context) {
	var m governance.Collector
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

	var res = struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	}{
		Code:    20000,
		Message: "OK",
	}

	c.JSON(http.StatusOK, res)
}

func GetCollectorById(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	var m governance.Collector
	if err := orm.DB.Where(&governance.Collector{ID: id}).First(&m).Error; err != nil {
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

func GetCollectors(c *gin.Context) {
	p, err := url.GetParams(c)
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	modelIds := c.DefaultQuery("model_ids", "")
	if modelIds != "" {
		collectorIds, err := getCollectorIds(strings.Split(modelIds, ";"))
		if err != nil {
			errno.Abort(v.ErrDatabase, errors.New("获取模型自动采集器出错："+err.Error()), c)
			return
		}
		if len(collectorIds) == 0 {
			errno.Abort(v.ErrDatabase, errors.New("模型的数据来源未配置自动采集，请先配置后再试"), c)
			return
		}
		p.Where = fmt.Sprintf("id in (%v)", strings.Join(collectorIds, ","))
	}

	var ml []*governance.Collector
	var cnt int
	if err := orm.DB.Model(&governance.Collector{}).Where(p.Where).Count(&cnt).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}
	fields := c.DefaultQuery("fields", "*")
	if err := orm.DB.Select(fields).Where(p.Where).Order(p.Order).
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

func getCollectorIds(modelIds []string) ([]string, error) {
	var ml []resource.Model
	if err := orm.DB.Where("id in (?)", modelIds).Find(&ml).Error; err != nil {
		return nil, err
	}

	type attribute struct {
		FormDesc map[string]map[string]struct {
			Method    int `json:"method"`
			Collector struct {
				ID int `json:"id"`
			} `json:"collector"`
		} `json:"formDesc"`
	}

	var collectorIds []string
	for _, m := range ml {
		var attr attribute
		json.Unmarshal(m.Attribute, &attr)

		for _, v := range attr.FormDesc {
			for k1, v1 := range v {
				if strings.Contains(k1, "dataSource") {
					if v1.Method == 3 { // 自动采集
						collectorIds = append(collectorIds, strconv.Itoa(v1.Collector.ID))
					}
				}
			}
		}
	}

	return collectorIds, nil
}

func DeleteCollector(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	var m governance.Collector
	if err := orm.DB.Where(&governance.Collector{ID: id}).First(&m).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	m.BaseModel.Bind(c, "d", m.ID, orm.DB.NewScope(m).TableName())
	if err := orm.DB.Delete(&m).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}
	logger.Info(fmt.Sprintf("The deleted information is {ID:%d Name:%s Fields:%s Sample:%s BaseModel:%+v}",
		m.ID, m.Name, string(m.Fields), string(m.Value), m.BaseModel))

	var res = struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	}{
		Code:    20000,
		Message: "OK",
	}

	c.JSON(http.StatusOK, res)
}

func UpdateCollector(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	var m governance.Collector
	if err := orm.DB.Where(&governance.Collector{ID: id}).First(&m).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}
	c.BindJSON(&m)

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
