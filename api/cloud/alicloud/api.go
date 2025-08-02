package alicloud

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strconv"

	"Micro/plugin/errno"
	"Micro/v"
	"cmdb/model/governance"
	"cmdb/model/resource"
	"cmdb/orm"

	ecs20140526 "github.com/alibabacloud-go/ecs-20140526/client"
	"github.com/gin-gonic/gin"
)

// 获取阿里云所有区域列表
func GetRegions(c *gin.Context) {
	accountKey := c.DefaultQuery("account_key", "alicloud_access_key")
	if accountKey == "" {
		errno.Abort(v.ErrBind, errors.New("account_key参数为空或未指定"), c)
		return
	}

	cnf, err := GetConfig(accountKey)
	if err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	client, err := NewEcsClient(&cnf.AccessKeyId, &cnf.AccessKeySecret)
	if err != nil {
		// Handle exceptions
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	var request = &ecs20140526.DescribeRegionsRequest{}
	response, err := client.DescribeRegions(request)
	if err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	var res = struct {
		Code    int         `json:"code"`
		Data    interface{} `json:"data"`
		Message string      `json:"message"`
	}{
		Code: 20000,
		Data: struct {
			Items interface{} `json:"items"`
			Total int         `json:"total"`
		}{
			Items: response.Body.Regions.Region,
			Total: len(response.Body.Regions.Region),
		},
		Message: "OK",
	}

	c.JSON(http.StatusOK, res)
}

func GetAlicloudDescribes(c *gin.Context) {
	typ := c.DefaultQuery("type", "")
	if typ == "" {
		errno.Abort(v.ErrValidation, errors.New("类型type不能为空"), c)
		return
	}

	var describe struct {
		Fields interface{} `json:"fields"`
		Value  interface{} `json:"value"`
	}

	switch typ {
	case "ecs":
		describe.Fields = getEcsFields()
		describe.Value = getEcsValue()
	case "ecs_disk_count":
		describe.Fields = getEcsDiskCountFields()
		describe.Value = getEcsDiskCountValue()
	case "ecs_disk":
		describe.Fields = getEcsDiskFields()
		describe.Value = getEcsDiskValue()
	case "drds":
		describe.Fields = getDrdsFields()
		describe.Value = getDrdsValue()
	case "drds_database":
		describe.Fields = getDrdsDatabaseFields()
		describe.Value = getDrdsDatabaseValue()
	case "drds_whitelist":
		describe.Fields = getDrdsWhitelistFields()
		describe.Value = getDrdsWhitelistValue()
	case "rds":
		describe.Fields = getRdsFields()
		describe.Value = getRdsValue()
	case "rds_resource_usage":
		describe.Fields = getRdsResourceUsageFields()
		describe.Value = getRdsResourceUsageValue()
	case "rds_database":
		describe.Fields = getRdsDatabaseFields()
		describe.Value = getRdsDatabaseValue()
	case "rds_whitelist":
		describe.Fields = getRdsWhitelistFields()
		describe.Value = getRdsWhitelistValue()
	case "slb":
		describe.Fields = getSlbFields()
		describe.Value = getSlbValue()
	case "redis":
		describe.Fields = getRedisFields()
		describe.Value = getRedisValue()
	case "cdn":
		describe.Fields = getCdnFields()
		describe.Value = getCdnValue()
	case "resourcemanager":
		describe.Fields = getResourcemanagerFields()
		describe.Value = getResourcemanagerValue()
	case "eip":
		describe.Fields = getEipFields()
		describe.Value = getEipValue()
	case "vpc":
		describe.Fields = getVpcFields()
		describe.Value = getVpcValue()
	case "nat":
		describe.Fields = getNatFields()
		describe.Value = getNatValue()
	case "vswitch":
		describe.Fields = getVSwitchFields()
		describe.Value = getVSwitchValue()
	case "oss":
		describe.Fields = getOssFields()
		describe.Value = getOssValue()
	}

	var res = struct {
		Code    int         `json:"code"`
		Data    interface{} `json:"data"`
		Message string      `json:"message"`
	}{
		Code:    20000,
		Data:    describe,
		Message: "OK",
	}

	c.JSON(http.StatusOK, res)
}

func getEcsFields() (fl []map[string]interface{}) {
	fl = []map[string]interface{}{
		{"label": "HostName", "value": "HostName"},
		{"label": "ImageId", "value": "ImageId"},
		{"label": "InstanceType", "value": "InstanceType"},
		{"label": "AutoReleaseTime", "value": "AutoReleaseTime"},
		{"label": "LastInvokedTime", "value": "LastInvokedTime"},
		{"label": "OsType", "value": "OsType"},
		{"label": "DeviceAvailable", "value": "DeviceAvailable"},
		{"label": "InstanceNetworkType", "value": "InstanceNetworkType"},
		{"label": "RegistrationTime", "value": "RegistrationTime"},
		{"label": "LocalStorageAmount", "value": "LocalStorageAmount"},
		{"label": "NetworkType", "value": "NetworkType"},
		{"label": "IntranetIp", "value": "IntranetIp"},
		{"label": "IsSpot", "value": "IsSpot"},
		{"label": "InstanceChargeType", "value": "InstanceChargeType"},
		{"label": "MachineId", "value": "MachineId"},
		{"label": "PrivatePoolOptionsId", "value": "PrivatePoolOptionsId"},
		{"label": "ClusterId", "value": "ClusterId"},
		{"label": "InstanceName", "value": "InstanceName"},
		{"label": "PrivatePoolOptionsMatchCriteria", "value": "PrivatePoolOptionsMatchCriteria"},
		{"label": "DeploymentSetGroupNo", "value": "DeploymentSetGroupNo"},
		{"label": "CreditSpecification", "value": "CreditSpecification"},
		{"label": "GPUAmount", "value": "GPUAmount"},
		{"label": "Connected", "value": "Connected"},
		{"label": "InvocationCount", "value": "InvocationCount"},
		{"label": "StartTime", "value": "StartTime"},
		{"label": "ZoneId", "value": "ZoneId"},
		{"label": "InternetChargeType", "value": "InternetChargeType"},
		{"label": "InternetMaxBandwidthIn", "value": "InternetMaxBandwidthIn"},
		{"label": "HostName", "value": "HostName"},
		{"label": "Status", "value": "Status"},
		{"label": "Cpu", "value": "Cpu"},
		{"label": "ISP", "value": "ISP"},
		{"label": "OsVersion", "value": "OsVersion"},
		{"label": "SpotPriceLimit", "value": "SpotPriceLimit"},
		{"label": "OSName", "value": "OSName"},
		{"label": "OSNameEn", "value": "OSNameEn"},
		{"label": "SerialNumber", "value": "SerialNumber"},
		{"label": "RegionId", "value": "RegionId"},
		{"label": "IoOptimized", "value": "IoOptimized"},
		{"label": "InternetMaxBandwidthOut", "value": "InternetMaxBandwidthOut"},
		{"label": "ResourceGroupId", "value": "ResourceGroupId"},
		{"label": "ActivationId", "value": "ActivationId"},
		{"label": "InstanceTypeFamily", "value": "InstanceTypeFamily"},
		{"label": "InstanceId", "value": "InstanceId"},
		{"label": "DeploymentSetId", "value": "DeploymentSetId"},
		{"label": "GPUSpec", "value": "GPUSpec"},
		{"label": "Description", "value": "Description"},
		{"label": "Recyclable", "value": "Recyclable"},
		{"label": "SaleCycle", "value": "SaleCycle"},
		{"label": "ExpiredTime", "value": "ExpiredTime"},
		{"label": "OSType", "value": "OSType"},
		{"label": "InternetIp", "value": "InternetIp"},
		{"label": "Memory", "value": "Memory"},
		{"label": "CreationTime", "value": "CreationTime"},
		{"label": "AgentVersion", "value": "AgentVersion"},
		{"label": "KeyPairName", "value": "KeyPairName"},
		{"label": "HpcClusterId", "value": "HpcClusterId"},
		{"label": "LocalStorageCapacity", "value": "LocalStorageCapacity"},
		{"label": "VlanId", "value": "VlanId"},
		{"label": "StoppedMode", "value": "StoppedMode"},
		{"label": "SpotStrategy", "value": "SpotStrategy"},
		{"label": "SpotDuration", "value": "SpotDuration"},
		{"label": "DeletionProtection", "value": "DeletionProtection"},
		{"label": "SecurityGroupIds", "value": "SecurityGroupIds", "children": []map[string]interface{}{
			{"label": "SecurityGroupId", "value": "SecurityGroupId"},
		}},
		{"label": "InnerIpAddress", "value": "InnerIpAddress", "children": []map[string]interface{}{
			{"label": "IpAddress", "value": "IpAddress"},
		}},
		{"label": "PublicIpAddress", "value": "PublicIpAddress", "children": []map[string]interface{}{
			{"label": "IpAddress", "value": "IpAddress"},
		}},
		{"label": "RdmaIpAddress", "value": "RdmaIpAddress", "children": []map[string]interface{}{
			{"label": "IpAddress", "value": "IpAddress"},
		}},
		{"label": "MetadataOptions", "value": "MetadataOptions", "children": []map[string]interface{}{
			{"label": "HttpEndpoint", "value": "HttpEndpoint"},
			{"label": "HttpTokens", "value": "HttpTokens"},
			{"label": "HttpPutResponseHopLimit", "value": "HttpPutResponseHopLimit"},
		}},
		{"label": "DedicatedHostAttribute", "value": "DedicatedHostAttribute", "children": []map[string]interface{}{
			{"label": "DedicatedHostName", "value": "DedicatedHostName"},
			{"label": "DedicatedHostClusterId", "value": "DedicatedHostClusterId"},
			{"label": "DedicatedHostId", "value": "DedicatedHostId"},
		}},
		{"label": "EipAddress", "value": "EipAddress", "children": []map[string]interface{}{
			{"label": "AllocationId", "value": "AllocationId"},
			{"label": "IpAddress", "value": "IpAddress"},
			{"label": "Bandwidth", "value": "Bandwidth"},
			{"label": "InternetChargeType", "value": "InternetChargeType"},
			{"label": "IsSupportUnassociate", "value": "IsSupportUnassociate"},
		}},
		{"label": "HibernationOptions", "value": "HibernationOptions", "children": []map[string]interface{}{
			{"label": "Configured", "value": "Configured"},
		}},
		{"label": "CpuOptions", "value": "CpuOptions", "children": []map[string]interface{}{
			{"label": "CoreCount", "value": "CoreCount"},
			{"label": "ThreadsPerCore", "value": "ThreadsPerCore"},
			{"label": "Numa", "value": "Numa"},
		}},
		{"label": "EcsCapacityReservationAttr", "value": "EcsCapacityReservationAttr", "children": []map[string]interface{}{
			{"label": "CapacityReservationId", "value": "CapacityReservationId"},
			{"label": "CapacityReservationPreference", "value": "CapacityReservationPreference"},
		}},
		{"label": "DedicatedInstanceAttribute", "value": "DedicatedInstanceAttribute", "children": []map[string]interface{}{
			{"label": "Tenancy", "value": "Tenancy"},
			{"label": "Affinity", "value": "Affinity"},
		}},
		{"label": "VpcAttributes", "value": "VpcAttributes", "children": []map[string]interface{}{
			{"label": "VSwitchId", "value": "VSwitchId"},
			{"label": "VpcId", "value": "VpcId"},
			{"label": "NatIpAddress", "value": "NatIpAddress"},
			{"label": "PrivateIpAddress", "value": "PrivateIpAddress", "children": []map[string]interface{}{
				{"label": "IpAddress", "value": "IpAddress"},
			}},
		}},
		{"label": "OperationLocks", "value": "OperationLocks", "children": []map[string]interface{}{
			{"label": "LockReason", "value": "LockReason", "children": []map[string]interface{}{
				{"label": "LockReason", "value": "LockReason"},
				{"label": "LockMsg", "value": "LockMsg"},
			}},
		}},
		{"label": "Tags", "value": "Tags", "children": []map[string]interface{}{
			{"label": "Tag", "value": "Tag", "children": []map[string]interface{}{
				{"label": "TagValue", "value": "TagValue"},
				{"label": "TagKey", "value": "TagKey"},
				{"label": "ResourceTypeCount", "value": "ResourceTypeCount", "children": []map[string]interface{}{
					{"label": "Instance", "value": "Instance"},
					{"label": "Disk", "value": "Disk"},
					{"label": "Volume", "value": "Volume"},
					{"label": "Image", "value": "Image"},
					{"label": "Snapshot", "value": "Snapshot"},
					{"label": "Securitygroup", "value": "Securitygroup"},
					{"label": "LaunchTemplate", "value": "LaunchTemplate"},
					{"label": "Eni", "value": "Eni"},
					{"label": "Ddh", "value": "Ddh"},
					{"label": "KeyPair", "value": "KeyPair"},
					{"label": "SnapshotPolicy", "value": "SnapshotPolicy"},
					{"label": "ReservedInstance", "value": "ReservedInstance"},
				}},
			}},
		}},
		{"label": "NetworkInterfaces", "value": "NetworkInterfaces", "children": []map[string]interface{}{
			{"label": "NetworkInterface", "value": "NetworkInterface", "children": []map[string]interface{}{
				{"label": "SecurityGroupId", "value": "SecurityGroupId"},
				{"label": "VSwitchId", "value": "VSwitchId"},
				{"label": "NetworkInterfaceId", "value": "NetworkInterfaceId"},
				{"label": "PrimaryIpAddress", "value": "PrimaryIpAddress"},
				{"label": "MacAddress", "value": "MacAddress"},
				{"label": "Description", "value": "Description"},
				{"label": "Type", "value": "Type"},
				{"label": "NetworkInterfaceName", "value": "NetworkInterfaceName"},
				{"label": "SecurityGroupIds", "value": "SecurityGroupIds", "children": []map[string]interface{}{
					{"label": "SecurityGroupId", "value": "SecurityGroupId"},
				}},
				{"label": "PrivateIpSet", "value": "PrivateIpSet", "children": []map[string]interface{}{
					{"label": "PrivateIpAddress", "value": "PrivateIpAddress"},
					{"label": "Primary", "value": "Primary"},
					{"label": "AssociatedPublicIp", "value": "AssociatedPublicIp", "children": []map[string]interface{}{
						{"label": "PublicIpAddress", "value": "PublicIpAddress"},
						{"label": "AllocationId", "value": "AllocationId"},
					}},
				}},
			}},
		}},
	}

	return
}

func getEcsValue() (vl map[string]interface{}) {
	vl = map[string]interface{}{
		"ResourceGroupId":     "rg-bp67acfmxazb4p****",
		"Memory":              16384,
		"InstanceChargeType":  "PostPaid",
		"Cpu":                 8,
		"OSName":              "CentOS  7.4 64 位",
		"InstanceNetworkType": "vpc",
		"InnerIpAddress": map[string]interface{}{
			"IpAddress": []string{},
		},
		"ExpiredTime": "2017-12-10T04:04Z",
		"ImageId":     "m-bp67acfmxazb4p****",
		"EipAddress": map[string]interface{}{
			"AllocationId":       "eip-2ze88m67qx5z****",
			"IpAddress":          "42.112.**.**",
			"InternetChargeType": "PayByTraffic",
		},
		"HostName": "testHostName",
		"Tags": map[string]interface{}{
			"Tag": []interface{}{
				map[string]string{
					"TagKey":   "TestKey",
					"TagValue": "TestValue",
				},
			},
		},
		"VlanId": "",
		"Status": "Running",
		"MetadataOptions": map[string]interface{}{
			"HttpTokens":   "optional",
			"HttpEndpoint": "enabled",
		},
		"InstanceId":  "i-bp67acfmxazb4p****",
		"StoppedMode": "KeepCharging",
		"CpuOptions": map[string]interface{}{
			"ThreadsPerCore": 2,
			"Numa":           "2",
			"CoreCount":      4,
		},
		"StartTime":          "2017-12-10T04:04Z",
		"DeletionProtection": false,
		"SecurityGroupIds": map[string]interface{}{
			"SecurityGroupId": []string{"sg-bp67acfmxazb4p****"},
		},
		"VpcAttributes": map[string]interface{}{
			"PrivateIpAddress": map[string]interface{}{
				"IpAddress": []string{"172.17.**.**"},
			},
			"VpcId":        "vpc-2zeuphj08tt7q3brd****",
			"VSwitchId":    "vsw-2zeh0r1pabwtg6wcs****",
			"NatIpAddress": "172.17.**.**",
		},
		"InternetChargeType":      "PayByTraffic",
		"InstanceName":            "InstanceNameTest",
		"DeploymentSetId":         "",
		"InternetMaxBandwidthOut": 5,
		"SerialNumber":            "51d1353b-22bf-4567-a176-8b3e12e4****",
		"OSType":                  "linux",
		"CreationTime":            "2017-12-10T04:04Z",
		"AutoReleaseTime":         "2017-12-10T04:04Z",
		"Description":             "testDescription",
		"InstanceTypeFamily":      "ecs.g5",
		"DedicatedInstanceAttribute": map[string]interface{}{
			"Tenancy":  "default",
			"Affinity": "default",
		},
		"PublicIpAddress": map[string]interface{}{
			"IpAddress": []string{"121.40.**.**"},
		},
		"GPUSpec": "",
		"NetworkInterfaces": map[string]interface{}{
			"NetworkInterface": []interface{}{
				map[string]interface{}{
					"Type":               "Primary",
					"PrimaryIpAddress":   "172.17.**.***",
					"NetworkInterfaceId": "eni-2zeh9atclduxvf1z****",
					"MacAddress":         "00:16:3e:32:b4:**",
					"PrivateIpSets": map[string]interface{}{
						"PrivateIpSet": []interface{}{
							map[string]interface{}{
								"PrivateIpAddress": "172.17.**.**",
								"Primary":          true,
							},
						},
					},
				},
			},
		},
		"SpotPriceLimit":  0.98,
		"DeviceAvailable": true,
		"SaleCycle":       "month",
		"InstanceType":    "ecs.g5.large",
		"OSNameEn":        "CentOS  7.4 64 bit",
		"SpotStrategy":    "NoSpot",
		"IoOptimized":     true,
		"ZoneId":          "cn-hangzhou-g",
		"ClusterId":       "c-bp67acfmxazb4p****",
		"EcsCapacityReservationAttr": map[string]interface{}{
			"CapacityReservationPreference": "",
			"CapacityReservationId":         "",
		},
		"DedicatedHostAttribute": map[string]interface{}{
			"DedicatedHostId":        "dh-bp67acfmxazb4p****",
			"DedicatedHostName":      "testDedicatedHostName",
			"DedicatedHostClusterId": "dc-bp67acfmxazb4h****",
		},
		"GPUAmount": 4,
		"OperationLocks": map[string]interface{}{
			"LockReason": []string{},
		},
		"InternetMaxBandwidthIn": 50,
		"Recyclable":             false,
		"RegionId":               "cn-hangzhou",
		"CreditSpecification":    "",
	}

	return
}

func getEcsDiskCountFields() (fl []map[string]interface{}) {
	fl = []map[string]interface{}{
		{"label": "系统盘大小", "value": "SystemDisk"},
		{"label": "数据盘大小", "value": "DataDisk"},
	}

	return
}

func getEcsDiskCountValue() (vl map[string]interface{}) {
	vl = map[string]interface{}{
		"SystemDisk": 50,
		"DataDisk":   100,
	}

	return
}

func getEcsDiskFields() (fl []map[string]interface{}) {
	fl = []map[string]interface{}{
		{"label": "序列号", "value": "SerialNumber"},
		{"label": "创建时间", "value": "CreationTime"},
		{"label": "状态", "value": "Status"},
		{"label": "类型", "value": "Type"},
		{"label": "性能等级", "value": "PerformanceLevel"},
		{"label": "锁定原因类型", "value": "OperationLocks", "children": []map[string]interface{}{
			{"label": "被安全锁定的原因", "value": "OperationLock"},
		}},
		{"label": "是否启用自动快照策略功能", "value": "EnableAutoSnapshot"},
		{"label": "存储集ID", "value": "StorageSetId"},
		{"label": "Tags", "value": "Tags", "children": []map[string]interface{}{
			{"label": "Tag", "value": "Tag", "children": []map[string]interface{}{
				{"label": "标签值", "value": "Value"},
				{"label": "标签键", "value": "Key"},
			}},
		}},
		{"label": "存储集中的最大分区数量", "value": "StorageSetPartitionNumber"},
		{"label": "磁盘ID", "value": "DiskId"},
		{"label": "共享存储挂载到实例上的信息集合", "value": "MountInstances"},
		{"label": "是否同时删除自动快照", "value": "DeleteAutoSnapshot"},
		{"label": "是否为加密云盘", "value": "Encrypted"},
		{"label": "每秒读操作的次数", "value": "IOPSRead"},
		{"label": "共享存储挂载的实例数量", "value": "MountInstanceNum"},
		{"label": "描述", "value": "Description"},
		{"label": "挂载的实例的设备名", "value": "Device"},
		{"label": "磁盘名称", "value": "DiskName"},
		{"label": "是否可卸载", "value": "Portable"},
		{"label": "镜像ID", "value": "ImageId"},
		{"label": "是否随实例释放", "value": "DeleteWithInstance"},
		{"label": "KMS密钥ID", "value": "KMSKeyId"},
		{"label": "最后一次卸载时间", "value": "DetachedTime"},
		{"label": "快照ID", "value": "SourceSnapshotId"},
		{"label": "自动快照策略ID", "value": "AutoSnapshotPolicyId"},
		{"label": "是否设置了自动快照策略", "value": "EnableAutomatedSnapshotPolicy"},
		{"label": "每秒写操作的次数", "value": "IOPSWrite"},
		{"label": "实例ID", "value": "InstanceId"},
		{"label": "每秒读写（I/O）操作的次数", "value": "IOPS"},
		{"label": "地域ID", "value": "RegionId"},
		{"label": "包年包月云盘的过期时间", "value": "ExpiredTime"},
		{"label": "磁盘大小", "value": "Size"},
		{"label": "企业资源组ID", "value": "ResourceGroupId"},
		{"label": "计费方式", "value": "DiskChargeType"},
		{"label": "可用区ID", "value": "ZoneId"},
		{"label": "最后一次挂载的时间", "value": "AttachedTime"},
		{"label": "磁盘种类", "value": "Category"},
		{"label": "云市场的商品标识", "value": "ProductCode"},
	}

	return
}

func getEcsDiskValue() (vl map[string]interface{}) {
	vl = map[string]interface{}{
		"DetachedTime":                   "",
		"Category":                       "cloud_ssd",
		"Description":                    "testDescription",
		"KMSKeyId":                       "",
		"ResourceGroupId":                "",
		"DedicatedBlockStorageClusterId": "",
		"Encrypted":                      false,
		"Size":                           40,
		"DeleteAutoSnapshot":             false,
		"DiskChargeType":                 "PrePaid",
		"MultiAttach":                    "Disabled",
		"ExpiredTime":                    "2021-07-07T16:00Z",
		"ImageId":                        "m-bp13aqm171qynt3u***",
		"StorageSetId":                   "",
		"Tags": map[string]interface{}{
			"Tag": []string{},
		},
		"Status":                        "In_use",
		"AttachedTime":                  "2021-06-07T06:08:56Z",
		"StorageClusterId":              "dbsc-j5e1sf2vaf5he8m2****",
		"ZoneId":                        "cn-hangzhou-i",
		"InstanceId":                    "i-bp67acfmxazb4q****",
		"SourceSnapshotId":              "",
		"ProductCode":                   "",
		"PerformanceLevel":              "PL0",
		"Device":                        "/dev/xvda",
		"DeleteWithInstance":            true,
		"EnableAutomatedSnapshotPolicy": false,
		"EnableAutoSnapshot":            false,
		"AutoSnapshotPolicyId":          "sp-bp67acfmxazb4p****",
		"DiskName":                      "testDiskName",
		"OperationLocks": map[string]interface{}{
			"OperationLock": []string{},
		},
		"Portable":     false,
		"Type":         "system",
		"SerialNumber": "bp18um4r4f2fve2****",
		"CreationTime": "2021-06-07T06:08:54Z",
		"RegionId":     "cn-hangzhou",
		"DiskId":       "d-bp18um4r4f2fve24****",
	}

	return
}

func getDrdsFields() (fl []map[string]interface{}) {
	fl = []map[string]interface{}{
		{"label": "VpcId", "value": "VpcId"},
		{"label": "Status", "value": "Status"},
		{"label": "Type", "value": "Type"},
		{"label": "CommodityCode", "value": "CommodityCode"},
		{"label": "MachineType", "value": "MachineType"},
		{"label": "CreateTime", "value": "CreateTime"},
		{"label": "VersionAction", "value": "VersionAction"},
		{"label": "InstanceSeries", "value": "InstanceSeries"},
		{"label": "NetworkType", "value": "NetworkType"},
		{"label": "Label", "value": "Label"},
		{"label": "ProductVersion", "value": "ProductVersion"},
		{"label": "InstanceSpec", "value": "InstanceSpec"},
		{"label": "RegionId", "value": "RegionId"},
		{"label": "VpcCloudInstanceId", "value": "VpcCloudInstanceId"},
		{"label": "Description", "value": "Description"},
		{"label": "Version", "value": "Version"},
		{"label": "ResourceGroupId", "value": "ResourceGroupId"},
		{"label": "ZoneId", "value": "ZoneId"},
		{"label": "DrdsInstanceId", "value": "DrdsInstanceId"},
		{"label": "ExpireDate", "value": "ExpireDate"},
		{"label": "MasterInstanceId", "value": "MasterInstanceId"},
		{"label": "OrderInstanceId", "value": "OrderInstanceId"},
		{"label": "InstRole", "value": "InstRole"},
		{"label": "Vips", "value": "Vips", "children": []map[string]interface{}{
			{"label": "VpcId", "value": "VpcId"},
			{"label": "Type", "value": "Type"},
			{"label": "VswitchId", "value": "VswitchId"},
			{"label": "Port", "value": "Port"},
			{"label": "IP", "value": "IP"},
		}},
		{"label": "ReadOnlyDBInstanceIds", "value": "ReadOnlyDBInstanceIds", "children": []map[string]interface{}{
			{"label": "ReadOnlyDBInstanceId", "value": "ReadOnlyDBInstanceId"},
		}},
	}

	return
}

func getDrdsValue() (vl map[string]interface{}) {
	vl = map[string]interface{}{
		"DrdsInstanceId":  "drdssen12****",
		"Description":     "drds_test",
		"InstanceSpec":    "drds.sn2.4c16g.8C32G",
		"ExpireDate":      4724323200000,
		"CreateTime":      1568620311000,
		"MachineType":     "ecs",
		"Label":           "NORMAL",
		"InstanceSeries":  "drds.sn2.4c16g",
		"VersionAction":   "Upgradable",
		"Type":            "PRIVATE",
		"VpcId":           "",
		"OrderInstanceId": "drdssen12****",
		"InstRole":        "MASTER",
		"NetworkType":     "CLASSIC",
		"CommodityCode":   "drdsPost",
		"RegionId":        "cn-hangzhou",
		"ZoneId":          "cn-hangzhou-e",
		"Status":          "RUN",
		"Vips": map[string]interface{}{
			"Vip": []string{},
		},
	}

	return
}

func getDrdsDatabaseFields() (fl []map[string]interface{}) {
	fl = []map[string]interface{}{
		{"label": "名称", "value": "DbName"},
		{"label": "模式", "value": "Mode"},
		{"label": "描述", "value": "Msg"},
		{"label": "状态", "value": "Status"},
		{"label": "状态", "value": "CreateTime"},
	}

	return
}

func getDrdsDatabaseValue() (vl map[string]interface{}) {
	vl = map[string]interface{}{
		"DbName":     "testdb",
		"Mode":       "",
		"Msg":        "",
		"Status":     1,
		"CreateTime": "2016-01-02 13:04:05",
	}

	return
}

func getDrdsWhitelistFields() (fl []map[string]interface{}) {
	fl = []map[string]interface{}{
		{"label": "Ip", "value": "Ip"},
	}

	return
}

func getDrdsWhitelistValue() (vl map[string]interface{}) {
	vl = map[string]interface{}{
		"Ip": "10.81.176.172,10.81.89.178,100.104.163.0/24",
	}

	return
}

func getRdsFields() (fl []map[string]interface{}) {
	fl = []map[string]interface{}{
		{"label": "VpcId", "value": "VpcId"},
		{"label": "DedicatedHostIdForLog", "value": "DedicatedHostIdForLog"},
		{"label": "TempDBInstanceId", "value": "TempDBInstanceId"},
		{"label": "DBInstanceStorageType", "value": "DBInstanceStorageType"},
		{"label": "CreateTime", "value": "CreateTime"},
		{"label": "PayType", "value": "PayType"},
		{"label": "DedicatedHostNameForLog", "value": "DedicatedHostNameForLog"},
		{"label": "MutriORsignle", "value": "MutriORsignle"},
		{"label": "DedicatedHostGroupName", "value": "DedicatedHostGroupName"},
		{"label": "ConnectionMode", "value": "ConnectionMode"},
		{"label": "LockMode", "value": "LockMode"},
		{"label": "EngineVersion", "value": "EngineVersion"},
		{"label": "DedicatedHostGroupId", "value": "DedicatedHostGroupId"},
		{"label": "VpcCloudInstanceId", "value": "VpcCloudInstanceId"},
		{"label": "VpcName", "value": "VpcName"},
		{"label": "DedicatedHostZoneIdForSlave", "value": "DedicatedHostZoneIdForSlave"},
		{"label": "DedicatedHostZoneIdForMaster", "value": "DedicatedHostZoneIdForMaster"},
		{"label": "ConnectionString", "value": "ConnectionString"},
		{"label": "InstanceNetworkType", "value": "InstanceNetworkType"},
		{"label": "DedicatedHostZoneIdForLog", "value": "DedicatedHostZoneIdForLog"},
		{"label": "MasterInstanceId", "value": "MasterInstanceId"},
		{"label": "DedicatedHostNameForSlave", "value": "DedicatedHostNameForSlave"},
		{"label": "DBInstanceDescription", "value": "DBInstanceDescription"},
		{"label": "AutoUpgradeMinorVersion", "value": "AutoUpgradeMinorVersion"},
		{"label": "DBInstanceNetType", "value": "DBInstanceNetType"},
		{"label": "ExpireTime", "value": "ExpireTime"},
		{"label": "DBInstanceType", "value": "DBInstanceType"},
		{"label": "DestroyTime", "value": "DestroyTime"},
		{"label": "LockReason", "value": "LockReason"},
		{"label": "DBInstanceStatus", "value": "DBInstanceStatus"},
		{"label": "ReadOnlyDBInstanceIds", "value": "ReadOnlyDBInstanceIds", "children": []map[string]interface{}{
			{"label": "ReadOnlyDBInstanceId", "value": "ReadOnlyDBInstanceId"},
		}},
		{"label": "DedicatedHostNameForMaster", "value": "DedicatedHostNameForMaster"},
		{"label": "GuardDBInstanceId", "value": "GuardDBInstanceId"},
		{"label": "RegionId", "value": "RegionId"},
		{"label": "VSwitchId", "value": "VSwitchId"},
		{"label": "DedicatedHostIdForSlave", "value": "DedicatedHostIdForSlave"},
		{"label": "ResourceGroupId", "value": "ResourceGroupId"},
		{"label": "ZoneId", "value": "ZoneId"},
		{"label": "Category", "value": "Category"},
		{"label": "DBInstanceId", "value": "DBInstanceId"},
		{"label": "DedicatedHostIdForMaster", "value": "DedicatedHostIdForMaster"},
		{"label": "DBInstanceClass", "value": "DBInstanceClass"},
		{"label": "Engine", "value": "Engine"},
	}

	return
}

func getRdsValue() (vl map[string]interface{}) {
	vl = map[string]interface{}{
		"ResourceGroupId":     "rg-acxxxxx",
		"DBInstanceNetType":   "Intranet",
		"DBInstanceType":      "Primary",
		"MutriORsignle":       false,
		"InstanceNetworkType": "VPC",
		"DBInstanceId":        "rm-bpxxxxx",
		"ReadOnlyDBInstanceIds": map[string]interface{}{
			"ReadOnlyDBInstanceId": []interface{}{},
		},
		"LockReason":            "",
		"DBInstanceDescription": "test",
		"Engine":                "MySQL",
		"EngineVersion":         "8.0",
		"DBInstanceStatus":      "Running",
		"ZoneId":                "cn-hangzhou-h",
		"DBInstanceClass":       "rds.mysql.s3.large",
		"CreateTime":            "2020-06-17T09:03:57Z",
		"VSwitchId":             "vsw-bpxxxxx",
		"PayType":               "Prepaid",
		"LockMode":              "Unlock",
		"GuardDBInstanceId":     "rm-m5xxxxx",
		"InsId":                 1,
		"VpcId":                 "vpc-bpxxxxx",
		"VpcName":               "test-huadong",
		"ConnectionMode":        "Standard",
		"VpcCloudInstanceId":    "rm-bpxxxxx-1",
		"RegionId":              "cn-hangzhou",
		"ExpireTime":            "2021-06-17T16:00:00Z",
	}

	return
}

func getRdsResourceUsageFields() (fl []map[string]interface{}) {
	fl = []map[string]interface{}{
		{"label": "OSS中备份集的数据文件大小", "value": "BackupOssDataSize"},
		{"label": "已用空间（DataSize+LogSize）", "value": "DiskUsed"},
		{"label": "归档备份的占用空间", "value": "ArchiveBackupSize"},
		{"label": "OSS中备份集的日志文件大小", "value": "BackupOssLogSize"},
		{"label": "日志备份的占用空间（不包括归档备份）", "value": "BackupLogSize"},
		{"label": "数据备份的占用空间（不包括归档备份）", "value": "BackupDataSize"},
		{"label": "冷备份的占用空间", "value": "ColdBackupSize"},
		{"label": "数据文件占用空间", "value": "DataSize"},
		{"label": "扣除免费额度后，需要付费的备份占用空间", "value": "PaidBackupSize"},
		{"label": "日志占用空间", "value": "LogSize"},
		{"label": "备份占用空间", "value": "BackupSize"},
		{"label": "实例ID", "value": "DBInstanceId"},
		{"label": "数据库类型", "value": "Engine"},
		{"label": "SQL的占用空间", "value": "SQLSize"},
	}

	return
}

func getRdsResourceUsageValue() (vl map[string]interface{}) {
	vl = map[string]interface{}{
		"PaidBackupSize":    0,
		"BackupSize":        51305057407,
		"ArchiveBackupSize": 0,
		"ColdBackupSize":    -1,
		"LogSize":           2097152,
		"BackupOssLogSize":  "48565375",
		"DBInstanceId":      "rm-uf6wjk5xxxxxxx",
		"BackupDataSize":    51256492032,
		"DataSize":          3198156800,
		"BackupLogSize":     48565375,
		"BackupOssDataSize": "0",
		"SQLSize":           446228522,
		"DiskUsed":          3200253952,
		"Engine":            "MySQL",
	}

	return
}

func getRdsDatabaseFields() (fl []map[string]interface{}) {
	fl = []map[string]interface{}{
		{"label": "实例ID", "value": "DBInstanceId"},
		{"label": "实例类型", "value": "Engine"},
		{"label": "名称", "value": "DBName"},
		{"label": "描述", "value": "DBDescription"},
		{"label": "字符集", "value": "CharacterSetName"},
		{"label": "账号", "value": "Accounts"},
		{"label": "状态", "value": "DBStatus"},
		{"label": "TDE状态", "value": "TDEStatus"},
	}

	return
}

func getRdsDatabaseValue() (vl map[string]interface{}) {
	vl = map[string]interface{}{
		"DBInstanceId":     "rdsaiiabnaiiabn",
		"Engine":           "MySQL",
		"DBName":           "testdb",
		"CharacterSetName": "utf8",
		"DBStatus":         "Creating",
		"DBDescription":    "",
		"Accounts": map[string]interface{}{
			"AccountPrivilegeInfo": []string{},
		},
	}

	return
}

func getRdsWhitelistFields() (fl []map[string]interface{}) {
	fl = []map[string]interface{}{
		{"label": "分组名称", "value": "DBInstanceIPArrayName"},
		{"label": "分组属性", "value": "DBInstanceIPArrayAttribute"},
		{"label": "IP列表", "value": "SecurityIPList"},
		{"label": "IP地址类型", "value": "SecurityIPType"},
		{"label": "网络类型", "value": "WhitelistNetworkType"},
	}

	return
}

func getRdsWhitelistValue() (vl map[string]interface{}) {
	vl = map[string]interface{}{
		"DBInstanceIPArrayName":      "hdm_security_ips",
		"DBInstanceIPArrayAttribute": "hidden",
		"SecurityIPType":             "IPv4",
		"SecurityIPList":             "10.81.176.172,10.81.89.178,100.104.163.0/24",
		"WhitelistNetworkType":       "VPC",
	}

	return
}

func getSlbFields() (fl []map[string]interface{}) {
	fl = []map[string]interface{}{
		{"label": "LoadBalancerId", "value": "LoadBalancerId"},
		{"label": "LoadBalancerName", "value": "LoadBalancerName"},
		{"label": "LoadBalancerStatus", "value": "LoadBalancerStatus"},
		{"label": "Address", "value": "Address"},
		{"label": "AddressType", "value": "AddressType"},
		{"label": "RegionId", "value": "RegionId"},
		{"label": "RegionIdAlias", "value": "RegionIdAlias"},
		{"label": "VSwitchId", "value": "VSwitchId"},
		{"label": "VpcId", "value": "VpcId"},
		{"label": "NetworkType", "value": "NetworkType"},
		{"label": "MasterZoneId", "value": "MasterZoneId"},
		{"label": "SlaveZoneId", "value": "SlaveZoneId"},
		{"label": "InternetChargeType", "value": "InternetChargeType"},
		{"label": "CreateTime", "value": "CreateTime"},
		{"label": "CreateTimeStamp", "value": "CreateTimeStamp"},
		{"label": "PayType", "value": "PayType"},
		{"label": "ResourceGroupId", "value": "ResourceGroupId"},
		{"label": "AddressIPVersion", "value": "AddressIPVersion"},
		{"label": "BusinessStatus", "value": "BusinessStatus"},
		{"label": "ModificationProtectionStatus", "value": "ModificationProtectionStatus"},
		{"label": "ModificationProtectionReason", "value": "ModificationProtectionReason"},
		{"label": "Bandwidth", "value": "Bandwidth"},
		{"label": "InternetChargeTypeAlias", "value": "InternetChargeTypeAlias"},
		{"label": "LoadBalancerSpec", "value": "LoadBalancerSpec"},
		{"label": "Tags", "value": "Tags", "children": []map[string]interface{}{
			{"label": "Tag", "value": "Tag", "children": []map[string]interface{}{
				{"label": "TagValue", "value": "TagValue"},
				{"label": "TagKey", "value": "TagKey"},
			}},
		}},
	}

	return
}

func getSlbValue() (vl map[string]interface{}) {
	vl = map[string]interface{}{
		"CreateTimeStamp":    1541679713000,
		"LoadBalancerName":   "lb-bp1o94dp5i6ea*******",
		"RegionIdAlias":      "hangzhou",
		"ResourceGroupId":    "rg-acfmxazb4p****",
		"AddressIPVersion":   "ipv4",
		"LoadBalancerId":     "lb-bp1b6c719d******exfuca5",
		"VSwitchId":          "vsw-bp12mw1f8k******bmlj",
		"InternetChargeType": "4",
		"VpcId":              "vpc-bp1aevy8sof*******5cm",
		"SlaveZoneId":        "cn-hangzhou-d",
		"NetworkType":        "vpc",
		"MasterZoneId":       "cn-hangzhou-b",
		"CreateTime":         "2018-11-08T20:21Z",
		"Address":            "192.168.0.6",
		"RegionId":           "cn-hangzhou",
		"AddressType":        "intranet",
		"PayType":            "PayOnDemand",
		"LoadBalancerStatus": "active",
	}

	return
}

func getRedisFields() (fl []map[string]interface{}) {
	fl = []map[string]interface{}{
		{"label": "ReplacateId", "value": "ReplacateId"},
		{"label": "InstanceId", "value": "InstanceId"},
		{"label": "InstanceName", "value": "InstanceName"},
		{"label": "SearchKey", "value": "SearchKey"},
		{"label": "ConnectionDomain", "value": "ConnectionDomain"},
		{"label": "Port", "value": "Port"},
		{"label": "UserName", "value": "UserName"},
		{"label": "InstanceStatus", "value": "InstanceStatus"},
		{"label": "RegionId", "value": "RegionId"},
		{"label": "Capacity", "value": "Capacity"},
		{"label": "InstanceClass", "value": "InstanceClass"},
		{"label": "QPS", "value": "QPS"},
		{"label": "Bandwidth", "value": "Bandwidth"},
		{"label": "Connections", "value": "Connections"},
		{"label": "ZoneId", "value": "ZoneId"},
		{"label": "Config", "value": "Config"},
		{"label": "ChargeType", "value": "ChargeType"},
		{"label": "NetworkType", "value": "NetworkType"},
		{"label": "VpcId", "value": "VpcId"},
		{"label": "VSwitchId", "value": "VSwitchId"},
		{"label": "PrivateIp", "value": "PrivateIp"},
		{"label": "CreateTime", "value": "CreateTime"},
		{"label": "EndTime", "value": "EndTime"},
		{"label": "HasRenewChangeOrder", "value": "HasRenewChangeOrder"},
		{"label": "IsRds", "value": "IsRds"},
		{"label": "InstanceType", "value": "InstanceType"},
		{"label": "ArchitectureType", "value": "ArchitectureType"},
		{"label": "NodeType", "value": "NodeType"},
		{"label": "PackageType", "value": "PackageType"},
		{"label": "EngineVersion", "value": "EngineVersion"},
		{"label": "DestroyTime", "value": "DestroyTime"},
		{"label": "ConnectionMode", "value": "ConnectionMode"},
		{"label": "ResourceGroupId", "value": "ResourceGroupId"},
		{"label": "ShardCount", "value": "ShardCount"},
		{"label": "Tags", "value": "Tags", "children": []map[string]interface{}{
			{"label": "Tag", "value": "Tag", "children": []map[string]interface{}{
				{"label": "Value", "value": "Value"},
				{"label": "Key", "value": "Key"},
			}},
		}},
	}

	return
}

func getRedisValue() (vl map[string]interface{}) {
	vl = map[string]interface{}{
		"Connections":         10000,
		"ResourceGroupId":     "rg-acfmyiu4ekp****",
		"Config":              "{\"EvictionPolicy\":\"volatile-lru\",\"hash-max-ziplist-entries\":512,\"zset-max-ziplist-entries\":128,\"list-max-ziplist-entries\":512,\"list-max-ziplist-value\":64,\"zset-max-ziplist-value\":64,\"set-max-intset-entries\":512,\"hash-max-ziplist-value\":64}",
		"Port":                6379,
		"HasRenewChangeOrder": false,
		"ConnectionDomain":    "r-bp1wcw2rlw76acc5k****.redis.rds.aliyuncs.com",
		"Capacity":            1024,
		"QPS":                 80000,
		"PrivateIp":           "172.16.49.***",
		"InstanceStatus":      "Normal",
		"NetworkType":         "VPC",
		"Bandwidth":           10,
		"PackageType":         "standard",
		"InstanceType":        "Redis",
		"Tags": map[string]interface{}{
			"Tag": struct {
				Value string `json:"Value"`
				Key   string `json:"Key"`
			}{
				Value: "社区版",
				Key:   "类型",
			},
		},
		"ArchitectureType": "standard",
		"UserName":         "r-bp1wcw2rlw76ac****",
		"EngineVersion":    "5.0",
		"ZoneId":           "cn-hangzhou-f",
		"InstanceId":       "r-bp1wcw2rlw76ac****",
		"VSwitchId":        "vsw-bp1w9ouei2nm66qlz****",
		"CreateTime":       "2020-03-31T06:56:22Z",
		"InstanceClass":    "redis.master.small.default",
		"IsRds":            true,
		"InstanceName":     "社区主从50",
		"VpcId":            "vpc-bp1opxu1zkhn00gzv****",
		"ChargeType":       "PostPaid",
		"NodeType":         "double",
		"RegionId":         "cn-hangzhou",
	}

	return
}

func getResourcemanagerFields() (fl []map[string]interface{}) {
	fl = []map[string]interface{}{
		{"label": "Id", "value": "Id"},
		{"label": "Name", "value": "Name"},
		{"label": "AccountId", "value": "AccountId"},
		{"label": "DisplayName", "value": "DisplayName"},
		{"label": "CreateDate", "value": "CreateDate"},
		{"label": "Status", "value": "Status"},
	}

	return
}

func getResourcemanagerValue() (vl map[string]interface{}) {
	vl = map[string]interface{}{
		"Id":          "rg-acfmvptyxg4liuq",
		"AccountId":   "1015348250850386",
		"Name":        "default",
		"DisplayName": "默认资源组",
		"CreateDate":  "2018-11-15T17:06:55+08:00",
		"Status":      "OK",
	}

	return
}

func getCdnFields() (fl []map[string]interface{}) {
	fl = []map[string]interface{}{
		{"label": "Description", "value": "Description"},
		{"label": "SslProtocol", "value": "SslProtocol"},
		{"label": "ResourceGroupId", "value": "ResourceGroupId"},
		{"label": "DomainName", "value": "DomainName"},
		{"label": "GmtModified", "value": "GmtModified"},
		{"label": "Coverage", "value": "Coverage"},
		{"label": "CdnType", "value": "CdnType"},
		{"label": "GmtCreated", "value": "GmtCreated"},
		{"label": "Cname", "value": "Cname"},
		{"label": "Sources", "value": "Sources", "children": []map[string]interface{}{
			{"label": "Source", "value": "Source", "children": []map[string]interface{}{
				{"label": "Type", "value": "Type"},
				{"label": "Content", "value": "Content"},
				{"label": "Priority", "value": "Priority"},
				{"label": "Port", "value": "Port"},
				{"label": "Weight", "value": "Weight"},
			}},
		}},
		{"label": "DomainStatus", "value": "DomainStatus"},
		{"label": "Sandbox", "value": "Sandbox"},
	}

	return
}

func getCdnValue() (vl map[string]interface{}) {
	vl = map[string]interface{}{
		"Description":     "浙ICP备11028217号-1",
		"SslProtocol":     "on",
		"ResourceGroupId": "rg-aekz6kqkp77pzea",
		"DomainName":      "s.servyou.com.cn",
		"GmtModified":     "2021-06-25T04:35:11Z",
		"Coverage":        "domestic",
		"CdnType":         "web",
		"GmtCreated":      "2021-06-24T02:03:43Z",
		"Cname":           "s.servyou.com.cn.w.kunluncan.com",
		"Sources": map[string]interface{}{
			"Source": []interface{}{struct {
				Type     string `json:"Type"`
				Content  string `json:"Content"`
				Priority string `json:"Priority"`
				Port     int    `json:"Port"`
				Weight   string `json:"Weight"`
			}{
				Type:     "oss",
				Content:  "servu-content.oss-cn-hangzhou.aliyuncs.com",
				Priority: "20",
				Port:     80,
				Weight:   "10",
			}},
		},
		"DomainStatus": "online",
		"Sandbox":      "",
	}

	return
}

func getEipFields() (fl []map[string]interface{}) {
	fl = []map[string]interface{}{
		{"label": "ReservationActiveTime", "value": "ReservationActiveTime"},
		{"label": "Status", "value": "Status"},
		{"label": "ReservationOrderType", "value": "ReservationOrderType"},
		{"label": "AllocationTime", "value": "AllocationTime"},
		{"label": "OperationLocks", "value": "OperationLocks", "children": []map[string]interface{}{
			{"label": "LockReason", "value": "LockReason"},
		}},
		{"label": "Netmode", "value": "Netmode"},
		{"label": "ChargeType", "value": "ChargeType"},
		{"label": "Descritpion", "value": "Descritpion"},
		{"label": "SegmentInstanceId", "value": "SegmentInstanceId"},
		{"label": "ReservationInternetChargeType", "value": "ReservationInternetChargeType"},
		{"label": "BandwidthPackageId", "value": "BandwidthPackageId"},
		{"label": "IpAddress", "value": "IpAddress"},
		{"label": "Bandwidth", "value": "Bandwidth"},
		{"label": "ReservationBandwidth", "value": "ReservationBandwidth"},
		{"label": "EipBandwidth", "value": "EipBandwidth"},
		{"label": "AvailableRegions", "value": "AvailableRegions", "children": []map[string]interface{}{
			{"label": "AvailableRegion", "value": "AvailableRegion"},
		}},
		{"label": "Name", "value": "Name"},
		{"label": "InstanceRegionId", "value": "InstanceRegionId"},
		{"label": "DeletionProtection", "value": "DeletionProtection"},
		{"label": "InstanceId", "value": "InstanceId"},
		{"label": "SecondLimited", "value": "SecondLimited"},
		{"label": "InstanceType", "value": "InstanceType"},
		{"label": "HDMonitorStatus", "value": "HDMonitorStatus"},
		{"label": "RegionId", "value": "RegionId"},
		{"label": "BandwidthPackageBandwidth", "value": "BandwidthPackageBandwidth"},
		{"label": "ServiceManaged", "value": "ServiceManaged"},
		{"label": "ExpiredTime", "value": "ExpiredTime"},
		{"label": "ResourceGroupId", "value": "ResourceGroupId"},
		{"label": "AllocationId", "value": "AllocationId"},
		{"label": "InternetChargeType", "value": "InternetChargeType"},
		{"label": "BusinessStatus", "value": "BusinessStatus"},
		{"label": "BandwidthPackageType", "value": "BandwidthPackageType"},
		{"label": "HasReservationData", "value": "HasReservationData"},
		{"label": "ISP", "value": "ISP"},
	}

	return
}

func getEipValue() (vl map[string]interface{}) {
	vl = map[string]interface{}{
		"HDMonitorStatus": "OFF",
		"AvailableRegions": map[string]interface{}{
			"AvailableRegion": []string{"cn-hangzhou"},
		},
		"PrivateIpAddress":          "",
		"ResourceGroupId":           "rg-aekz6kqkp77pzea",
		"ServiceManaged":            0,
		"AllocationId":              "eip-bp1hr5enjm0eqcinbe64v",
		"SecondLimited":             false,
		"BusinessStatus":            "Normal",
		"Name":                      "hz-cs-1",
		"SegmentInstanceId":         "",
		"InstanceRegionId":          "",
		"Bandwidth":                 "1",
		"ExpiredTime":               "",
		"BandwidthPackageId":        "",
		"InstanceType":              "",
		"Status":                    "Available",
		"InstanceId":                "",
		"ISP":                       "BGP",
		"Mode":                      "NAT",
		"HasReservationData":        false,
		"DeletionProtection":        false,
		"BandwidthPackageType":      "",
		"BandwidthPackageBandwidth": "",
		"OperationLocks": map[string]interface{}{
			"LockReason": []string{},
		},
		"InternetChargeType": "PayByTraffic",
		"AllocationTime":     "2021-05-20T05:48:21Z",
		"Descritpion":        "",
		"Netmode":            "public",
		"ChargeType":         "PostPaid",
		"IpAddress":          "121.41.227.137",
		"RegionId":           "cn-hangzhou",
	}

	return
}

func getVpcFields() (fl []map[string]interface{}) {
	fl = []map[string]interface{}{
		{"label": "VpcId", "value": "VpcId"},
		{"label": "Status", "value": "Status"},
		{"label": "CreationTime", "value": "CreationTime"},
		{"label": "Tags", "value": "Tags"},
		{"label": "UserCidrs", "value": "UserCidrs"},
		{"label": "NatGatewayIds", "value": "NatGatewayIds"},
		{"label": "OwnerId", "value": "OwnerId"},
		{"label": "VpcName", "value": "VpcName"},
		{"label": "CidrBlock", "value": "CidrBlock"},
		{"label": "DhcpOptionsSetStatus", "value": "DhcpOptionsSetStatus"},
		{"label": "Description", "value": "Description"},
		{"label": "DhcpOptionsSetId", "value": "DhcpOptionsSetId"},
		{"label": "VSwitchIds", "value": "VSwitchIds", "children": []map[string]interface{}{
			{"label": "VSwitchId", "value": "VSwitchId"},
		}},
		{"label": "Ipv6CidrBlock", "value": "Ipv6CidrBlock"},
		{"label": "RouterTableIds", "value": "RouterTableIds", "children": []map[string]interface{}{
			{"label": "RouterTableIds", "value": "RouterTableIds"},
		}},
		{"label": "IsDefault", "value": "IsDefault"},
		{"label": "RegionId", "value": "RegionId"},
		{"label": "VRouterId", "value": "VRouterId"},
		{"label": "SecondaryCidrBlocks", "value": "SecondaryCidrBlocks"},
		{"label": "ResourceGroupId", "value": "ResourceGroupId"},
		{"label": "CenStatus", "value": "CenStatus"},
	}

	return
}

func getVpcValue() (vl map[string]interface{}) {
	vl = map[string]interface{}{
		"CenStatus":       "Attached",
		"CidrBlock":       "172.16.0.0/12",
		"CreationTime":    "2021-05-20T05:06:43Z",
		"Description":     "",
		"Ipv6CidrBlock":   "",
		"IsDefault":       false,
		"NatGatewayIds":   map[string]interface{}{},
		"OwnerId":         1015348250850386,
		"RegionId":        "cn-hangzhou",
		"ResourceGroupId": "rg-acfmvptyxg4liuq",
		"RouterTableIds": map[string]interface{}{
			"RouterTableIds": []string{"vtb-bp1jkpw9qlvcflyp7medu"},
		},
		"SecondaryCidrBlocks": map[string]interface{}{},
		"Status":              "Available",
		"UserCidrs":           map[string]interface{}{},
		"VRouterId":           "vrt-bp122bxsqrjjdpg5prhap",
		"VSwitchIds": map[string]interface{}{
			"VSwitchId": []string{"vsw-bp101q160d7twg1jv3lsz", "vsw-bp1ok43ripeiyyyp4txdk", "vsw-bp160idsoy3di3ks1k5d1", "vsw-bp1rkik7c2s7ctq3lnyic"},
		},
		"VpcId":   "vpc-bp14dvkl0px8x1kcmxb9s",
		"VpcName": "测试2",
	}

	return
}

func getNatFields() (fl []map[string]interface{}) {
	fl = []map[string]interface{}{
		{"label": "VpcId", "value": "VpcId"},
		{"label": "CreationTime", "value": "CreationTime"},
		{"label": "Status", "value": "Status"},
		{"label": "NatType", "value": "NatType"},
		{"label": "Spec", "value": "Spec"},
		{"label": "DeletionProtection", "value": "DeletionProtection"},
		{"label": "RegionId", "value": "RegionId"},
		{"label": "InstanceChargeType", "value": "InstanceChargeType"},
		{"label": "EcsMetricEnabled", "value": "EcsMetricEnabled"},
		{"label": "Description", "value": "Description"},
		{"label": "ExpiredTime", "value": "ExpiredTime"},
		{"label": "IpLists", "value": "IpLists", "children": []map[string]interface{}{
			{"label": "IpList", "value": "IpList", "children": []map[string]interface{}{
				{"label": "UsingStatus", "value": "UsingStatus"},
				{"label": "PrivateIpAddress", "value": "PrivateIpAddress"},
				{"label": "AllocationId", "value": "AllocationId"},
				{"label": "IpAddress", "value": "IpAddress"},
			}},
		}},
		{"label": "NatGatewayPrivateInfo", "value": "NatGatewayPrivateInfo", "children": []map[string]interface{}{
			{"label": "IzNo", "value": "IzNo"},
			{"label": "PrivateIpAddress", "value": "PrivateIpAddress"},
			{"label": "MaxBandwidth", "value": "MaxBandwidth"},
			{"label": "EniInstanceId", "value": "EniInstanceId"},
			{"label": "EniType", "value": "EniType"},
			{"label": "VswitchId", "value": "VswitchId"},
		}},
		{"label": "ResourceGroupId", "value": "ResourceGroupId"},
		{"label": "NatGatewayId", "value": "NatGatewayId"},
		{"label": "InternetChargeType", "value": "InternetChargeType"},
		{"label": "BusinessStatus", "value": "BusinessStatus"},
		{"label": "ForwardTableIds", "value": "ForwardTableIds", "children": []map[string]interface{}{
			{"label": "ForwardTableId", "value": "ForwardTableId"},
		}},
		{"label": "SnatTableIds", "value": "SnatTableIds", "children": []map[string]interface{}{
			{"label": "SnatTableId", "value": "SnatTableId"},
		}},
		{"label": "Name", "value": "Name"},
	}

	return
}

func getNatValue() (vl map[string]interface{}) {
	vl = map[string]interface{}{
		"Description":        "",
		"ResourceGroupId":    "rg-acfmvptyxg4liuq",
		"InstanceChargeType": "PrePaid",
		"BandwidthPackageIds": map[string]interface{}{
			"BandwidthPackageId": []string{},
		},
		"BusinessStatus": "Normal",
		"Name":           "",
		"NetworkType":    "",
		"ExpiredTime":    "2021-10-06T16:00Z",
		"Status":         "Available",
		"ForwardTableIds": map[string]interface{}{
			"ForwardTableId": []string{"ftb-bp1cboope6cwv1a4ex725"},
		},
		"IpLists": map[string]interface{}{
			"IpList": []interface{}{struct {
				UsingStatus      string `json:"UsedBySnatTable"`
				PrivateIpAddress string `json:"PrivateIpAddress"`
				AllocationId     string `json:"AllocationId"`
				IpAddress        string `json:"IpAddress"`
			}{
				UsingStatus:      "UsedBySnatTable",
				PrivateIpAddress: "",
				AllocationId:     "eip-23l95o7df",
				IpAddress:        "121.43.164.248",
			}},
		},
		"AutoPay":            false,
		"DeletionProtection": false,
		"NatType":            "Enhanced",
		"InternetChargeType": "PayBySpec",
		"NatGatewayPrivateInfo": map[string]interface{}{
			"IzNo":             "cn-hangzhou-i",
			"PrivateIpAddress": "10.199.241.64",
			"MaxBandwidth":     5120,
			"EniInstanceId":    "eni-bp1fzb1godeadiqifzqg",
			"EniType":          "",
			"VswitchId":        "vsw-bp1x7k8q56nyehkanvzlm",
		},
		"EcsMetricEnabled": false,
		"VpcId":            "vpc-bp1mnzts9zy59ezn19uk6",
		"SnatTableIds": map[string]interface{}{
			"SnatTableId": []string{"stb-bp17tgeratefqlvb0543i"},
		},
		"CreationTime":     "2020-05-06T07:01:13Z",
		"IcmpReplyEnabled": true,
		"RegionId":         "cn-hangzhou",
		"Spec":             "Small",
		"NatGatewayId":     "ngw-bp1dvqjg3f3m07lg81hp3",
	}

	return
}

func getVSwitchFields() (fl []map[string]interface{}) {
	fl = []map[string]interface{}{
		{"label": "CreationTime", "value": "CreationTime"},
		{"label": "Status", "value": "Status"},
		{"label": "VpcId", "value": "VpcId"},
		{"label": "IsDefault", "value": "IsDefault"},
		{"label": "AvailableIpAddressCount", "value": "AvailableIpAddressCount"},
		{"label": "Tags", "value": "Tags"},
		{"label": "RouteTable", "value": "RouteTable", "children": []map[string]interface{}{
			{"label": "RouteTableId", "value": "RouteTableId"},
			{"label": "RouteTableType", "value": "RouteTableType"},
		}},
		{"label": "NetworkAclId", "value": "NetworkAclId"},
		{"label": "OwnerId", "value": "OwnerId"},
		{"label": "VSwitchId", "value": "VSwitchId"},
		{"label": "CidrBlock", "value": "CidrBlock"},
		{"label": "Description", "value": "Description"},
		{"label": "ResourceGroupId", "value": "ResourceGroupId"},
		{"label": "ZoneId", "value": "ZoneId"},
		{"label": "Ipv6CidrBlock", "value": "Ipv6CidrBlock"},
		{"label": "VSwitchName", "value": "VSwitchName"},
	}

	return
}

func getVSwitchValue() (vl map[string]interface{}) {
	vl = map[string]interface{}{
		"Status":                  "Available",
		"IsDefault":               false,
		"Description":             "",
		"ZoneId":                  "cn-hangzhou-h",
		"ResourceGroupId":         "rg-acfmvptyxg4liuq",
		"NetworkAclId":            "",
		"VSwitchId":               "vsw-bp1db5aclnc7lwomn6o7r",
		"AvailableIpAddressCount": 249,
		"CidrBlock":               "10.96.47.0/24",
		"RouteTable": map[string]interface{}{
			"RouteTableId":   "vtb-23dztd1qz",
			"RouteTableType": "System",
		},
		"VpcId":         "vpc-23apusb5k",
		"OwnerId":       1015348250850386,
		"CreationTime":  "2021-05-24T07:56:22Z",
		"VSwitchName":   "数据域-H",
		"Ipv6CidrBlock": "",
		"ShareType":     "",
	}

	return
}

func getOssFields() (fl []map[string]interface{}) {
	fl = []map[string]interface{}{
		{"label": "Name", "value": "Name"},
		{"label": "Location", "value": "Location"},
		{"label": "CreationDate", "value": "CreationDate"},
		{"label": "StorageClass", "value": "StorageClass"},
		{"label": "RegionId", "value": "RegionId"},
	}

	return
}

func getOssValue() (vl map[string]interface{}) {
	vl = map[string]interface{}{
		"Name":         "servu-sjznfwzx",
		"Location":     "oss-cn-hangzhou",
		"CreationDate": 1583215102000,
		"StorageClass": "Standard",
		"RegionId":     "cn-hangzhou",
	}

	return
}

func GetAlicloudObjects(c *gin.Context) {
	var where string
	modelId := c.DefaultQuery("model_id", "")
	if modelId != "" {
		id, err := strconv.Atoi(modelId)
		if err != nil {
			errno.Abort(v.ErrBind, errors.New("请求参数model_id格式错误"), c)
			return
		}
		where = fmt.Sprintf(" and m.id = %d", id)
	}

	// 获取模型数据
	var ml []resource.Model
	var sql = `select m.id,mc.attribute from cmdb_models m,cmdb_model_configs mc 
		where m.id = mc.model_id and mc.release = true` + where
	if err := orm.DB.Raw(sql).Scan(&ml).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	// collectorId与modelId映射关系
	var mapping = make(map[int]int)
	// 采集器ID列表
	var collectorIds []int
	for _, m := range ml {
		var attr struct {
			FormDesc map[string]map[string]struct {
				Method    int `json:"method"`
				Collector struct {
					ID int `json:"id"`
				} `json:"collector"`
			} `json:"formDesc"`
		}
		json.Unmarshal(m.Attribute, &attr)

		// 获取自动采集器ID
		for _, field := range attr.FormDesc {
			for k, v := range field {
				if match, _ := regexp.MatchString("dataSource*", k); match {
					if v.Method == 3 {
						mapping[v.Collector.ID] = m.ID
						collectorIds = append(collectorIds, v.Collector.ID)
					}
				}
			}
		}
	}

	type item struct {
		CollectorId int             `json:"collector_id"`
		ModelId     int             `json:"model_id"`
		Way         json.RawMessage `json:"way"`
	}
	items := make([]item, 0)

	// 获取阿里云资源采集器信息
	if len(collectorIds) > 0 {
		var cis []governance.Collector
		var sql = `select id,way from cmdb_collectors where id in (?) and way @> '["alicloud"]'`
		if err := orm.DB.Raw(sql, collectorIds).Find(&cis).Error; err != nil {
			errno.Abort(v.ErrDatabase, errors.New("获取阿里云资源相关采集器信息失败："+err.Error()), c)
			return
		}
		fmt.Println("mapping", mapping)
		for _, ci := range cis {
			items = append(items, item{
				CollectorId: ci.ID,
				ModelId:     mapping[ci.ID],
				Way:         ci.Way,
			})
		}
	}

	var res = struct {
		Code    int         `json:"code"`
		Data    interface{} `json:"data"`
		Message string      `json:"message"`
	}{
		Code: 20000,
		Data: struct {
			Items interface{} `json:"items"`
		}{
			Items: items,
		},
		Message: "OK",
	}

	c.JSON(http.StatusOK, res)
}
