package vault

import (
	"net/http"

	"Micro/plugin/errno"
	"Micro/v"

	"github.com/gin-gonic/gin"
	govault "github.com/hashicorp/vault/api"
)

// enable engine
func MountEngine(c *gin.Context) {
	var body struct {
		Type        string `json:"type"`
		Path        string `json:"path"`
		Description string `json:"description"`
	}
	if err := c.Bind(&body); err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	client, err := createVaultClient("s.1oSauw6s9PkqYwKx8ghe6xVn")
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	mountInput := &govault.MountInput{
		Type:        body.Type,
		Description: body.Description,
	}
	if err := client.Sys().Mount(body.Path, mountInput); err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    20000,
		"data":    nil,
		"message": "OK",
	})
}

// revoke lease
func RevokeLease(c *gin.Context) {
	var body struct {
		LeaseId string `json:"lease_id" binding:"required"`
	}
	if err := c.Bind(&body); err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	client, err := createVaultClient("s.1oSauw6s9PkqYwKx8ghe6xVn")
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	// leaseId := "database/creds/curator/9f74s8vKZDQzBIC94MNFFJuj"
	if err := client.Sys().Revoke(body.LeaseId); err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    20000,
		"message": "OK",
	})
}

// list auth
func ListAuth(c *gin.Context) {
	client, err := createVaultClient("s.1oSauw6s9PkqYwKx8ghe6xVn")
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	auths, err := client.Sys().ListAuth()
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    20000,
		"data":    auths,
		"message": "OK",
	})
}
