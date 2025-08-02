package vault

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"Micro/plugin/errno"
	"Micro/v"

	"github.com/gin-gonic/gin"
)

func CreateKV(c *gin.Context) {
	var body struct {
		Path string          `json:"path" binding:"required"`
		Data json.RawMessage `json:"data" binding:"required"`
	}
	if err := c.Bind(&body); err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}
	fmt.Println("body", body)

	client, err := createVaultClient("s.1oSauw6s9PkqYwKx8ghe6xVn")
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	// Write a secret
	var data map[string]interface{}
	json.Unmarshal(body.Data, &data)
	secretData := map[string]interface{}{
		"data": data,
	}
	fmt.Println("secretData", secretData)

	secret, err := client.Logical().Write(body.Path, secretData)
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    20000,
		"data":    secret,
		"message": "OK",
	})
}

func GetKV(c *gin.Context) {
	path := c.Query("path")
	if path == "" {
		errno.Abort(v.ErrBind, errors.New("参数path不能为空"), c)
		return
	}

	client, err := createVaultClient("s.1oSauw6s9PkqYwKx8ghe6xVn")
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	secret, err := client.Logical().Read(path)
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    20000,
		"data":    secret,
		"message": "OK",
	})
}

func ListKVs(c *gin.Context) {
	path := c.Query("path")
	if path == "" {
		errno.Abort(v.ErrBind, errors.New("请求参数path不能为空"), c)
		return
	}

	client, err := createVaultClient("s.1oSauw6s9PkqYwKx8ghe6xVn")
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	secret, err := client.Logical().List(path)
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    20000,
		"data":    secret,
		"message": "OK",
	})
}
