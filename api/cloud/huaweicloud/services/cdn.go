package services

import (
	"Micro/plugin/logger"
	"cmdb/api/cloud/huaweicloud/config"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/auth/basic"
	cdn "github.com/huaweicloud/huaweicloud-sdk-go-v3/services/cdn/v1"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/services/cdn/v1/model"
	region "github.com/huaweicloud/huaweicloud-sdk-go-v3/services/cdn/v1/region"
)

func ListCdn(c *gin.Context) {
	ak := "FCALHLBMR0AMN8X86FRP"
	sk := "nZUgEB7R2o5inJ0ylzjIH3sCGUEGkOv2zX729a32"

	// 华为云区域列表，来源于github.com/huaweicloud/huaweicloud-sdk-go-v3/services/cdn/v1/region
	var regionList = []string{
		"cn-north-1",
		"ap-southeast-1",
	}

	var projectId string
	var response *model.ListDomainsResponse
	var err error

	for _, regionId := range regionList {
		projectId, err = config.GetProjectId(regionId)
		if err != nil {
			logger.Error(err)
			continue
		}

		auth := basic.NewCredentialsBuilder().
			WithAk(ak).
			WithSk(sk).
			WithProjectId(projectId).
			Build()

		client := cdn.NewCdnClient(
			cdn.CdnClientBuilder().
				WithRegion(region.ValueOf(regionId)).
				WithCredential(auth).
				Build())

		request := &model.ListDomainsRequest{}
		response, err = client.ListDomains(request)
		if err == nil {
			fmt.Printf("%+v\n", response)
		} else {
			fmt.Println(err)
		}
	}

	c.JSON(http.StatusOK, response)
}
