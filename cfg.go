package main

import "github.com/codegangsta/cli"

var serverFlags = []cli.Flag{
	// Common flags.
	cli.StringFlag{
		EnvVar: "CMS_URL",
		Name:   "cms-url",
		Usage:  "the url of the service.",
		Value:  "http://127.0.0.1:8886",
	},
	cli.StringFlag{
		EnvVar: "MICROSERVICE_NAME",
		Name:   "name",
		Usage:  "the name of the service, exposed for service discovery.",
		Value:  "CMDB",
	},
	cli.StringFlag{
		EnvVar: "MICROSERVICE_URL",
		Name:   "url",
		Usage:  "the url of the service.",
		Value:  "http://127.0.0.1:8888",
	},
	cli.StringFlag{
		EnvVar: "MICROSERVICE_ADDR",
		Name:   "addr",
		Usage:  "the address of the service (with the port).",
		Value:  ":8888",
	},
	cli.IntFlag{
		EnvVar: "MICROSERVICE_PORT",
		Name:   "port",
		Usage:  "the port of the service.",
		Value:  8888,
	},
	cli.StringFlag{
		EnvVar: "MICROSERVICE_USAGE",
		Name:   "usage",
		Usage:  "the usage of the service, exposed for service discovery.",
		Value:  "Operations about the users.",
	},
	cli.StringFlag{
		EnvVar: "MICROSERVICE_JWT_SECRET",
		Name:   "jwt-secret",
		Usage:  "the secert used to encode the json web token.",
		Value:  "4Rtg8BPKwixXy2ktDPxoMMAhRzmo9mmuZjvKONGPZZQSaJWNLijxR42qRgq0iBb5",
	},
	cli.IntFlag{
		EnvVar: "MICROSERVICE_MAX_PING_COUNT",
		Name:   "max-ping-count",
		Usage:  "the amount to ping the server before we give up.",
		Value:  3,
	},
	cli.StringFlag{
		EnvVar: "MICROSERVICE_LOG_LEVEL",
		Name:   "log-level",
		Usage:  "the log level mode.",
		Value:  "DEBUG",
	},
	cli.StringFlag{
		EnvVar: "MICROSERVICE_LANGUAGE",
		Name:   "language",
		Usage:  "the default language.",
		Value:  "zh-CN",
	},
	cli.Float64Flag{
		EnvVar: "MICROSERVICE_RATE_LIMIT",
		Name:   "rate-limit",
		Usage:  "the default rate limit.",
		Value:  0.01,
	},

	// TLS flags.
	cli.StringFlag{
		EnvVar: "MICROSERVICE_TLS_CRT",
		Name:   "tls-crt",
		Usage:  "the tls crt.",
		Value:  "./certificate/server.crt",
	},
	cli.StringFlag{
		EnvVar: "MICROSERVICE_TLS_KEY",
		Name:   "tls-key",
		Usage:  "the tls key.",
		Value:  "./certificate/server.key",
	},

	// Database flags.
	cli.StringFlag{
		EnvVar: "MICROSERVICE_DATABASE_DRIVER",
		Name:   "database-driver",
		Usage:  "the driver of the database.",
		Value:  "postgres",
	},
	cli.StringFlag{
		EnvVar: "MICROSERVICE_DATABASE_NAME",
		Name:   "database-name",
		Usage:  "the name of the database.",
		Value:  "cmdb",
	},
	cli.StringFlag{
		EnvVar: "MICROSERVICE_DATABASE_HOST",
		Name:   "database-host",
		Usage:  "the host of the database.",
		Value:  "127.0.0.1",
	},
	cli.StringFlag{
		EnvVar: "MICROSERVICE_DATABASE_PORT",
		Name:   "database-port",
		Usage:  "the port of the database.",
		Value:  "5432",
	},
	cli.StringFlag{
		EnvVar: "MICROSERVICE_DATABASE_USER",
		Name:   "database-user",
		Usage:  "the user of the database.",
		Value:  "cmdb",
	},
	cli.StringFlag{
		EnvVar: "MICROSERVICE_DATABASE_PASSWORD",
		Name:   "database-password",
		Usage:  "the password of the database.",
		Value:  "cLaj8dEq9cyB",
	},
	cli.StringFlag{
		EnvVar: "MICROSERVICE_DATABASE_CHARSET",
		Name:   "database-charset",
		Usage:  "the charset of the database.",
		Value:  "utf8",
	},
	cli.StringFlag{
		EnvVar: "MICROSERVICE_DATABASE_LOC",
		Name:   "database-loc",
		Usage:  "the timezone of the database.",
		Value:  "Local",
	},
	cli.StringFlag{
		EnvVar: "MICROSERVICE_DATABASE_SSLMODE",
		Name:   "database-sslmode",
		Usage:  "the sslmode of the database.",
		Value:  "disable",
	},
	cli.BoolFlag{
		EnvVar: "MICROSERVICE_DATABASE_PARSE_TIME",
		Name:   "database-parse_time",
		Usage:  "parse the time.",
	},
	cli.IntFlag{
		EnvVar: "MICROSERVICE_PAGINATION_PAGE",
		Name:   "pagination_page",
		Usage:  "the default page of api query from database.",
		Value:  1,
	},
	cli.IntFlag{
		EnvVar: "MICROSERVICE_PAGINATION_SIZE",
		Name:   "pagination_size",
		Usage:  "the default page size of api query from database.",
		Value:  10,
	},
	// EHR flags.
	cli.StringFlag{
		EnvVar: "MICROSERVICE_EHR_API_TOKEN",
		Name:   "ehr-api-token",
		Usage:  "the ehr api token",
		Value:  "http://10.65.3.157/KayangWebAPIs/KayangWebApi/Data/StartSession",
	},
	cli.StringFlag{
		EnvVar: "MICROSERVICE_EHR_ACC",
		Name:   "ehr-acc",
		Usage:  "the ehr api acc.",
		Value:  "userA",
	},
	cli.StringFlag{
		EnvVar: "MICROSERVICE_EHR_PWD",
		Name:   "ehr-pwd",
		Usage:  "the ehr api pwd",
		Value:  "v6vFpW2xeh4QDs5XYsvIHw==",
	},
	cli.StringFlag{
		EnvVar: "MICROSERVICE_EHR_API_DATA",
		Name:   "ehr-api-data",
		Usage:  "the ehr api data",
		Value:  "http://10.65.3.157/KayangWebAPIs/KayangWebApi/Data/GetData",
	},
	cli.StringFlag{
		EnvVar: "MICROSERVICE_EHR_API_DATA_USER",
		Name:   "ehr-api-data-user",
		Usage:  "the ehr api data user",
		Value:  "33",
	},
	cli.StringFlag{
		EnvVar: "MICROSERVICE_EHR_API_DATA_DEP",
		Name:   "ehr-api-data-dep",
		Usage:  "the ehr api data department",
		Value:  "32",
	},

	//用户中心 flags. employee-center

	cli.StringFlag{
		EnvVar: "MICROSERVICE_EMPLOYEECENTER_API_SERVICEURL",
		Name:   "employeecenter-api-SERVICEURL",
		Usage:  "the employeecenter api serviceurl",
		Value:  "http://employee-center.dc.servyou-it.com/employee-center/",
	},
	cli.StringFlag{
		EnvVar: "MICROSERVICE_EMPLOYEECENTER_API_GATEWAY",
		Name:   "employeecenter-api-gateway",
		Usage:  "the employeecenter api gateway",
		Value:  "http://cmdb.dc.servyou-it.com/devops-sign-gateway/api/call",
	},
	cli.StringFlag{
		EnvVar: "MICROSERVICE_EMPLOYEECENTER_API_TOKEN",
		Name:   "employeecenter-api-token",
		Usage:  "the employeecenter api token",
		Value:  "LCJwcmVmZXJlbmNlIjoxNTk4OTUyOTU4NTMwfQp7ImFnZ3MiOnt9",
	},
	// Prometheus flags.
	cli.StringFlag{
		EnvVar: "MICROSERVICE_PROMETHEUS_NAMESPACE",
		Name:   "prometheus-namespace",
		Usage:  "the prometheus namespace.",
		Value:  "service",
	},
	cli.StringFlag{
		EnvVar: "MICROSERVICE_PROMETHEUS_SUBSYSTEM",
		Name:   "prometheus-subsystem",
		Usage:  "the subsystem of the promethues.",
		Value:  "user",
	},

	// Consul flags.
	cli.StringFlag{
		EnvVar: "MICROSERVICE_CONSUL_CHECK_INTERVAL",
		Name:   "consul-check_interval",
		Usage:  "the interval of consul health check.",
		Value:  "30s",
	},
	cli.StringFlag{
		EnvVar: "MICROSERVICE_CONSUL_CHECK_TIMEOUT",
		Name:   "consul-check_timeout",
		Usage:  "the timeout of consul health check.",
		Value:  "1s",
	},
	cli.StringSliceFlag{
		EnvVar: "MICROSERVICE_CONSUL_TAGS",
		Name:   "consul-tags",
		Usage:  "the service tags for consul.",
		Value: &cli.StringSlice{
			"user",
			"micro",
		},
	},
	//nsq
	cli.StringFlag{
		EnvVar: "MICROSERVICE_NSQ_HOST",
		Name:   "nsq-host",
		Usage:  "nsq-host",
		Value:  "127.0.0.1:4150",
	},
	//登录验证方式，目前支持ldap和employee-center（税友员工账户中心）
	cli.StringFlag{
		EnvVar: "MICROSERVICE_LOGIN_AUTH_TYPE",
		Name:   "login-auth-type",
		Usage:  "login-auth-type",
		Value:  "employee-center", //目前支持ldap和employee-center
	},
	//签名网关
	cli.StringFlag{
		EnvVar: "MICROSERVICE_SIGN_GATEWAY",
		Name:   "devops-sign-gateway",
		Usage:  "devops-sign-gateway",
		Value:  "http://cmdb.dc.servyou-it.com/devops-sign-gateway",
	},
	//员工账户中心
	cli.StringFlag{
		EnvVar: "MICROSERVICE_EMPLOYEE_CENTER",
		Name:   "employee-center",
		Usage:  "employee-center",
		Value:  "http://employee-center.dc.servyou-it.com/employee-center",
	},
	//部署环境：prod、uat、dev、test、local
	cli.StringFlag{
		EnvVar: "MICROSERVICE_DEPLOY_ENV",
		Name:   "env",
		Usage:  "env",
		Value:  "prod",
	},
}
