package huaweicloud

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strconv"

	"Micro/plugin/errno"
	"Micro/v"
	"cmdb/api/cloud/huaweicloud/services"
	"cmdb/model/governance"
	"cmdb/model/resource"
	"cmdb/orm"

	"github.com/gin-gonic/gin"
)

func List(c *gin.Context) {
	object := c.Param("object")

	switch object {
	case "ecs":
		services.ListEcs(c)
	case "drs":
		services.ListDrs(c)
	case "rds":
		services.ListRds(c)
	case "cdn":
		services.ListCdn(c)
	case "vpc":
		services.ListVpc(c)
	case "elb":
		services.ListElb(c)
	case "ims":
		services.ListIms(c)
	case "evs":
		services.ListEvs(c)
	case "nat":
		services.ListNat(c)
	case "dcs":
		services.ListDcs(c)
	case "ddm":
		services.ListDdm(c)
	default:
		errno.Abort(v.ErrBind, errors.New(fmt.Sprintf("暂不支持获取%s实例列表", object)), c)
	}

	return
}

func Describes(c *gin.Context) {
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
	case "ddm":
		describe.Fields = getDdmFields()
		describe.Value = getDdmValue()
	case "rds":
		describe.Fields = getRdsFields()
		describe.Value = getRdsValue()
	case "dcs":
		describe.Fields = getDcsFields()
		describe.Value = getDcsValue()
	case "elb":
		describe.Fields = getElbFields()
		describe.Value = getElbValue()
	case "vpc":
		describe.Fields = getVpcFields()
		describe.Value = getVpcValue()
	case "nat":
		describe.Fields = getNatFields()
		describe.Value = getNatValue()
	case "cdn":
		describe.Fields = getCdnFields()
		describe.Value = getCdnValue()

	case "drs":
		describe.Fields = getDrsFields()
		describe.Value = getDrsValue()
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
		{"label": "状态", "value": "Status"},
		{"label": "更新时间", "value": "Updated"},
		{"label": "自动释放时间", "value": "AutoTerminateTime"},
		{"label": "所在主机的主机ID", "value": "HostId"},
		{"label": "所在主机的主机名称", "value": "OSEXTSRVATTRhost"},
		{"label": "IP地址", "value": "Addresses"},
		{"label": "使用的密钥对名称", "value": "KeyName"},
		{"label": "镜像信息", "value": "Image", "children": []map[string]interface{}{
			{"label": "镜像ID", "value": "Id"},
		}},
		{"label": "当前任务的状态", "value": "OSEXTSTStaskState"},
		{"label": "当前状态", "value": "OSEXTSTSvmState"},
		{"label": "别名", "value": "OSEXTSRVATTRinstanceName"},
		{"label": "所在虚拟化主机名", "value": "OSEXTSRVATTRhypervisorHostname"},
		{"label": "规格信息", "value": "Flavor", "children": []map[string]interface{}{
			{"label": "规格ID", "value": "Id"},
			{"label": "规格名称", "value": "Name"},
			{"label": "对应的系统盘大小", "value": "Disk"},
			{"label": "对应的CPU核数", "value": "Vcpus"},
			{"label": "对应的内存大小（MB）", "value": "Ram"},
		}},
		{"label": "实例ID", "value": "Id"},
		{"label": "所属安全组列表", "value": "SecurityGroups", "children": []map[string]interface{}{
			{"label": "安全组名称或者UUID", "value": "Name"},
			{"label": "安全组ID", "value": "Id"},
		}},
		{"label": "所在可用区名称", "value": "OSEXTAZavailabilityZone"},
		{"label": "用户ID", "value": "UserId"},
		{"label": "名称", "value": "Name"},
		{"label": "创建时间", "value": "Created"},
		{"label": "所属租户ID", "value": "TenantId"},
		{"label": "diskConfig的类型", "value": "OSDCFdiskConfig"},
		{"label": "预留属性", "value": "AccessIPv4"},
		{"label": "预留属性", "value": "AccessIPv6"},
		{"label": "故障信息", "value": "Fault", "children": []map[string]interface{}{
			{"label": "错误码", "value": "code"},
			{"label": "异常出现的时间", "value": "created"},
			{"label": "异常描述信息", "value": "message"},
			{"label": "异常详情信息", "value": "details"},
		}},
		{"label": "进度", "value": "Progress"},
		{"label": "电源状态", "value": "OSEXTSTSpowerState"},
		{"label": "config drive信息", "value": "ConfigDrive"},
		{"label": "元数据", "value": "Metadata", "children": []map[string]interface{}{
			{"label": "支持的企业主机安全、主机监控", "value": "__support_agent_list"},
			{"label": "规格名称", "value": "cascaded.instance_extrainfo"},
			{"label": "计费类型", "value": "charging_mode"},
			{"label": "镜像名称", "value": "image_name"},
			{"label": "镜像ID", "value": "metering.image_id"},
			{"label": "镜像类型", "value": "metering.imagetype"},
			{"label": "订单ID", "value": "metering.order_id"},
			{"label": "产品ID", "value": "metering.product_id"},
			{"label": "资源规格", "value": "metering.resourcespeccode"},
			{"label": "资源类型", "value": "metering.resourcetype"},
			{"label": "操作系统位数", "value": "os_bit"},
			{"label": "操作系统类型", "value": "os_type"},
			{"label": "VPC ID", "value": "vpc_id"},
		}},
		{"label": "启动时间", "value": "OSSRVUSGlaunchedAt"},
		{"label": "删除时间", "value": "OSSRVUSGterminatedAt"},
		{"label": "磁盘", "value": "OsExtendedVolumesvolumesAttached", "children": []map[string]interface{}{
			{"label": "磁盘ID", "value": "Id"},
			{"label": "是否一并删除该磁盘", "value": "DeleteOnTermination"},
			{"label": "启动标识", "value": "BootIndex"},
			{"label": "云硬盘挂载盘符", "value": "Device"},
		}},
		{"label": "描述", "value": "Description"},
		{"label": "nova-compute状态", "value": "HostStatus"},
		{"label": "主机名", "value": "OSEXTSRVATTRhostname"},
		{"label": "预留ID", "value": "OSEXTSRVATTRreservationId"},
		{"label": "启动顺序", "value": "OSEXTSRVATTRlaunchIndex"},
		{"label": "kernel image UUID", "value": "OSEXTSRVATTRkernelId"},
		{"label": "ramdisk image UUID", "value": "OSEXTSRVATTRramdiskId"},
		{"label": "设备名称", "value": "OSEXTSRVATTRrootDeviceName"},
		{"label": "创建时指定的user_data", "value": "OSEXTSRVATTRuserData"},
		{"label": "是否为锁定状态", "value": "Locked"},
		{"label": "标签", "value": "Tags"},
		{"label": "调度信息", "value": "OsschedulerHints", "children": []map[string]interface{}{
			{"label": "反亲和性组信息", "value": "Group"},
			{"label": "专属主机或共享池", "value": "Tenancy"},
			{"label": "专属主机ID", "value": "DedicatedHostId"},
		}},
		{"label": "所属的企业项目ID", "value": "EnterpriseProjectId"},
		{"label": "系统标签", "value": "SysTags", "children": []map[string]interface{}{
			{"label": "系统标签的Key值", "value": "Key"},
			{"label": "系统标签的value值", "value": "Value"},
		}},
		{"label": "自定义CPU选项", "value": "CpuOptions", "children": []map[string]interface{}{
			{"label": "CPU超线程数", "value": "HwcpuThreads"},
		}},
		{"label": "hypervisor信息", "value": "Hypervisor", "children": []map[string]interface{}{
			{"label": "类型", "value": "HypervisorType"},
			{"label": "csd信息", "value": "CsdHypervisor"},
		}},
	}

	return
}

