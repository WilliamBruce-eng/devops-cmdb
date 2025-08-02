package alicloud

import (
	"net/http"

	"github.com/gorilla/websocket"
)

/* Websocket */
var upGrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	// 允许跨域
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

// 需要导入的实例ID
type wsMessage struct {
	InstanceIds []string `json:"InstanceIds"`
}
