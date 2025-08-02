package bill

import (
	"fmt"

	"github.com/gin-gonic/gin"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/auth/global"
	bss "github.com/huaweicloud/huaweicloud-sdk-go-v3/services/bss/v2"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/services/bss/v2/model"
	region "github.com/huaweicloud/huaweicloud-sdk-go-v3/services/bss/v2/region"
)

func HandleHuaweiCloudBill(c *gin.Context) {
	ak := "FCALHLBMR0AMN8X86FRP"
	sk := "nZUgEB7R2o5inJ0ylzjIH3sCGUEGkOv2zX729a32"

	auth := global.NewCredentialsBuilder().
		WithAk(ak).
		WithSk(sk).
		Build()

	client := bss.NewBssClient(
		bss.BssClientBuilder().
			WithRegion(region.ValueOf("cn-north-1")).
			WithCredential(auth).
			Build())

	request := &model.ListSubcustomerMonthlyBillsRequest{}
	request.Cycle = "2021-11"
	request.ChargeMode = "1"
	response, err := client.ListSubcustomerMonthlyBills(request)
	if err == nil {
		fmt.Printf("%+v\n", response)
	} else {
		fmt.Println(err)
	}
}
