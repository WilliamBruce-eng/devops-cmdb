package vault

import (
	"fmt"
	"net/http"

	"Micro/plugin/errno"
	"Micro/util/url"
	"Micro/v"
	"cmdb/utils/util"

	"github.com/gin-gonic/gin"
	govault "github.com/hashicorp/vault/api"
)

func CreateToken(c *gin.Context) {
	client, err := createVaultClient("s.1oSauw6s9PkqYwKx8ghe6xVn")
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	opts := &govault.TokenCreateRequest{
		DisplayName: "新token",
		TTL:         "30s",
	}
	secret, err := client.Auth().Token().Create(opts)
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}
	tokenID, _ := secret.TokenID()
	fmt.Println("tokenID", tokenID, secret)

	c.JSON(http.StatusOK, gin.H{
		"code":    20000,
		"data":    secret.Auth,
		"message": "OK",
	})
}

func GetTokenAccessors(c *gin.Context) {
	p, err := url.GetParams(c)
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	client, err := createVaultClient("s.1oSauw6s9PkqYwKx8ghe6xVn")
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	logical := client.Logical()
	sercet, err := logical.List("auth/token/accessors")
	if err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	accessors, ok := sercet.Data["keys"].([]interface{})
	if !ok {
		errno.Abort(v.ErrDataParse, err, c)
		return
	}

	// 模拟分页
	if p.Limit != -1 {
		start, end := util.SlicePage(p.Offset, p.Limit, len(accessors))
		accessors = accessors[start:end]
	}

	// 获取token详情
	tokens := make([]interface{}, len(accessors))
	for i, _ := range tokens {
		data := map[string]interface{}{
			"accessor": accessors[i],
		}
		// error may occur if accessor was invalid or expired, simply ignore it
		if resp, err := logical.Write("auth/token/lookup-accessor", data); err == nil {
			fmt.Println("resp.Data", resp.Data)
			tokens[i] = resp.Data
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 20000,
		"data": map[string]interface{}{
			"items": tokens,
			"total": len(accessors),
		},
		"message": "OK",
	})
}
