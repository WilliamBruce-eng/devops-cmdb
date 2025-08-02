package bill

import (
	"net/http"

	"Micro/plugin/errno"
	"Micro/v"
	"cmdb/model"
	"cmdb/orm"

	"github.com/gin-gonic/gin"
)

// 人工维护产品费用
func CreateBillProduct(c *gin.Context) {
	var body struct {
		ID     int     `json:"id" binding:"required"`
		Year   int     `json:"year" binding:"required"`
		Month  int     `json:"month" binding:"required"`
		Amount float64 `json:"amount"`
	}
	if err := c.Bind(&body); err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	var m model.BillProduct
	if err := orm.DB.FirstOrCreate(&m, model.BillProduct{
		TreeId: body.ID,
		Year:   body.Year,
		Month:  body.Month,
	}).Error; err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	m.Amount = body.Amount
	if err := orm.DB.Save(&m).Error; err != nil {
		errno.Abort(v.ErrBind, err, c)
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

// 定期获取并记录应用与实例使用情况
func storeAppInstances() {

}
