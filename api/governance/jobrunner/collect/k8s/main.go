package k8s

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/ioutil"
	"log"
	"net/http"

	"Micro/plugin/errno"
	"Micro/v"
	"cmdb/api/governance/jobrunner/collect/config"

	"github.com/gin-gonic/gin"
)

func GetK8sDescribes(c *gin.Context) {
	typ := c.DefaultQuery("type", "")
	if typ == "" {
		errno.Abort(v.ErrValidation, errors.New("类型type不能为空"), c)
		return
	}

	var describe struct {
		Fields interface{} `json:"fields"`
		Value  interface{} `json:"value"`
	}

	switch typ {
	case "cluster":
		describe.Fields = getClusterFields()
		describe.Value = getClusterValues()
	}

	var res = struct {
		Code    int         `json:"code"`
		Data    interface{} `json:"data"`
		Message string      `json:"message"`
	}{
		Code:    20000,
		Data:    describe,
		Message: "OK",
	}

	c.JSON(http.StatusOK, res)
}

func getClusterFields() (fl []map[string]interface{}) {
	fl = []map[string]interface{}{
		{"label": "集群名称", "value": "name"},
		{"label": "Uid", "value": "uid"},
		{"label": "创建时间", "value": "creationTimestamp"},
		{"label": "附注", "value": "annotations", "children": []map[string]interface{}{
			{"label": "创建人", "value": "kubesphere.io/creator"},
			{"label": "描述", "value": "kubesphere.io/description"},
		}},
	}

	return
}

func getClusterValues() (vl map[string]interface{}) {
	vl = map[string]interface{}{
		"name":              "b-idc-test-20220106",
		"uid":               "f78bf305-8914-4862-9e9f-3e991098a14a",
		"creationTimestamp": "2022-01-10T08:19:37Z",
		"annotations": map[string]string{
			"kubesphere.io/creator":     "admin",
			"kubesphere.io/description": "B端新标准化测试环境。迁移用",
		},
	}

	return
}

// 数据采集
func Collect(way string, taskId, modelId, collectorId int, regions []interface{}, account config.Account,
	kv map[string]config.FieldConfig, dm map[string]interface{}) (succeeded, failed int, err error) {
	return
}

func getToken(host string, port int, username, password string) (token string, err error) {
	client := &http.Client{}

	url := fmt.Sprintf("http://%s:%d/kapis/iam.kubesphere.io/v1alpha2/login", host, port)
	r := struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}{
		Username: username,
		Password: password,
	}
	data, _ := json.Marshal(r)

	req, err := http.NewRequest("GET", url, bytes.NewBuffer(data))
	req.Header.Add("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		log.Fatal(err)
		return
	}
	defer resp.Body.Close()

	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		log.Fatal(err)
		fmt.Println(string(body))
		return
	}

	var response struct {
		AccessToken string `json:"access_token"`
	}
	json.Unmarshal(body, &response)

	return response.AccessToken, nil
}
