package services

import (
	"Micro/plugin/logger"
	"cmdb/api/cloud/huaweicloud/config"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/auth/basic"
	vpc "github.com/huaweicloud/huaweicloud-sdk-go-v3/services/vpc/v3"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/services/vpc/v3/model"
	region "github.com/huaweicloud/huaweicloud-sdk-go-v3/services/vpc/v3/region"
)

func ListVpc(c *gin.Context) {
	ak := "FCALHLBMR0AMN8X86FRP"
	sk := "nZUgEB7R2o5inJ0ylzjIH3sCGUEGkOv2zX729a32"

	// 华为云区域列表，来源于github.com/huaweicloud/huaweicloud-sdk-go-v3/services/vpc/v3/region
	var regionList = []string{
		"af-south-1",
		"cn-north-4",
		"cn-north-1",
		"cn-east-2",
		"cn-east-3",
		"cn-south-1",
		"cn-southwest-2",
		"ap-southeast-2",
		"cn-north-9",
		"ap-southeast-1",
		"ap-southeast-3",
	}

	var projectId string
	var response *model.ListVpcsResponse
	var list []model.Vpc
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

		client := vpc.NewVpcClient(
			vpc.VpcClientBuilder().
				WithRegion(region.ValueOf(regionId)).
				WithCredential(auth).
				Build())

		request := &model.ListVpcsRequest{}
		response, err = client.ListVpcs(request)
		if err == nil {
			if len(*response.Vpcs) > 0 {
				for _, ins := range *response.Vpcs {
					list = append(list, ins)
				}
			}
		} else {
			fmt.Println(err)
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
			Items: list,
			Total: len(list),
		},
		Message: "OK",
	}

	c.JSON(http.StatusOK, res)
}
