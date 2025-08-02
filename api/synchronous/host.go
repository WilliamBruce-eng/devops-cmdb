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

type Host struct {
	OldId    int    `json:"oldId"`
	IP       string `json:"ip"`
	Hostname string `json:"hostname"`
	VM       bool   `json:"vm"`
}

// 同步主机
func SyncHost(h *Host) (err error) {
	url := APIServer + "/cmdb-migrate/new2old/syncHost"
	client := newClient()

	req, _ := json.Marshal(h)
	reqData, _ := http.NewRequest("POST", url, bytes.NewBuffer(req))
	reqData.Header.Set("Content-Type", "application/json")

	resData, err := client.Do(reqData)
	if err != nil {
		err = errors.New(fmt.Sprintf("调用老CMDB同步接口(%s)失败：%s", url, err.Error()))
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