func getEcsValue() (vl map[string]interface{}) {
	vl = map[string]interface{}{
		"status":               "ACTIVE",
		"updated":              "2020-12-08T14:55:06Z",
		"auto_terminate_time":  "",
		"hostId":               "5c5eb196c370de845506329f538f623beaf9d9d4e0a6142dfce1300c",
		"OS-EXT-SRV-ATTR:host": "5c5eb196c370de845506329f538f623beaf9d9d4e0a6142dfce1300c",
		"addresses": map[string]interface{}{
			"50031434-71df-4167-850e-f80afea47a6f": map[string]interface{}{
				"version":                 "4",
				"addr":                    "10.0.1.53",
				"OS-EXT-IPS:type":         "fixed",
				"OS-EXT-IPS-MAC:mac_addr": "fa:16:3e:9b:12:e4",
				"OS-EXT-IPS:port_id":      "de22ee7d-5ff2-491a-a3e7-fcd8581770f7",
			},
		},
		"key_name": "",
		"image": map[string]interface{}{
			"id": "dbe4cdf6-86fa-4191-9ee4-1a5142bab2f3",
		},
		"OS-EXT-STS:task_state":               "",
		"OS-EXT-STS:vm_state":                 "active",
		"OS-EXT-SRV-ATTR:instance_name":       "instance-004d41db",
		"OS-EXT-SRV-ATTR:hypervisor_hostname": "c974c64790389699dd08d5865f9b5d0f2a042f045027b4543dfc0741",
		"flavor": map[string]interface{}{
			"id":    "c3.xlarge.2",
			"name":  "c3.xlarge.2",
			"disk":  "0",
			"vcpus": "4",
			"ram":   "8192",
		},
		"id": "14170393-8beb-46ce-aa66-bc651c87ea02",
		"security_groups": map[string]interface{}{
			"name": "default",
			"id":   "7334b5df-cd21-4dbc-b3ce-faf355d10934",
		},
		"OS-EXT-AZ:availability_zone": "cn-east-2a",
		"user_id":                     "0627abf6110026c94f6ec00f92bb44e0",
		"name":                        "ecs-shanghai2-02",
		"created":                     "2020-08-10T14:38:12Z",
		"tenant_id":                   "0627abf5ff8026c92f6cc00f152fad37",
		"OS-DCF:diskConfig":           "MANUAL",
		"accessIPv4":                  "",
		"accessIPv6":                  "",
		"progress":                    0,
		"OS-EXT-STS:power_state":      1,
		"config_drive":                "",
		"metadata": map[string]interface{}{
			"__support_agent_list":        "hss",
			"cascaded.instance_extrainfo": "clock_adjustment:28800,pcibridge:1",
			"charging_mode":               "1",
			"image_name":                  "Windows Server 2019 Datacenter 64bit",
			"metering.image_id":           "dbe4cdf6-86fa-4191-9ee4-1a5142bab2f3",
			"metering.imagetype":          "gold",
			"metering.order_id":           "CS2008102237UY0GJ",
			"metering.product_id":         "00301-84141-0--0",
			"metering.resourcespeccode":   "c3.xlarge.2.win",
			"metering.resourcetype":       "1",
			"os_bit":                      "64",
			"os_type":                     "Windows",
			"vpc_id":                      "50031434-71df-4167-850e-f80afea47a6f",
		},
		"OS-SRV-USG:launched_at":   "2020-08-10T14:38:24.000000",
		"OS-SRV-USG:terminated_at": "",
		"os-extended-volumes:volumes_attached": map[string]interface{}{
			"id":                    "299b95f2-ec3e-4640-aad2-2821783d743b",
			"delete_on_termination": "false",
			"bootIndex":             "0",
			"device":                "/dev/vda",
		},
		"description":                      "",
		"host_status":                      "UP",
		"OS-EXT-SRV-ATTR:hostname":         "ecs-shanghai2-02",
		"OS-EXT-SRV-ATTR:reservation_id":   "r-65r0fhvk",
		"OS-EXT-SRV-ATTR:launch_index":     0,
		"OS-EXT-SRV-ATTR:kernel_id":        "",
		"OS-EXT-SRV-ATTR:ramdisk_id":       "",
		"OS-EXT-SRV-ATTR:root_device_name": "/dev/vda",
		"locked":                           false,
		"tags":                             []interface{}{},
		"os:scheduler_hints":               map[string]interface{}{},
		"enterprise_project_id":            "3e33eb98-4308-47c7-9710-2eadfbb324e3",
		"sys_tags": map[string]interface{}{
			"key":   "_sys_enterprise_project_id",
			"value": "3e33eb98-4308-47c7-9710-2eadfbb324e3",
		},
		"cpu_options": map[string]interface{}{},
	}

	return
}

