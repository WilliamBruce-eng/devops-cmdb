package ansible

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os/exec"
	"regexp"
	"strings"

	"Micro/plugin/logger"
	"cmdb/api/governance/jobrunner/collect/config"

	"github.com/gin-gonic/gin"
)

// 字段集
type field struct {
	Value string      `json:"value"`
	Label interface{} `json:"label"`
}

func GetFactsDescribes(c *gin.Context) {
	var describe struct {
		Fields interface{} `json:"fields"`
		Values interface{} `json:"values"`
	}
	describe.Fields = getFactsFields()
	describe.Values = getFactsValues()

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

func getFactsFields() (fl []*field) {
	fl = append(fl, &field{Value: "Category", Label: "Category"})
	fl = append(fl, &field{Value: "LockReason", Label: "LockReason"})
	fl = append(fl, &field{Value: "InsId", Label: "InsId"})

	return
}

func getFactsValues() (vl map[string]interface{}) {
	vl = map[string]interface{}{
		"ansible_default_ipv4": map[string]interface{}{ // 默认网关的网卡配置信息
			"address":    "10.65.4.71",        // IP地址
			"alias":      "eth0",              // 网卡别名
			"broadcast":  "10.65.4.255",       // 广播地址
			"gateway":    "10.65.4.1",         // 网关地址
			"interface":  "eth0",              // 网卡名称
			"macaddress": "00:1a:4a:25:01:53", // MAC地址
			"mtu":        1500,                // MTU
			"netmask":    "255.255.255.0",     // 子网掩码
			"network":    "10.65.4.0",         // 网路地址
			"type":       "ether",             // 以太网类型
		},
		"ansible_distribution":               "CentOS",                // 发行版本
		"ansible_distribution_major_version": "7",                     // 操作系统主版本号
		"ansible_distribution_version":       "7",                     // 完整版本号
		"ansible_kernel":                     "3.10.0-514.el7.x86_64", // 内核版本
		"ansible_os_family":                  "RedHat",                // 家族系列
		"ansible_system":                     "Linux",                 // 操作系统
		"ansible_product_name":               "oVirt Node",            // 系统产品名称（厂商）
		"ansible_product_version":            "7-5.1804.el7.centos",   // 系统产品版本
		"ansible_memtotal_mb":                3789,                    // 总物理内存
		"ansible_memfree_mb":                 986,                     // 空闲内存
		"ansible_swaptotal_mb":               0,                       // SWAP总大小
		"ansible_mounts": []map[string]interface{}{ // 所有挂载点
			{
				"block_available": 15281,
				"block_size":      4096,
				"block_total":     50345,
				"block_used":      35064,
				"device":          "/dev/vda1",
				"fstype":          "xfs",
				"inode_available": 102068,
				"inode_total":     102400,
				"inode_used":      332,
				"mount":           "/boot",
				"options":         "rw,relatime,attr2,inode64,noquota",
				"size_available":  62590976,
				"size_total":      206213120,
				"uuid":            "8be2631e-cde1-41a6-930a-7158589105cb",
			},
			{
				"block_available": 38126513,
				"block_size":      4096,
				"block_total":     39262976,
				"block_used":      1136463,
				"device":          "/dev/mapper/vg00-lvroot",
				"fstype":          "xfs",
				"inode_available": 78468246,
				"inode_total":     78538752,
				"inode_used":      70506,
				"mount":           "/",
				"options":         "rw,relatime,attr2,inode64,noquota",
				"size_available":  156166197248,
				"size_total":      160821149696,
				"uuid":            "8731d154-cf08-4c8f-8cf7-eab36f16d4a7",
			},
		},
		"ansible_processor_cores": 1, // CPU核心数量
		"ansible_processor_vcpus": 2, // CPU逻辑核心数量
		"ansible_processor": []string{ // CPU信息
			"0",
			"GenuineIntel",
			"Intel Core Processor (Broadwell, no TSX)",
			"1",
			"GenuineIntel",
			"Intel Core Processor (Broadwell, no TSX)",
		},
		"ansible_machine":        "x86_64",                    // 主机类型
		"ansible_hostname":       "hz-yf-yqxkmanager-65-4-71", // 主机名
		"ansible_pkg_mgr":        "yum",                       // 软件包管理方式
		"ansible_uptime_seconds": 190543,                      // 开机持续时间(秒)
		"ansible_dns": map[string]interface{}{ // 主机DNS配置
			"nameservers": []string{ // DNS解析服务器
				"10.64.88.188",
				"10.64.88.189",
			},
		},
	}

	return
}

// 数据采集
func Collect(cfg *config.Collector, args string, ip string, port int, account config.Account,
	kv map[string]config.FieldConfig, dm map[string]interface{}) (rs interface{}, err error) {
	var (
		cmd  *exec.Cmd
		outb bytes.Buffer
	)

	inventory := fmt.Sprintf("--inventory=%s,", ip)
	extraPort := fmt.Sprintf("ansible_ssh_port=%d", port)
	sshUser := fmt.Sprintf("ansible_ssh_user=%s", account.Username)
	sshPass := fmt.Sprintf("ansible_ssh_pass=%s", account.Password)
	privateKey := fmt.Sprintf("ansible_ssh_private_key_file=%s", account.PrivateKeyFile)

	switch cfg.Way {
	case "facts":
		if port == 5985 {
			// windows
			cmd = exec.Command("ansible", "all", inventory, "-m", "setup", "-e", sshUser, "-e", extraPort,
				"-e", sshPass, "-e", "ansible_connection=winrm", "-e", "ansible_winrm_transport=ntlm",
				"-e", "ansible_winrm_server_cert_validation=ignore")
		} else {
			cmd = exec.Command("ansible", "all", inventory, "-m", "setup", "-e", sshUser, "-e", extraPort,
				"-e", privateKey, "--become-method=sudo")
		}
	case "command":
		cmd = exec.Command("ansible", "all", inventory, "-m", "raw", "-a", cfg.Config.Content, "-e", sshUser,
			"-e", extraPort, "-e", privateKey, "--become-method=sudo")
	case "script":
		cmd = exec.Command("ansible", "all", inventory, "-m", "script", "-a", cfg.ScriptFile+" "+args, "-e", sshUser,
			"-e", extraPort, "-e", privateKey, "--become-method=sudo")
	case "winrm":
		cmd = exec.Command("ansible", "all", inventory, "-m", "win_shell", "-a", cfg.Config.Content, "-e", sshUser,
			"-e", sshPass, "-e", extraPort, "-e", "ansible_connection=winrm", "-e", "ansible_winrm_transport=ntlm",
			"-e", "ansible_winrm_server_cert_validation=ignore")
	default:
		err = errors.New("采集方式只能是facts、command、script和winrm，当前采集方式：" + cfg.Way)
		return nil, err
	}

	cmd.Stdout = &outb
	err = cmd.Run()
	out := outb.String()
	if err != nil {
		var e struct {
			Changed bool   `json:"changed"`
			Msg     string `json:"msg"`
			Stdout  string `json:"stdout"`
		}
		ss := strings.Split(out, "=> ")
		if len(ss) != 2 {
			return nil, errors.New("输出格式错误：" + out)
		}
		if err := json.Unmarshal([]byte(ss[1]), &e); err != nil {
			return nil, err
		}
		var message string
		if e.Changed {
			message = e.Stdout
		} else {
			message = e.Msg
		}
		logger.Error(fmt.Sprintf("cmd: %v", cmd))
		return nil, errors.New(fmt.Sprintf("实例IP(%s):端口(%d)采集失败：%s", ip, port, message))
	}

	switch cfg.Way {
	case "facts":
		var fs struct {
			AnsibleFacts map[string]interface{} `json:"ansible_facts"`
		}
		ss := strings.Split(out, "=> ")
		if len(ss) != 2 {
			return nil, errors.New("输出格式错误：" + out)
		}
		if err := json.Unmarshal([]byte(ss[1]), &fs); err != nil {
			return nil, err
		}
		rs = (Map{Object: fs.AnsibleFacts, KV: kv, Default: dm}).Filter()

	case "command":
		ss := strings.Split(out, ">>")
		if len(ss) != 2 {
			return nil, errors.New("输出格式错误：" + out)
		}
		s := strings.Split(ss[1], "Shared conn")[0]
		rs, err = handleOutput(cfg, s, kv, dm)

	case "script":
		var data struct {
			Stdout string `json:"stdout"`
		}
		ss := strings.Split(out, "=> ")
		if len(ss) != 2 {
			return nil, errors.New("输出格式错误：" + out)
		}
		json.Unmarshal([]byte(ss[1]), &data)
		rs, err = handleOutput(cfg, data.Stdout, kv, dm)

	case "winrm":
		ss := strings.Split(out, ">>")
		if len(ss) != 2 {
			return nil, errors.New("输出格式错误：" + out)
		}
		rs = (TabString{Type: cfg.Output.Type, Text: ss[1], KV: kv, Default: dm}).Filter()
	}

	return
}

type Output struct {
	Type       string // 输出格式类型：object、array、text
	Delimiter1 string // 键值分隔符
	Delimiter2 string // 键值对分隔符
}

// 命令行和脚本输出处理
func handleOutput(cfg *config.Collector, stdout string, kv map[string]config.FieldConfig, dm map[string]interface{}) (rs interface{}, err error) {
	switch cfg.Output.Type {
	case "object":
		var obj map[string]interface{}
		if err := json.Unmarshal([]byte(stdout), &obj); err != nil {
			return rs, errors.New(fmt.Sprintf("JSON解析出错：%s。原格式为：%v", err.Error(), stdout))
		}
		rs = (Map{Object: obj, KV: kv, Default: dm}).Filter()

	case "array":
		var list []map[string]interface{}
		if err := json.Unmarshal([]byte(stdout), &list); err != nil {
			return rs, errors.New(fmt.Sprintf("JSON解析出错：%s。原格式为：%v", err.Error(), stdout))
		}
		rs = (Array{List: list, KV: kv, Default: dm}).Filter()

	default:
		rs = (String{Text: stdout, KV: kv, Delimiter1: cfg.Output.Delimiter1, Delimiter2: cfg.Output.Delimiter2, Default: dm}).Filter()

	}

	return rs, nil
}

type Map struct {
	Object  map[string]interface{}
	KV      map[string]config.FieldConfig
	Default map[string]interface{}
}

func (m Map) Filter() map[string]interface{} {
	var rs = make(map[string]interface{})

	// 当m.KV为nil时，key不替换并返回所有字段
	if m.KV == nil {
		rs = m.Object
	} else {
		for k, v := range m.KV {
			// 默认值赋值
			for defK, defV := range m.Default {
				if k == defK {
					rs[k] = defV
				}
			}
			// 采集值处理
			config.ValueFormatter(m.Object, k, v, rs)
		}
	}

	return rs
}

type Array struct {
	List    []map[string]interface{}
	KV      map[string]config.FieldConfig
	Default map[string]interface{}
}

func (a Array) Filter() (rss []map[string]interface{}) {
	for _, m := range a.List {
		var data = (Map{Object: m, KV: a.KV, Default: a.Default}).Filter()
		rb, _ := json.Marshal(data)
		var rs map[string]interface{}
		json.Unmarshal(rb, &rs)
		rss = append(rss, rs)
	}

	return
}

type String struct {
	Text       string
	KV         map[string]config.FieldConfig
	Delimiter1 string
	Delimiter2 string
	Default    map[string]interface{}
}

func (s String) Filter() map[string]interface{} {
	scanner := bufio.NewScanner(strings.NewReader(s.Text))
	scanner.Split(bufio.ScanLines)
	sep1 := ":" // 键值默认分隔符
	sep2 := "," // 键值对默认分隔符
	if s.Delimiter1 != "" {
		sep1 = s.Delimiter1
	}
	if s.Delimiter2 != "" {
		sep2 = s.Delimiter2
	}

	var data = make(map[string]interface{})
	for scanner.Scan() {
		parts := strings.Split(scanner.Text(), sep2)
		length := len(parts)
		for i := 0; i < length; i++ {
			kv := strings.SplitN(parts[i], sep1, 2)
			if len(kv) != 2 {
				continue
			}

			key := strings.TrimSpace(kv[0])
			value := strings.TrimSpace(kv[1])
			data[key] = value
		}
	}

	var rs = make(map[string]interface{})
	// 当s.KV为nil时，key不替换并返回所有字段
	if s.KV == nil {
		rs = data
	} else {
		for k, v := range s.KV {
			// 默认值赋值
			for defK, defV := range s.Default {
				if k == defK {
					rs[k] = defV
				}
			}
			// 采集值处理
			config.ValueFormatter(data, k, v, rs)
		}
	}

	return rs
}

type TabString struct {
	Type    string // 输出格式：object、array
	Text    string
	KV      map[string]config.FieldConfig
	Default map[string]interface{}
}

func (ts TabString) Filter() interface{} {
	scanner := bufio.NewScanner(strings.NewReader(ts.Text))
	scanner.Split(bufio.ScanLines)

	var reg, _ = regexp.Compile("\\s{2,8}")
	var i int = 0
	var keys []string

	switch ts.Type {
	case "object":
		var data = make(map[string]interface{})
		for scanner.Scan() {
			text := scanner.Text()
			if text == "" {
				continue
			}
			s := reg.ReplaceAllString(text, "|")
			i += 1

			if i == 1 {
				// 第一行为key
				keys = strings.Split(s, "|")
			} else if i == 2 {
				values := strings.Split(s, "|")
				for i, k := range keys {
					if k == "" {
						continue
					}
					key := strings.TrimSpace(k)
					value := strings.TrimSpace(values[i])
					data[key] = value
				}
			}
		}

		var rs = make(map[string]interface{})
		// 当ts.KV为nil时，key不替换并返回所有字段
		if ts.KV == nil {
			rs = data
		} else {
			for k, v := range ts.KV {
				// 默认值赋值
				for defK, defV := range ts.Default {
					if k == defK {
						rs[k] = defV
					}
				}
				// 采集值处理
				config.ValueFormatter(data, k, v, rs)
			}
		}

		return rs

	case "array":
		var arr = make([]map[string]interface{}, 0)
		for scanner.Scan() {
			i++
			if i == 1 {
				// 第一行为key
				keys = strings.Split(scanner.Text(), "\t")
				continue
			}
			var data = make(map[string]interface{})
			values := strings.Split(scanner.Text(), "\t")
			for i, k := range keys {
				key := strings.TrimSpace(k)
				value := strings.TrimSpace(values[i])
				data[key] = value
			}
			arr = append(arr, data)
		}

		var rss = make([]map[string]interface{}, 0)
		// 当ts.KV为nil时，key不替换并返回所有字段
		if ts.KV == nil {
			rss = arr
		} else {
			for _, data := range arr {
				var rs = make(map[string]interface{})

				for k, v := range ts.KV {
					// 默认值赋值
					for defK, defV := range ts.Default {
						if k == defK {
							rs[k] = defV
						}
					}
					// 采集值处理
					config.ValueFormatter(data, k, v, rs)
				}

				rss = append(rss, rs)
			}
		}

		return rss
	}

	return nil
}
