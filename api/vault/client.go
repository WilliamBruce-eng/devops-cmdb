package vault

import (
	govault "github.com/hashicorp/vault/api"
)

var (
	vaultServe = "http://172.16.5.52:32148"
)

func createVaultClient(token string) (client *govault.Client, err error) {
	config := govault.DefaultConfig()
	config.Address = vaultServe
	client, err = govault.NewClient(config)
	// Authenticate
	client.SetToken(token)

	return
}
