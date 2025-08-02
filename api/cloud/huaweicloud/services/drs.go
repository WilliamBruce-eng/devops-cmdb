package services

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/auth/basic"
	drs "github.com/huaweicloud/huaweicloud-sdk-go-v3/services/drs/v3"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/services/drs/v3/model"
	region "github.com/huaweicloud/huaweicloud-sdk-go-v3/services/drs/v3/region"
)

func ListDrs(c *gin.Context) {
	ak := "FCALHLBMR0AMN8X86FRP"
	sk := "nZUgEB7R2o5inJ0ylzjIH3sCGUEGkOv2zX729a32"

	var regionList = []string{
		"cn-north-4",
		"cn-north-1",
		"cn-south-1",
		"cn-east-3",
	}

	auth := basic.NewCredentialsBuilder().
		WithAk(ak).
		WithSk(sk).
		Build()

	var err error
	var response *model.ShowQuotasResponse

	for _, regionId := range regionList {
		client := drs.NewDrsClient(
			drs.DrsClientBuilder().
				WithRegion(region.ValueOf(regionId)).
				WithCredential(auth).
				Build())

		request := &model.ShowQuotasRequest{}
		response, err = client.ShowQuotas(request)
		if err == nil {
			fmt.Printf("%s: %+v\n", regionId, response)
			break
		} else {
			fmt.Println(err)
		}
	}

	c.JSON(http.StatusOK, response)
}
