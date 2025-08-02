package alicloud

import (
	"encoding/json"

	"cmdb/model"
	"cmdb/orm"
	"cmdb/utils/secret"
)

var (
	// 实例InstanceId对应的key：[阿里云、CMDB]
	InstanceIdKeyMap = map[string]interface{}{
		"ecs":             []string{"InstanceId", "key_1621846220525"},
		"drds":            []string{"DrdsInstanceId", "key_1623302135513"},
		"rds":             []string{"DBInstanceId", "key_1623302135513"},
		"slb":             []string{"LoadBalancerId", "key_1606789276444"},
		"redis":           []string{"InstanceId", "key_1606788992773"},
		"cdn":             []string{"DomainName", "key_1623044714144"},
		"resourcemanager": []string{"Id", "key_1623313142445"},
		"eip":             []string{"AllocationId", "key_1623218362056"},
		"vpc":             []string{"VpcId", "key_1598496200138"},
		"nat":             []string{"NatGatewayId", "key_1598496200138"},
		"vswitch":         []string{"VSwitchId", "key_1598496200138"},
		"oss":             []string{"Name", "key_1606816198008"},
	}
)

type Config struct {
	// from请求参数
	Name string `json:"name" binding:"required"`

	RegionId        string `json:"regionId"`
	AccessKeyId     string `json:"accessKeyId"`
	AccessKeySecret string `json:"accessKeySecret"`
}

func GetConfig(key string) (cnf Config, err error) {
	var m model.Account
	if err := orm.DB.Where(&model.Account{Key: key}).First(&m).Error; err != nil {
		return cnf, err
	}

	// 解密
	m.Config = secret.Decrypt(m.Config)
	json.Unmarshal([]byte(m.Config), &cnf)
	cnf.RegionId = "cn-hangzhou"

	return
}
