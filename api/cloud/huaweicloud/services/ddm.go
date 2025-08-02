package services

import (
	"fmt"
	"net/http"

	"Micro/plugin/logger"
	"cmdb/api/cloud/huaweicloud/config"

	"github.com/gin-gonic/gin"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/auth/basic"
	ddm "github.com/huaweicloud/huaweicloud-sdk-go-v3/services/ddm/v1"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/services/ddm/v1/model"
	region "github.com/huaweicloud/huaweicloud-sdk-go-v3/services/ddm/v1/region"
)

func ListDdm(c *gin.Context) {
	ak := "FCALHLBMR0AMN8X86FRP"
	sk := "nZUgEB7R2o5inJ0ylzjIH3sCGUEGkOv2zX729a32"

	// 华为云区域列表，来源于github.com/huaweicloud/huaweicloud-sdk-go-v3/services/ddm/v1/region
	var regionList = []string{
		"cn-southwest-2",
		"cn-south-2",
		"cn-north-4",
		"cn-east-3",
		"cn-east-2",
		"cn-north-1",
		"cn-south-1",
	}

	var projectId string
	var response *model.ListInstancesResponse
	var list []model.ShowInstanceBeanResponse
	var err error

	for _, regionId := range regionList {
		fmt.Println("regionId", regionId)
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

		client := ddm.NewDdmClient(
			ddm.DdmClientBuilder().
				WithRegion(region.ValueOf(regionId)).
				WithCredential(auth).
				Build())

		request := &model.ListInstancesRequest{}
		response, err = client.ListInstances(request)
		if err == nil {
			if len(*response.Instances) > 0 {
				fmt.Println(*response.Instances)
				for _, ins := range *response.Instances {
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
