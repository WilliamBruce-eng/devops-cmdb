package synchronous

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/ioutil"
	"net/http"

	"Micro/plugin/logger"
)

type ClusterHost struct {
	ClusterName string   `json:"clusterName"`
	IpList      []string `json:"ipList"`
}

// 同步集群主机关系
func SyncClusterHost(ch *ClusterHost) (err error) {
	url := APIServer + "/cmdb-migrate/new2old/syncClusterHost"
	client := newClient()

	req, _ := json.Marshal(ch)
	reqData, _ := http.NewRequest("POST", url, bytes.NewBuffer(req))
	reqData.Header.Set("Content-Type", "application/json")

	resData, err := client.Do(reqData)
	if err != nil {
		err = errors.New(fmt.Sprintf("调用老CMDB同步接口(%s)失败: %s", url, err.Error()))
		return
	}

	respData, _ := ioutil.ReadAll(resData.Body)
	var resp response
	json.Unmarshal(respData, &resp)
	if !resp.Success {
		logger.Debug(fmt.Sprintf("接口返回数据：%v", resp))
		err = errors.New(resp.Message)
	}

	return
}
