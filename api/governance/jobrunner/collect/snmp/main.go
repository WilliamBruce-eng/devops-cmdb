package snmp

import (
	"strings"
	"time"

	"cmdb/api/governance/jobrunner/collect/config"

	"github.com/gosnmp/gosnmp"
)

func InitSnmpPoller(targetIP string, port int, community string) gosnmp.GoSNMP {
	g := gosnmp.GoSNMP{}
	g.Target = targetIP
	g.Port = uint16(port)
	g.Community = community
	g.Version = gosnmp.Version2c
	g.Transport = "udp"
	g.Timeout = 2 * time.Second
	g.Retries = 3
	g.MaxOids = gosnmp.MaxOids

	return g
}

// 数据采集
func Collect(cfg *config.Collector, ip string, port int, account config.Account,
	kv map[string]config.FieldConfig, dm map[string]interface{}) (map[string]interface{}, error) {
	g := InitSnmpPoller(ip, port, account.Community)
	g.Connect()
	defer g.Conn.Close()

	// 删除前后空格
	content := strings.Trim(cfg.Config.Content, " ")
	oids := strings.Split(content, ",")
	result, err := g.Get(oids) // Get() accepts up to g.MAX_OIDS
	if err != nil {
		return nil, err
	}

	var data = make(map[string]interface{})
	for _, variable := range result.Variables {
		switch variable.Type {
		case gosnmp.OctetString:
			data[variable.Name] = string(variable.Value.([]byte))
		default:
			data[variable.Name] = gosnmp.ToBigInt(variable.Value)
		}
	}

	var rs = make(map[string]interface{})
	// 当kv不为nil时，替换key
	if kv == nil {
		rs = data
	} else {
		for k, v := range kv {
			// 默认值赋值
			for defK, defV := range dm {
				if k == defK {
					rs[k] = defV
				}
			}
			// 采集值处理
			config.ValueFormatter(data, k, v, rs)
		}
	}

	return rs, nil
}