func getDrsFields() (fl []map[string]interface{}) {
	fl = []map[string]interface{}{
		{"label": "类型", "value": "type"},
		{"label": "最小值", "value": "min"},
		{"label": "最大值", "value": "max"},
		{"label": "实际值", "value": "quota"},
		{"label": "已使用的配额值", "value": "used"},
	}

	return
}

func getDrsValue() (vl map[string]interface{}) {
	vl = map[string]interface{}{
		"DrsInstanceId":   "drdssen12****",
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

func getDdmFields() (fl []map[string]interface{}) {
	fl = []map[string]interface{}{
		{"label": "实例ID", "value": "Id"},
		{"label": "名称", "value": "Name"},
		{"label": "状态", "value": "Status"},
		{"label": "创建时间", "value": "Created"},
		{"label": "更新时间", "value": "Updated"},
		{"label": "可用区名称", "value": "AvailableZone"},
		{"label": "虚拟私有云的ID", "value": "VpcId"},
		{"label": "子网ID", "value": "SubnetId"},
		{"label": "安全组ID", "value": "SecurityGroupId"},
		{"label": "节点数量", "value": "NodeCount"},
		{"label": "DDM实例访问地址", "value": "AccessIp"},
		{"label": "DDM实例访问端口", "value": "AccessPort"},
		{"label": "CPU个数", "value": "CoreCount"},
		{"label": "内存大小（G）", "value": "RamCapacity"},
		{"label": "响应信息", "value": "ErrorMsg"},
		{"label": "节点状态", "value": "NodeStatus"},
		{"label": "企业项目ID", "value": "EnterpriseProjectId"},
		{"label": "租户在某一region下的project ID", "value": "ProjectId"},
		{"label": "引擎版本号（Core实例版本号）", "value": "EngineVersion"},
		{"label": "包周期的实例订单id", "value": "OrderId"},
	}

	return
}

func getDdmValue() (vl map[string]interface{}) {
	vl = map[string]interface{}{
		"id":                    "2bdb640df414416e8b8b5c41fd162606in09",
		"status":                "RUNNING",
		"name":                  "ddm-test",
		"created":               "2021-10-19T09:02:48+0000",
		"updated":               "2021-12-06T13:20:16+0000",
		"available_zone":        "cn-east-3a",
		"vpc_id":                "50481f8e-0200-43b9-97b4-2d09472cc11b",
		"subnet_id":             "320bc660-a2f7-49aa-bc91-c27e2b8cf6ef",
		"security_group_id":     "014a8edf-9d68-47a3-ad6d-adeed3daadc2",
		"node_count":            1,
		"access_ip":             "10.199.232.243",
		"access_port":           "5066",
		"core_count":            "16",
		"ram_capacity":          "32",
		"node_status":           "RUNNING",
		"enterprise_project_id": "3e33eb98-4308-47c7-9710-2eadfbb324e3",
		"project_id":            "0732ba7ca18026a12f29c00f5afc5abe",
		"engine_version":        "3.0.6",
		"order_id":              "CS2110191658L1HJ8",
	}

	return
}

func getRdsFields() (fl []map[string]interface{}) {
	fl = []map[string]interface{}{
		{"label": "ID", "value": "Id"},
		{"label": "状态", "value": "Status"},
		{"label": "是否开启SSL", "value": "EnableSsl"},
		{"label": "[]内网IP地址列表", "value": "PrivateIps"},
		{"label": "[]内网DNS名称列表", "value": "PrivateDnsNames"},
		{"label": "[]外网IP地址列表", "value": "PublicIps"},
		{"label": "类型", "value": "Type"},
		{"label": "创建时间", "value": "Created"},
		{"label": "更新时间", "value": "Updated"},
		{"label": "默认用户名", "value": "DbUserName"},
		{"label": "数据库切换策略", "value": "SwitchStrategy"},
		{"label": "可维护时间窗（UTC时间）", "value": "MaintenanceWindow"},
		{"label": "[]节点信息", "value": "Nodes", "children": []map[string]interface{}{
			{"label": "节点ID", "value": "Id"},
			{"label": "节点名称", "value": "Name"},
			{"label": "节点类型", "value": "Role"},
			{"label": "节点状态", "value": "Status"},
			{"label": "可用区", "value": "AvailabilityZone"},
		}},
		{"label": "[]关联实例列表", "value": "RelatedInstance", "children": []map[string]interface{}{
			{"label": "关联实例ID", "value": "Id"},
			{"label": "关联实例类型", "value": "Type"},
		}},
		{"label": "名称", "value": "Name"},
		{"label": "数据存储信息", "value": "Datastore", "children": []map[string]interface{}{
			{"label": "数据库引擎", "value": "Type"},
			{"label": "数据库版本", "value": "Version"},
			{"label": "数据库完整版本号", "value": "CompleteVersion"},
		}},
		{"label": "HA配置参数", "value": "Ha", "children": []map[string]interface{}{
			{"label": "备机同步参数", "value": "ReplicationMode"},
		}},
		{"label": "端口", "value": "Port"},
		{"label": "自动备份策略", "value": "BackupStrategy", "children": []map[string]interface{}{
			{"label": "备份时间段", "value": "StartTime"},
			{"label": "指定备份文件的可保存天数", "value": "KeepDays"},
		}},
		{"label": "企业项目ID", "value": "EnterpriseProjectId"},
		{"label": "用于磁盘加密的密钥ID", "value": "DiskEncryptionId"},
		{"label": "规格码", "value": "FlavorRef"},
		{"label": "CPU", "value": "Cpu"},
		{"label": "内存（GB）", "value": "Mem"},
		{"label": "磁盘信息", "value": "Volume", "children": []map[string]interface{}{
			{"label": "磁盘类型", "value": "Type"},
			{"label": "磁盘大小（GB）", "value": "Size"},
		}},
		{"label": "区域ID", "value": "Region"},
		{"label": "虚拟私有云ID", "value": "VpcId"},
		{"label": "子网ID", "value": "SubnetId"},
		{"label": "安全组ID", "value": "SecurityGroupId"},
		{"label": "计费类型信息", "value": "ChargeInfo", "children": []map[string]interface{}{
			{"label": "计费模式", "value": "ChargeMode"},
		}},
		{"label": "ReadOnlyDBInstanceIds", "value": "ReadOnlyDBInstanceIds", "children": []map[string]interface{}{
			{"label": "ReadOnlyDBInstanceId", "value": "ReadOnlyDBInstanceId"},
		}},
		{"label": "时区", "value": "TimeZone"},
		{"label": "[]标签信息", "value": "Tags", "children": []map[string]interface{}{
			{"label": "标签键", "value": "Key"},
			{"label": "标签值", "value": "Value"},
		}},
		{"label": "备份空间使用量（GB）", "value": "BackupUsedSpace"},
		{"label": "磁盘空间使用量（GB）", "value": "StorageUsedSpace"},
		{"label": "订单ID", "value": "OrderId"},
		{"label": "是否已被DDM实例关联", "value": "AssociatedWithDdm"},
		{"label": "实例的备注信息", "value": "Alias"},
		{"label": "实例磁盘的最大IOPS值", "value": "MaxIops"},
		{"label": "到期时间", "value": "ExpirationTime"},
	}

	return
}

func getRdsValue() (vl map[string]interface{}) {
	vl = map[string]interface{}{
		"id":         "b4f5c04aeb924c0b80c820866ea3602cin01",
		"status":     "ACTIVE",
		"enable_ssl": false,
		"private_ips": []string{
			"10.199.232.111",
		},
		"private_dns_names": []string{
			"b4f5c04aeb924c0b80c820866ea3602cin01.internal.cn-east-3.mysql.rds.myhuaweicloud.com",
		},
		"public_ips":         []string{},
		"type":               "Ha",
		"created":            "2021-10-19T08:41:59+0000",
		"updated":            "2021-12-07T10:20:04+0000",
		"db_user_name":       "root",
		"switch_strategy":    "reliability",
		"maintenance_window": "18:00-22:00",
		"nodes":              []map[string]interface{}{},
		"related_instance":   []string{},
		"name":               "rds-test-0000",
		"datastore": map[string]string{
			"type":    "MySQL",
			"version": "8.0",
		},
		"ha": map[string]interface{}{
			"replication_mode": "semisync",
		},
		"port": 3306,
		"backup_strategy": map[string]interface{}{
			"start_time": "16:00-17:00",
			"keep_days":  7,
		},
		"enterprise_project_id": "3e33eb98-4308-47c7-9710-2eadfbb324e3",
		"disk_encryption_id":    "",
		"flavor_ref":            "rds.mysql.n1.large.2.ha",
		"cpu":                   "2",
		"mem":                   "4",
		"volume": map[string]interface{}{
			"type": "CLOUDSSD",
			"size": 50,
		},
		"region":            "cn-east-3",
		"vpc_id":            "50481f8e-0200-43b9-97b4-2d09472cc11b",
		"subnet_id":         "320bc660-a2f7-49aa-bc91-c27e2b8cf6ef",
		"security_group_id": "649e08ac-f095-4f67-8702-57f3327f6d28",
		"charge_info": map[string]interface{}{
			"charge_mode": "prePaid",
		},
		"time_zone":           "UTC+08:00",
		"tags":                []string{},
		"order_id":            "CS2110191634I31EI",
		"associated_with_ddm": true,
		"alias":               "",
	}

	return
}

func getElbFields() (fl []map[string]interface{}) {
	fl = []map[string]interface{}{
		{"label": "实例ID", "value": "Id"},
		{"label": "名称", "value": "Name"},
		{"label": "描述", "value": "Description"},
		{"label": "配置状态", "value": "ProvisioningStatus"},
		{"label": "管理状态", "value": "AdminStateUp"},
		{"label": "生产者名称", "value": "Provider"},
		{"label": "关联的后端云服务器组ID的列表", "value": "Pools", "children": []map[string]interface{}{
			{"label": "云服务器组ID", "value": "Id"},
		}},
		{"label": "关联的监听器ID的列表", "value": "Listeners", "children": []map[string]interface{}{
			{"label": "监听器ID", "value": "Id"},
		}},
		{"label": "操作状态", "value": "OperatingStatus"},
		{"label": "虚拟IP", "value": "VipAddress"},
		{"label": "子网ID", "value": "VipSubnetCidrId"},
		{"label": "所在的项目ID", "value": "ProjectId"},
		{"label": "虚拟IP对应的端口ID", "value": "VipPortId"},
		{"label": "标签", "value": "Tags", "children": []map[string]interface{}{
			{"label": "标签值", "value": "Value"},
			{"label": "标签键", "value": "Key"},
		}},
		{"label": "创建时间", "value": "CreatedAt"},
		{"label": "更新时间", "value": "UpdatedAt"},
		{"label": "是否是性能保障性实例", "value": "Guaranteed"},
		{"label": "VPC ID", "value": "VpcId"},
		{"label": "公网ELB实例绑定EIP信息", "value": "Eips"},
		{"label": "双栈实例对应v6的ip地址", "value": "Ipv6VipAddress"},
		{"label": "双栈实例对应v6的网络id", "value": "Ipv6VipVirsubnetId"},
		{"label": "IPv6的VIP端口id", "value": "Ipv6VipPortId"},
		{"label": "可用区列表", "value": "AvailabilityZoneList"},
		{"label": "企业项目ID", "value": "EnterpriseProjectId"},
		{"label": "四层Flavor", "value": "L4FlavorId"},
		{"label": "预留L4弹性flavor", "value": "L4ScaleFlavorId"},
		{"label": "七层Flavor", "value": "L7FlavorId"},
		{"label": "预留弹性flavor", "value": "L7ScaleFlavorId"},
		{"label": "弹性公网EIP信息", "value": "Publicips", "children": []map[string]interface{}{
			{"label": "弹性公网ip配置id", "value": "PublicipId"},
			{"label": "IP地址", "value": "PublicipAddress"},
			{"label": "IP版本信息", "value": "IpVersion"},
		}},
		{"label": "下联面子网ID", "value": "ElbVirsubnetIds"},
		{"label": "下联面子网类型", "value": "ElbVirsubnetType"},
		{"label": "是否启用跨VPC后端转发", "value": "IpTargetEnable"},
		{"label": "是否开启删除保护", "value": "DeletionProtectionEnable"},
		{"label": "负载均衡器的冻结场景", "value": "FrozenScene"},
	}

	return
}

func getElbValue() (vl map[string]interface{}) {
	vl = map[string]interface{}{
		"id":                     "4fcfd7a8-6775-4f8b-a4db-6ff5465faf30",
		"description":            "",
		"provisioning_status":    "ACTIVE",
		"admin_state_up":         true,
		"provider":               "vlb",
		"pools":                  []interface{}{},
		"listeners":              []interface{}{},
		"elb_virsubnet_ids":      []interface{}{},
		"operating_status":       "ONLINE",
		"vip_address":            "10.99.10.39",
		"vip_subnet_cidr_id":     "e4576fd0-c513-4b3c-b1c8-85f2ec00588a",
		"name":                   "sh-bd-governor",
		"project_id":             "0732ba7ca18026a12f29c00f5afc5abe",
		"vip_port_id":            "f5f35141-db39-4fb9-ac21-4e863e5056a9",
		"tags":                   []interface{}{},
		"created_at":             "2021-10-13T02:44:49Z",
		"updated_at":             "2021-10-13T02:49:03Z",
		"guaranteed":             false,
		"vpc_id":                 "f558d00a-1dbb-4a5b-b7d0-39d8e8686292",
		"eips":                   []interface{}{},
		"ipv6_vip_address":       "",
		"ipv6_vip_virsubnet_id":  "",
		"ipv6_vip_port_id":       "",
		"availability_zone_list": []interface{}{},
		"enterprise_project_id":  "3e33eb98-4308-47c7-9710-2eadfbb324e3",
		"l4_flavor_id":           "",
		"l4_scale_flavor_id":     "",
		"l7_flavor_id":           "",
		"l7_scale_flavor_id":     "",
		"publicips":              []interface{}{},
		"ip_target_enable":       false,
		"frozen_scene":           "",
	}

	return
}

func getDcsFields() (fl []map[string]interface{}) {
	fl = []map[string]interface{}{
		{"label": "实例ID", "value": "InstanceId"},
		{"label": "实例名称", "value": "Name"},
		{"label": "VPC ID", "value": "VpcId"},
		{"label": "VPC的名称", "value": "VpcName"},
		{"label": "计费模式", "value": "ChargingMode"},
		{"label": "子网ID", "value": "SubnetId"},
		{"label": "安全组ID", "value": "SecurityGroupId"},
		{"label": "创建时间", "value": "CreatedAt"},
		{"label": "是否选择支持ssl", "value": "EnableSsl"},
		{"label": "总内存", "value": "MaxMemory"},
		{"label": "已使用的内存", "value": "UsedMemory"},
		{"label": "Redis缓存实例绑定的弹性IP地址的id", "value": "PublicipId"},
		{"label": "Redis缓存实例绑定的弹性IP地址", "value": "PublicipAddress"},
		{"label": "缓存容量（G）", "value": "Capacity"},
		{"label": "小规格缓存容量（G）", "value": "CapacityMinor"},
		{"label": "订单ID", "value": "OrderId"},
		{"label": "维护时间窗开始时间", "value": "MaintainBegin"},
		{"label": "维护时间窗结束时间", "value": "MaintainEnd"},
		{"label": "缓存引擎", "value": "Engine"},
		{"label": "缓存版本", "value": "EngineVersion"},
		{"label": "实例是否存在升级任务", "value": "ServiceUpgrade"},
		{"label": "是否允许免密码访问缓存实例", "value": "NoPasswordAccess"},
		{"label": "升级任务的ID", "value": "ServiceTaskId"},
		{"label": "连接缓存实例的IP地址", "value": "Ip"},
		{"label": "通过密码认证访问缓存实例的认证用户名", "value": "AccessUser"},
		{"label": "Redis缓存实例是否开启公网访问功能", "value": "EnablePublicip"},
		{"label": "缓存的端口", "value": "Port"},
		{"label": "用户id", "value": "UserId"},
		{"label": "用户名", "value": "UserName"},
		{"label": "实例的域名", "value": "DomainName"},
		{"label": "产品规格编码", "value": "SpecCode"},
		{"label": "实例状态", "value": "Status"},
		{"label": "标签", "value": "Tags", "children": []map[string]interface{}{
			{"label": "标签键", "value": "Value"},
			{"label": "标签值", "value": "Key"},
		}},
		{"label": "企业项目ID", "value": "EnterpriseProjectId"},
		{"label": "实例描述备注", "value": "Description"},
		{"label": "实例CPU类型", "value": "CpuType"},
		{"label": "有资源的可用区编码", "value": "AzCodes"},
	}

	return
}

func getDcsValue() (vl map[string]interface{}) {
	vl = map[string]interface{}{
		"charging_mode":         1,
		"vpc_id":                "e751e621-58f8-4682-a504-311b18c828c9",
		"subnet_id":             "c146457e-cb9c-412b-ade7-156c19dc7fa9",
		"security_group_id":     "securityGroupId",
		"created_at":            "2021-10-13T02:39:22.945Z",
		"enable_ssl":            false,
		"max_memory":            256,
		"used_memory":           2,
		"capacity":              0,
		"capacity_minor":        ".25",
		"order_id":              "CS2110200934LV9XZ",
		"maintain_begin":        "02:00:00",
		"maintain_end":          "06:00:00",
		"engine":                "Redis",
		"engine_version":        "4.0",
		"service_upgrade":       false,
		"no_password_access":    "false",
		"service_task_id":       "",
		"ip":                    "10.99.56.118",
		"instance_id":           "21a85d82-f41b-4370-b430-a5e018ce9077",
		"enable_publicip":       false,
		"port":                  6379,
		"user_id":               "0627abf6da0026be1fbfc00fb101c27f",
		"user_name":             "servyouhwcloud",
		"domain_name":           "redis-21a85d82-f41b-4370-b430-a5e018ce9077.dcs.huaweicloud.com",
		"name":                  "sh-bd-governor",
		"spec_code":             "redis.ha.xu1.tiny.r2.256",
		"status":                "RUNNING",
		"enterprise_project_id": "2c040c5e-57b4-4626-b95a-c7eb0a15f819",
		"description":           "",
		"cpu_type":              "x86_64",
		"az_codes": []string{
			"cn-east-3c",
			"cn-east-3b",
		},
	}

	return
}

func getCdnFields() (fl []map[string]interface{}) {
	fl = []map[string]interface{}{
		{"label": "实例ID", "value": "Id"},
		{"label": "域名名称", "value": "DomainName"},
		{"label": "业务类型", "value": "BusinessType"},
		{"label": "域名所属用户的domain_id", "value": "UserDomainId"},
		{"label": "状态", "value": "DomainStatus"},
		{"label": "CNAME", "value": "Cname"},
		{"label": "源站域名或源站IP", "value": "Sources", "children": []map[string]interface{}{
			{"label": "源站IP（非内网IP）或者域名", "value": "IpOrDomain"},
			{"label": "源站类型", "value": "OriginType"},
			{"label": "主备状态", "value": "ActiveStandby"},
			{"label": "是否开启Obs静态网站托管", "value": "EnableObsWebHosting"},
		}},
		{"label": "DomainOriginHost", "value": "DomainOriginHost"},
		{"label": "是否开启HTTPS加速", "value": "HttpsStatus"},
		{"label": "创建时间", "value": "CreateTime"},
		{"label": "修改时间", "value": "ModifyTime"},
		{"label": "封禁状态", "value": "Disabled"},
		{"label": "锁定状态", "value": "Locked"},
		{"label": "自动刷新预热", "value": "AutoRefreshPreheat"},
		{"label": "加速服务范围", "value": "ServiceArea"},
		{"label": "Range回源状态", "value": "RangeStatus"},
		{"label": "回源跟随状态", "value": "FollowStatus"},
		{"label": "是否暂停源站回源", "value": "OriginStatus"},
		{"label": "域名禁用原因", "value": "BannedReason"},
		{"label": "域名锁定原因", "value": "LockedReason"},
		{"label": "域名资源所属企业项目ID", "value": "EnterpriseProjectId"},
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

func getVpcFields() (fl []map[string]interface{}) {
	fl = []map[string]interface{}{
		{"label": "VPC ID", "value": "Id"},
		{"label": "名称", "value": "Name"},
		{"label": "描述", "value": "Description"},
		{"label": "可用子网的范围", "value": "Cidr"},
		{"label": "扩展网段", "value": "ExtendCidrs"},
		{"label": "状态", "value": "Status"},
		{"label": "所属的项目ID", "value": "ProjectId"},
		{"label": "所属的企业项目ID", "value": "EnterpriseProjectId"},
		{"label": "创建时间", "value": "CreatedAt"},
		{"label": "更新时间", "value": "UpdatedAt"},
		{"label": "关联资源类型和数量", "value": "CloudResources", "children": []map[string]interface{}{
			{"label": "资源类型", "value": "ResourceType"},
			{"label": "资源数量", "value": "ResourceCount"},
		}},
		{"label": "标签", "value": "Tags", "children": []map[string]interface{}{
			{"label": "标签键", "value": "Key"},
			{"label": "标签值", "value": "Value"},
		}},
	}

	return
}

func getVpcValue() (vl map[string]interface{}) {
	vl = map[string]interface{}{
		"id":                    "2441d41e-4aea-47bd-98f8-67baf002c957",
		"name":                  "vpc-default",
		"description":           "vpc-default",
		"cidr":                  "192.168.0.0/16",
		"extend_cidrs":          []string{},
		"status":                "ACTIVE",
		"project_id":            "07575e34ea8025062f64c00fe5075310",
		"enterprise_project_id": "bf25f3a0-0c55-468e-ac2f-d5e06adcdd17",
		"created_at":            "2020-08-05T01:10:33Z",
		"updated_at":            "2020-08-05T01:10:33Z",
		"cloud_resources": []interface{}{struct {
			ResourceType    string `json:"resource_type"`
			ResourceContent int    `json:"resource_count"`
		}{
			ResourceType:    "routetable",
			ResourceContent: 1,
		},
			struct {
				ResourceType    string `json:"resource_type"`
				ResourceContent int    `json:"resource_count"`
			}{
				ResourceType:    "virsubnet",
				ResourceContent: 1,
			}},
		"tags": []string{},
	}

	return
}

func getNatFields() (fl []map[string]interface{}) {
	fl = []map[string]interface{}{
		{"label": "实例ID", "value": "Id"},
		{"label": "实例名称", "value": "Name"},
		{"label": "项目ID", "value": "TenantId"},
		{"label": "描述", "value": "Description"},
		{"label": "规格", "value": "Spec"},
		{"label": "实例状态", "value": "Status"},
		{"label": "解冻/冻结状态", "value": "AdminStateUp"},
		{"label": "创建时间", "value": "CreatedAt"},
		{"label": "VPC ID", "value": "RouterId"},
		{"label": "下行口（DVR的下一跳）所属的network id", "value": "InternalNetworkId"},
		{"label": "企业项目ID", "value": "EnterpriseProjectId"},
	}

	return
}

func getNatValue() (vl map[string]interface{}) {
	vl = map[string]interface{}{
		"id":                    "4d6b478f-24d4-429d-9590-71d742e87bac",
		"tenant_id":             "0627abf5ff8026c92f6cc00f152fad37",
		"name":                  "nat-gateway-shangha2",
		"description":           "",
		"spec":                  "1",
		"status":                "ACTIVE",
		"admin_state_up":        true,
		"created_at":            "2020-08-10T14:25:50Z",
		"router_id":             "50031434-71df-4167-850e-f80afea47a6f",
		"internal_network_id":   "a64f86de-9a10-475e-a76a-f616da63c7ce",
		"enterprise_project_id": "bf25f3a0-0c55-468e-ac2f-d5e06adcdd17",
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

func GetHuaweicloudObjects(c *gin.Context) {
	var where string
	modelId := c.DefaultQuery("model_id", "")
	if modelId != "" {
		id, err := strconv.Atoi(modelId)
		if err != nil {
			errno.Abort(v.ErrBind, errors.New("请求参数model_id格式错误"), c)
			return
		}
		where = fmt.Sprintf("id = %d", id)
	}

	// 获取模型数据
	var ml []resource.Model
	if err := orm.DB.Select("id,attribute").Where(where).Find(&ml).Error; err != nil {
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
