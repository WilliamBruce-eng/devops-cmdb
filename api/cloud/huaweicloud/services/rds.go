package services

import (
	"Micro/plugin/logger"
	"cmdb/api/cloud/huaweicloud/config"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/auth/basic"
	rds "github.com/huaweicloud/huaweicloud-sdk-go-v3/services/rds/v3"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/services/rds/v3/model"
	region "github.com/huaweicloud/huaweicloud-sdk-go-v3/services/rds/v3/region"
)

func ListRds(c *gin.Context) {
	ak := "FCALHLBMR0AMN8X86FRP"
	sk := "nZUgEB7R2o5inJ0ylzjIH3sCGUEGkOv2zX729a32"

	// 华为云区域列表，来源于github.com/huaweicloud/huaweicloud-sdk-go-v3/services/rds/v3/region
	var regionList = []string{
		"af-south-1",
		"cn-north-4",
		"cn-north-1",
		"cn-east-2",
		"cn-east-3",
		"cn-south-1",
		"cn-southwest-2",
		"ap-southeast-2",
		"ap-southeast-1",
		"ap-southeast-3",
		"ru-northwest-2",
	}

	var projectId string
	var response *model.ListInstancesResponse
	var list []model.InstanceResponse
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

		client := rds.NewRdsClient(
			rds.RdsClientBuilder().
				WithRegion(region.ValueOf(regionId)).
				WithCredential(auth).
				Build())

		request := &model.ListInstancesRequest{}
		// xLanguageRequest := model.GetListInstancesRequestXLanguageEnum().ZH_CN
		// request.XLanguage = &xLanguageRequest
		response, err = client.ListInstances(request)
		if err == nil {
			if len(*response.Instances) > 0 {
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
