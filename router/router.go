package router

import (
	"net/http"

	"Micro/plugin/header"
	"Micro/plugin/jwt"
	"cmdb/api"
	"cmdb/api/bill"
	"cmdb/api/chatops"
	"cmdb/api/cloud/alicloud"
	"cmdb/api/cloud/huaweicloud"
	"cmdb/api/governance/collect"
	"cmdb/api/governance/jobrunner"
	jobCollect "cmdb/api/governance/jobrunner/collect"
	"cmdb/api/governance/jobrunner/collect/ansible"
	"cmdb/api/governance/jobrunner/collect/k8s"
	"cmdb/api/governance/quality"
	"cmdb/api/governance/scan"
	wsAlicloud "cmdb/api/governance/websocket/alicloud"
	"cmdb/api/jumpserver"
	"cmdb/api/net"
	"cmdb/api/openapi"
	"cmdb/api/resource"
	"cmdb/api/resource/instance"
	"cmdb/api/resource/model"
	"cmdb/api/resource/tree"
	"cmdb/api/stats"
	"cmdb/api/stats/bigscreen"
	"cmdb/api/vault"
	"cmdb/tools"

	"github.com/gin-gonic/gin"
)

// Load loads the middlewares, routes, handlers.
func Load(g *gin.Engine, orm gin.HandlerFunc, mw ...gin.HandlerFunc) *gin.Engine {
	// Middlewares.
	g.Use(gin.Recovery())
	g.Use(header.NoCache)
	g.Use(header.Options)
	g.Use(header.Secure)
	g.Use(header.RequestId)
	// Database.
	g.Use(orm)
	// Middlewares.
	g.Use(mw...)
	// Token & Auth.
	g.Use(jwt.Token)
	// g.Use(auth.IAM)

	// 404 Handler.
	g.NoRoute(func(c *gin.Context) {
		c.String(http.StatusNotFound, "The incorrect API route.")
	})

	/* 测试用，待删 */
	g.GET("/vaiwan", api.Vaiwan)
	g.POST("/vaiwan/:state", api.Vaiwan)

	// The api handler.
	// 资源模型
	mod := g.Group("/v1/models")
	{
		mod.POST("", model.CreateModel)
		mod.POST("/import", model.ImportModel) // 导入模型数据
		mod.POST("/export", model.ExportModel) // 导出模型数据
		mod.GET("", model.GetModels)
		mod.GET("/:id", model.GetModelById)
		mod.GET("/:id/configs", model.GetModelConfigsById)
		mod.DELETE("/:id", model.DeleteModel)
		mod.PUT("/:id", model.UpdateModel)
		mod.PUT("/:id/ports", model.UpdateModelPorts)
		mod.PUT("/:id/relationships", model.UpdateModelRelationships)
		mod.PATCH("/:id/plugin", model.UpdateModelPlugin)
		mod.PATCH("/:id/owner", model.UpdateModelOwner)
		mod.PATCH("/:id/release", model.ReleaseModelConfig)
		// 资源模型“高级筛选”字段的所有值列表
		mod.GET("/:id/fields/values", instance.GetFieldsValues)
	}
	g.GET("/v1/model/ips", model.GetModelsHasIp)

	// 资源公共属性
	public := g.Group("/v1/publics")
	{
		public.POST("", resource.CreatePublic)
		public.GET("", resource.GetPublics)
		public.GET("/:id", resource.GetPublicById)
		public.DELETE("/:id", resource.DeletePublic)
		public.PUT("/:id", resource.UpdatePublic)
	}

	// 资源实例
	ins := g.Group("/v1/instances")
	{
		ins.POST("", instance.CreateInstance)
		ins.GET("", instance.GetInstances)
		ins.GET("/:id", instance.GetInstanceById)
		ins.DELETE("/:id", instance.DeleteInstance)
		ins.PUT("/:id", instance.UpdateInstance)
		// 批量操作
		ins.POST("/batch", instance.BatchInstances)
		// 处理实例数据
		ins.POST("/handle/meta", instance.HandleInstanceMeta)
		ins.POST("/handle/ip", instance.HandleInstanceIp)
		ins.POST("/handle/proposer", instance.HandleProposer)
		// 基于关联规则
		ins.POST("/handle/relations/:id", instance.HandleInstanceRelations)
		// 基于excel导入
		ins.POST("/upload/relations/:id", instance.UploadInstanceRelations)
		ins.POST("/import/relations", instance.ImportInstanceRelations)
	}
	// 关联资源实例
	g.GET("/v1/relationship/instances", instance.GetRelationshipInstances)
	// 获取用户所能发布的应用列表
	g.GET("/v1/deployment/apps", instance.GetDeploymentAppsByUser)

	// 应用配置
	acm := g.Group("/v1/acms")
	{
		acm.POST("", api.CreateAcm)
		acm.GET("", api.GetAcms)
		acm.GET("/:id", api.GetAcmById)
		acm.DELETE("/:id", api.DeleteAcm)
		acm.PUT("/:id", api.UpdateAcm)
	}

	// 阿里云
	ali := g.Group("/v1/alicloud")
	{
		// 资源模型对应的阿里云资源对象
		ali.GET("/objects", alicloud.GetAlicloudObjects)
		// 区域列表
		ali.GET("/regions", alicloud.GetRegions)
		// API返回信息
		ali.GET("/describes", alicloud.GetAlicloudDescribes)
		// 扫描资源
		ali.GET("/describe/ecs", wsAlicloud.SyncEcs)
		ali.GET("/describe/rds", wsAlicloud.SyncRds)
		ali.GET("/describe/drds", wsAlicloud.SyncDrds)
		ali.GET("/describe/slb", wsAlicloud.SyncSlb)
		ali.GET("/describe/redis", wsAlicloud.SyncRedis)
		ali.GET("/describe/cdn", wsAlicloud.SyncCdn)
		ali.GET("/describe/resourcemanager", wsAlicloud.SyncResourcemanager)
		ali.GET("/describe/eip", wsAlicloud.SyncEip)
		ali.GET("/describe/vpc", wsAlicloud.SyncVpc)
		ali.GET("/describe/nat", wsAlicloud.SyncNat)
		ali.GET("/describe/vswitch", wsAlicloud.SyncVSwitch)
		ali.GET("/describe/oss", wsAlicloud.SyncOss)
	}

	// 华为云
	hw := g.Group("/v1/huaweicloud")
	{
		hw.GET("/list/:object", huaweicloud.List)
		hw.GET("/describes", huaweicloud.Describes)
	}

	// K8S
	k := g.Group("/v1/k8s")
	{
		k.GET("/describes", k8s.GetK8sDescribes)
	}

	// 初始化数据
	g.GET("/v1/import/appinfo", instance.ImportAppinfo)
	g.GET("/v1/import/relation", instance.ImportAppDBRelation)
	g.GET("/v1/import/mysql-appcode", instance.ImportMySQLAppCodeRelation)

	// 资源自动扫描
	sc := g.Group("/v1/scan")
	{
		// 扫描任务
		task := sc.Group("/tasks")
		{
			task.POST("", scan.CreateScanTask)
			task.GET("", scan.GetScanTasks)
			task.GET("/:id", scan.GetScanTaskById)
		}
		// 扫描结果
		sc.GET("/results", scan.GetScanResults)
		// 结果处理
		sc.POST("/handler", scan.HandleResult)
	}

	// 资源字段数据唯一性判断
	g.POST("/v1/validate/unique", instance.ValidateUniqueValue)

	// query
	g.POST("/v1/query", resource.Query)

	// 服务树
	t := g.Group("/v1/tree")
	{
		t.GET("", tree.GetTree)
		// 服务树层级
		level := t.Group("/levels")
		{
			level.POST("", tree.CreateTreeLevel)
			level.GET("", tree.GetTreeLevels)
			level.DELETE("/:id", tree.DeleteTreeLevel)
			level.PUT("/:id", tree.UpdateTreeLevel)
		}
	}

	// 关联关系
	relation := g.Group("/v1/relations")
	{
		relation.POST("/models", model.CreateModelRelation)
		relation.GET("/models/:id", model.GetModelRelationById)
		relation.DELETE("/models/:id", model.DeleteModelRelation)
		relation.PUT("/models/:id", model.UpdateModelRelation)
		relation.PATCH("/models/:id/quality", model.PatchModelRelationQuality)
		relation.PATCH("/models/:id/rules", model.PatchModelRelationRules)
		relation.POST("/instances/:id", instance.CreateInstanceRelation)
		relation.GET("/instances", instance.GetInstancesWithRelation)
		relation.GET("/instances/:id", instance.GetInstancesWithRelationByInstanceId)
		relation.DELETE("/instances/:id", instance.DeleteInstanceRelation)
		relation.PUT("/instances/:id", instance.UpdateInstanceRelation)
	}

	// 拓扑
	topo := g.Group("/v1/topos")
	{
		topo.GET("/models", resource.GetModelTopo)
		topo.GET("/instances/:id", resource.GetTopoByInstanceId)
	}

	// 配置
	config := g.Group("/v1/configs")
	{
		config.POST("", api.CreateConfig)
		config.GET("", api.GetConfigs)
		config.DELETE("/:id", api.DeleteConfig)
		config.PUT("/:id", api.UpdateConfig)
	}

	// 数据字典
	dict := g.Group("/v1/dicts")
	{
		dict.POST("", api.CreateDict)
		dict.GET("", api.GetDicts)
		dict.GET("/:key", api.GetDictByKey)
		dict.DELETE("/:id", api.DeleteDict)
		dict.PUT("/:id", api.UpdateDict)
	}

	// 数据采集
	clt := g.Group("/v1/collect")
	{
		// 用于接口测试
		clt.POST("/task", collect.Task)
		// 手动执行
		clt.POST("/execution", jobCollect.ManualCollect)
		// 采集任务
		task := clt.Group("/tasks")
		{
			task.GET("", collect.GetTasks)
			task.GET("/:id", collect.GetTaskById)
		}
		// 采集策略
		strategy := clt.Group("/strategies")
		{
			// 采集策略来自资源模型配置字段数据来源时，而不是直接创建
			// strategy.POST("", collect.CreateStrategy)
			strategy.GET("", collect.GetStrategies)
			strategy.GET("/:id", collect.GetStrategyById)
			strategy.DELETE("/:id", collect.DeleteStrategy)
			strategy.PUT("/:id", collect.UpdateStrategy)
		}
		// 采集配置
		setting := clt.Group("/settings")
		{
			setting.GET("/:id", collect.GetSettingById)
			setting.PUT("/:id", collect.UpdateSetting)
		}
		// 采集器
		collector := clt.Group("/collectors")
		{
			collector.POST("", collect.CreateCollector)
			collector.GET("", collect.GetCollectors)
			collector.GET("/:id", collect.GetCollectorById)
			collector.DELETE("/:id", collect.DeleteCollector)
			collector.PUT("/:id", collect.UpdateCollector)
		}
		// 采集结果
		clt.GET("/results", collect.GetResults)
		clt.GET("/results/:id", collect.GetResultsByModelId)
		// 数据比对
		// clt.POST("/compares", jobCollect.ManualCompare)
		// 数据调和
		mediate := clt.Group("/mediate")
		{
			mediate.GET("/results", jobCollect.GetResults)
			mediate.GET("/relation/results", jobCollect.GetRelationResults)
			mediate.GET("/stats", jobCollect.StatResultsByType)
			mediate.POST("/instances", jobCollect.MediateInstances)
			mediate.POST("/relations", jobCollect.MediateRelations)
		}
	}

	// 数据质量
	qt := g.Group("/v1/quality")
	{
		qt.GET("/settings/:id", quality.GetSettingById)
		qt.PUT("/settings/:id", quality.UpdateSetting)
		qt.GET("/rules", quality.GetRules)
		qt.GET("/rules/:id", quality.GetRulesByInstanceId)
		qt.GET("/results", quality.GetResults)
	}

	// 费用相关
	bills := g.Group("/v1/bills")
	{
		// 费用树
		btree := bills.Group("/trees")
		{
			btree.POST("", bill.CreateBillTree)
			btree.GET("", bill.GetBillTrees)
			btree.GET("/:id", bill.GetBillTreesByParentId)
			btree.DELETE("/:id", bill.DeleteBillTree)
			btree.PUT("/:id", bill.UpdateBillTree)
		}
		// 数据处理
		handler := bills.Group("/handle")
		{
			handler.POST("/vendors/alicloud", bill.HandleAlicloudBill)
			handler.POST("/vendors/huaweicloud", bill.HandleHuaweiCloudBill)
			handler.POST("/instances", bill.HandleBillInstances)
			handler.POST("/units", bill.HandleBillUnits)
		}
		// 费用管理
		bills.POST("/product", bill.CreateBillProduct)
		// 计费规则
		rules := bills.Group("/rules")
		{
			rules.POST("", bill.CreateBillRule)
			rules.GET("", bill.GetBillRules)
			rules.GET("/:id", bill.GetBillRuleById)
			rules.DELETE("/:id", bill.DeleteBillRule)
			rules.PUT("/:id", bill.UpdateBillRule)
		}
		// 费用统计
		bills.GET("/stats", bill.StatBillOfObject)
	}

	// 定时任务状态
	g.GET("/v1/jobrunner", jobrunner.JobStatus)

	// 资源账户
	account := g.Group("/v1/accounts")
	{
		account.POST("", api.CreateAccount)
		account.GET("", api.GetAccounts)
		account.GET("/:id", api.GetAccountById)
		account.DELETE("/:id", api.DeleteAccount)
		account.PUT("/:id", api.UpdateAccount)
	}

	// 前端编译参数
	wb := g.Group("/v1/webbuilds")
	{
		wb.POST("", api.CreateWebBuild)
		wb.GET("", api.GetWebBuilds)
		wb.DELETE("/:id", api.DeleteWebBuild)
		wb.PUT("/:id", api.UpdateWebBuild)
	}

	// 校验规则
	validator := g.Group("/v1/validators")
	{
		validator.POST("", api.CreateValidator)
		validator.GET("", api.GetValidators)
		validator.DELETE("/:id", api.DeleteValidator)
		validator.PUT("/:id", api.UpdateValidator)
	}

	// 网络网段和IP管理
	n := g.Group("/v1/net")
	{
		// 网段管理
		cidr := n.Group("/cidrs")
		{
			cidr.POST("", net.CreateNetCidr)
			cidr.GET("", net.GetNetCidrs)
			cidr.DELETE("/:id", net.DeleteNetCidr)
			cidr.PUT("/:id", net.UpdateNetCidr)
		}
		// 子网管理
		subnet := n.Group("/subnets")
		{
			subnet.POST("", net.CreateNetSubnet)
			subnet.GET("/:id", net.GetNetSubnetById)
			subnet.DELETE("/:id", net.DeleteNetSubnet)
			subnet.PUT("/:id", net.UpdateNetSubnet)
		}
		// IP管理
		ip := n.Group("/ips")
		{
			ip.POST("/state", net.HandleIpState)
			ip.POST("/usage", net.HandleIpUsage)
			ip.GET("", net.GetNetIps)
			ip.GET("/:id", net.GetNetIpById)
			ip.DELETE("/:id", net.DeleteNetIp)
			ip.PUT("/:id", net.UpdateNetIp)
		}
	}

	// Ansible
	ansi := g.Group("/v1/ansible")
	{
		ansi.GET("/facts/describes", ansible.GetFactsDescribes)
	}

	// Vault
	vt := g.Group("/v1/vault")
	{
		sys := vt.Group("/sys")
		{
			sys.POST("/mount/engines", vault.MountEngine)
			sys.POST("/revoke/leases", vault.RevokeLease)
			sys.POST("/policies", vault.CreateVaultPolicy)
			sys.GET("/policies", vault.GetVaultPolicies)
			sys.DELETE("/policies/:id", vault.DeleteVaultPolicy)
			sys.GET("/auths", vault.ListAuth)
		}
		token := vt.Group("/token")
		{
			token.POST("", vault.CreateToken)
			token.GET("/accessors", vault.GetTokenAccessors)
		}
		kv := vt.Group("/kv")
		{
			kv.POST("", vault.CreateKV)
			kv.GET("", vault.GetKV)
			kv.GET("/list", vault.ListKVs)
		}
		// 密码箱
		personal := vt.Group("/personal")
		{
			personal.POST("/secrets", vault.CreateVaultPersonalSecret)
			personal.GET("/secrets", vault.GetVaultPersonalSecrets)
			personal.GET("/secrets/:id", vault.GetVaultPersonalSecretById)
			personal.PUT("/secrets/:id", vault.UpdateVaultPersonalSecret)
			personal.DELETE("/secrets/:id", vault.DeleteVaultPersonalSecret)
		}
		// 项目方账号
		customer := vt.Group("/customer")
		{
			// 账号
			customer.POST("/accounts", vault.CreateVaultCustomerAccount)
			customer.GET("/accounts", vault.GetVaultCustomerAccounts)
			customer.GET("/accounts/:id", vault.GetVaultCustomerAccountById)
			customer.PUT("/accounts/:id", vault.UpdateVaultCustomerAccount)
			customer.PATCH("/accounts/:id/admin", vault.TransferVaultCustomerAccountAdmin)
			customer.DELETE("/accounts/:id", vault.DeleteVaultCustomerAccount)
			// Token
			customer.POST("/tokens", vault.CreateVaultCustomerToken)
			customer.GET("/tokens", vault.GetVaultCustomerTokens)
		}
		db := vt.Group("/database")
		{
			db.POST("/connections", vault.CreateVaultDatabaseConnection)
			db.POST("/connections/test", vault.TestConnect)
			db.POST("/roles", vault.CreateVaultDatabaseRole)
			db.POST("/credentials", vault.GenerateVaultDatabaseCredential)
			db.GET("/connections", vault.GetVaultDatabaseConnections)
			db.GET("/roles", vault.GetVaultDatabaseRoles)
		}
	}

	// 排序
	sort := g.Group("/v1/sort")
	{
		sort.POST("/models", model.UpdateModelSort)
	}

	// ChatOps
	chat := g.Group("/v1/chatops")
	{
		chat.POST("/search", chatops.Search)
	}

	// 操作记录
	history := g.Group("/v1/histories")
	{
		history.GET("", api.GetHistories)
		history.GET("/:object/:id", api.GetHistoriesByObject)
	}

	// 统计类
	stat := g.Group("/v1/stats")
	{
		stat.GET("/kind", stats.Kind)
		stat.GET("/instance", stats.Instance)
		stat.GET("/quality/trend", stats.StatQualityTrend)
		stat.GET("/quality/count", stats.StatQualityCount)
		stat.GET("/utilization", stats.ResourceUtilization)
		stat.GET("/model/instance", stats.GetInstanceCountByModel)
		stat.GET("/relation/instances", stats.CountRelationInstances)
	}

	// bigScreen
	screen := g.Group("/v1/bigscreens")
	{
		screen.GET("/instances/count", bigscreen.GetInstanceCount)
		screen.GET("/instances/count/by/class", bigscreen.GetInstanceCountByClass)
		screen.GET("/instances/count/by/model", bigscreen.GetInstanceCountByModel)
		screen.GET("/collectors/count", bigscreen.GetCollectorCount)
		screen.GET("/collectors/coverage", bigscreen.GetCollectorCoverage)
		screen.GET("/instances/count/by/change", bigscreen.CountOfInstanceChange)
		screen.GET("/servers/count/by/env", bigscreen.CountServerOfEnv)
		screen.GET("/appinfos/count", bigscreen.CountAppInfo)
		screen.GET("/appclusters/count", bigscreen.CountAppCluster)
		screen.GET("/topn/orgserver", bigscreen.TopNofOrgServer)
		screen.GET("/topn/orgapp", bigscreen.TopNofOrgApp)
		screen.GET("/model/related/count", bigscreen.CountOfModelRelated)
		screen.GET("/model/related/rate", bigscreen.RateOfModelRelated)
		screen.GET("/model/relations/topo", resource.GetModelTopo)
	}

	// 同步应用和主机信息至jumpserver
	jms := g.Group("/v1/jms")
	{
		jms.POST("/init", jumpserver.Init)
		jms.POST("/sync", jumpserver.Sync)
	}

	// OpenAPI v1
	// g.GET("/v1/openapi/instances/:id", openapi.GetInstanceById)
	// g.GET("/v1/openapi/instances", openapi.GetInstanceWithSearch)

	// OpenAPI v2
	oapi := g.Group("/v1/openapi")
	{
		oapi.GET("/instances/:id", openapi.GetInstanceOne)
		oapi.GET("/instances", openapi.GetInstanceList)
		// 获取app_code对应的应用名称
		oapi.GET("/appname", openapi.GetAppNameByAppCode)
		// 通过应用仓库地址repository获取应用信息
		oapi.GET("/repository/appinfo", openapi.GetAppInfoByRepository)
		// 获取用户所能发布的应用列表
		oapi.GET("/deploy/apps", openapi.GetDeployAppsByUser)
		// 获取数据字典
		oapi.GET("/dicts/:key", openapi.GetDictByKey)
		// 获取数据字典
		oapi.GET("/webbuild", openapi.GetWebBuild)
		// 钉钉相关
		ding := oapi.Group("/dingtalk")
		{
			// 获取用户的钉钉UserID
			ding.GET("/userids", openapi.GetExecuteDingtalkUserIds)
		}
	}

	// Tools
	// 导入模型配置
	g.POST("/v1/tools/importModels", api.ImportModels)
	// 导入虚拟机关联关系
	g.GET("/v1/tools/loadVmRelations", tools.LoadVmRelations)

	// Health check handler.
	g.GET("/health", healthCheck)

	return g
}

// healthCheck shows `OK` as the ping-pong result.
func healthCheck(c *gin.Context) {
	c.String(http.StatusOK, "OK")
}
