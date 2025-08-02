package alicloud

import (
	cdn20180510 "github.com/alibabacloud-go/cdn-20180510/client"
	openapi "github.com/alibabacloud-go/darabonba-openapi/client"
	drds20190123 "github.com/alibabacloud-go/drds-20190123/client"
	ecs20140526 "github.com/alibabacloud-go/ecs-20140526/client"
	hbase20190101 "github.com/alibabacloud-go/hbase-20190101/client"
	redis20150101 "github.com/alibabacloud-go/r-kvstore-20150101/client"
	rds20140815 "github.com/alibabacloud-go/rds-20140815/client"
	resourcemanager20200331 "github.com/alibabacloud-go/resourcemanager-20200331/client"
	slb20140515 "github.com/alibabacloud-go/slb-20140515/client"
	"github.com/alibabacloud-go/tea/tea"
	vpc20160428 "github.com/alibabacloud-go/vpc-20160428/client"
	"github.com/aliyun/aliyun-oss-go-sdk/oss"
)

/**
 * 使用AK&SK初始化账号Client
 * @param accessKeyId
 * @param accessKeySecret
 * @return Client
 * @throws Exception
 */
func NewCdnClient(accessKeyId *string, accessKeySecret *string) (client *cdn20180510.Client, err error) {
	config := &openapi.Config{
		// 您的AccessKey ID
		AccessKeyId: accessKeyId,
		// 您的AccessKey Secret
		AccessKeySecret: accessKeySecret,
	}
	// 访问的域名
	config.Endpoint = tea.String("cdn.aliyuncs.com")
	client = &cdn20180510.Client{}
	client, err = cdn20180510.NewClient(config)
	return
}

func NewDrdsClient(accessKeyId *string, accessKeySecret *string) (client *drds20190123.Client, err error) {
	config := &openapi.Config{
		AccessKeyId:     accessKeyId,
		AccessKeySecret: accessKeySecret,
	}
	// 访问的域名
	config.Endpoint = tea.String("drds.cn-hangzhou.aliyuncs.com")
	client = &drds20190123.Client{}
	client, err = drds20190123.NewClient(config)
	return
}

func NewEcsClient(accessKeyId *string, accessKeySecret *string) (client *ecs20140526.Client, err error) {
	config := &openapi.Config{
		// 您的AccessKey ID
		AccessKeyId: accessKeyId,
		// 您的AccessKey Secret
		AccessKeySecret: accessKeySecret,
	}
	// 访问的域名
	config.Endpoint = tea.String("ecs-cn-hangzhou.aliyuncs.com")
	client = &ecs20140526.Client{}
	client, err = ecs20140526.NewClient(config)
	return
}

func NewHbaseClient(accessKeyId *string, accessKeySecret *string) (client *hbase20190101.Client, err error) {
	config := &openapi.Config{
		// 您的AccessKey ID
		AccessKeyId: accessKeyId,
		// 您的AccessKey Secret
		AccessKeySecret: accessKeySecret,
	}
	// 访问的域名
	config.Endpoint = tea.String("hbase.aliyuncs.com")
	client = &hbase20190101.Client{}
	client, err = hbase20190101.NewClient(config)
	return
}

func NewRdsClient(accessKeyId *string, accessKeySecret *string) (client *rds20140815.Client, err error) {
	config := &openapi.Config{
		// 您的AccessKey ID
		AccessKeyId: accessKeyId,
		// 您的AccessKey Secret
		AccessKeySecret: accessKeySecret,
	}
	// 访问的域名
	config.Endpoint = tea.String("rds.aliyuncs.com")
	client = &rds20140815.Client{}
	client, err = rds20140815.NewClient(config)
	return
}

func NewRedisClient(accessKeyId *string, accessKeySecret *string) (client *redis20150101.Client, err error) {
	config := &openapi.Config{
		// 您的AccessKey ID
		AccessKeyId: accessKeyId,
		// 您的AccessKey Secret
		AccessKeySecret: accessKeySecret,
	}
	// 访问的域名
	config.Endpoint = tea.String("r-kvstore.aliyuncs.com")
	client = &redis20150101.Client{}
	client, err = redis20150101.NewClient(config)
	return
}

func NewResourcemanagerClient(accessKeyId *string, accessKeySecret *string) (client *resourcemanager20200331.Client, err error) {
	config := &openapi.Config{
		// 您的AccessKey ID
		AccessKeyId: accessKeyId,
		// 您的AccessKey Secret
		AccessKeySecret: accessKeySecret,
	}
	// 访问的域名
	config.Endpoint = tea.String("resourcemanager.aliyuncs.com")
	client = &resourcemanager20200331.Client{}
	client, err = resourcemanager20200331.NewClient(config)
	return
}

func NewSlbClient(accessKeyId *string, accessKeySecret *string) (client *slb20140515.Client, err error) {
	config := &openapi.Config{
		// 您的AccessKey ID
		AccessKeyId: accessKeyId,
		// 您的AccessKey Secret
		AccessKeySecret: accessKeySecret,
	}
	// 访问的域名
	config.Endpoint = tea.String("slb.aliyuncs.com")
	client = &slb20140515.Client{}
	client, err = slb20140515.NewClient(config)
	return
}

func NewVpcClient(accessKeyId *string, accessKeySecret *string) (client *vpc20160428.Client, err error) {
	config := &openapi.Config{
		// 您的AccessKey ID
		AccessKeyId: accessKeyId,
		// 您的AccessKey Secret
		AccessKeySecret: accessKeySecret,
	}
	// 访问的域名
	config.Endpoint = tea.String("vpc.aliyuncs.com")
	client = &vpc20160428.Client{}
	client, err = vpc20160428.NewClient(config)
	return
}

func NewEipClient(accessKeyId *string, accessKeySecret *string) (client *vpc20160428.Client, err error) {
	config := &openapi.Config{
		// 您的AccessKey ID
		AccessKeyId: accessKeyId,
		// 您的AccessKey Secret
		AccessKeySecret: accessKeySecret,
	}
	// 访问的域名
	config.Endpoint = tea.String("vpc.aliyuncs.com")
	client = &vpc20160428.Client{}
	client, err = vpc20160428.NewClient(config)
	return
}

func NewNatClient(accessKeyId *string, accessKeySecret *string) (client *vpc20160428.Client, err error) {
	config := &openapi.Config{
		// 您的AccessKey ID
		AccessKeyId: accessKeyId,
		// 您的AccessKey Secret
		AccessKeySecret: accessKeySecret,
	}
	// 访问的域名
	config.Endpoint = tea.String("vpc.aliyuncs.com")
	client = &vpc20160428.Client{}
	client, err = vpc20160428.NewClient(config)
	return
}

func NewVSwitchClient(accessKeyId *string, accessKeySecret *string) (client *vpc20160428.Client, err error) {
	config := &openapi.Config{
		// 您的AccessKey ID
		AccessKeyId: accessKeyId,
		// 您的AccessKey Secret
		AccessKeySecret: accessKeySecret,
	}
	// 访问的域名
	config.Endpoint = tea.String("vpc.aliyuncs.com")
	client = &vpc20160428.Client{}
	client, err = vpc20160428.NewClient(config)
	return
}

func NewOssClient(accessKeyId *string, accessKeySecret *string) (client *oss.Client, err error) {
	// 访问的域名
	endpoint := "oss-cn-hangzhou.aliyuncs.com"
	client, err = oss.New(endpoint, tea.StringValue(accessKeyId), tea.StringValue(accessKeySecret))
	return
}
