package synchronous

import (
	"net/http"
	"time"
)

var (
	APIServer = "http://10.65.4.191:7777"
)

type response struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data"`
	Message string      `json:"message"`
}

func newClient() *http.Client {
	return &http.Client{
		Timeout: time.Duration(120 * time.Second),
	}
}
