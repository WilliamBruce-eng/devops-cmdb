package config

import (
	"encoding/json"
	"errors"
	"fmt"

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

func LoadAccount(key string) (cnf Config, err error) {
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

func GetProjectId(region string) (prodjectId string, err error) {
	var kv = map[string]string{
		"cn-north-1":     "0627abf7bc8010e22ffac00f7048bec7",
		"cn-north-4":     "07575e34ea8025062f64c00fe5075310",
		"cn-north-9":     "0dfa42d40e00f2872f38c00f8b24ba5d",
		"cn-east-3":      "0732ba7ca18026a12f29c00f5afc5abe",
		"cn-east-2":      "0627abf5ff8026c92f6cc00f152fad37",
		"cn-south-1":     "07575e34f98010d72f75c00f330cac18",
		"cn-south-4":     "0d085b936180f5832f0dc00f1822667d",
		"cn-southwest-2": "07575e34e88025052f68c00f543b6013",
		"ap-southeast-1": "07575e35000026602f5ec00f9945ad1a",
		"ap-southeast-2": "0627b04ba30026be2fe0c00f94163f39",
		"ap-southeast-3": "07356ca01a0025b72f41c00f4a67aa27",
		"af-south-1":     "07356cf7220026ac2fd3c00fba0c794e",
		"na-mexico-1":    "0c68e0e520000f412f04c00f240a82e5",
		"sa-brazil-1":    "0c6ae679ad0025b82f16c00f44e5dbd1",
		"la-south-2":     "0c017a231580f3342fe1c00f3de08caa",
	}

	if value, ok := kv[region]; ok {
		prodjectId = value
	} else {
		err = errors.New(fmt.Sprintf("region(%s)对应的projectId不存在", region))
	}

	return
}
