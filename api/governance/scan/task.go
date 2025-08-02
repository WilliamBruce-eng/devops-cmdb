package scan

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"Micro/plugin/errno"
	"Micro/plugin/logger"
	"Micro/util/url"
	"Micro/v"
	"cmdb/api/governance/scan/masscan"
	"cmdb/model/governance"
	"cmdb/model/resource"
	"cmdb/orm"

	"github.com/Ullaakut/nmap"
	"github.com/gin-gonic/gin"
)

type ScanTask struct {
	IpPorts map[string]int
}

func CreateScanTask(c *gin.Context) {
	var m governance.ScanTask
	if err := c.Bind(&m); err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}
	if err := m.Validate(); err != nil {
		errno.Abort(v.ErrValidation, err, c)
		return
	}

	// 获取IP和端口的录入历史
	var ml []governance.ImportResult
	if err := orm.DB.Where(&governance.ImportResult{}).Find(&ml).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	var ips = make(map[string]int)
	for _, m := range ml {
		var key = fmt.Sprintf("%s:%d", m.IP, m.Port)
		ips[key] = m.ModelId
	}

	var st = &ScanTask{IpPorts: ips}

	// 开启事务
	tx := orm.DB.Begin()

	m.BaseModel.Bind(c, "c")
	if err := tx.Create(&m).Error; err != nil {
		tx.Rollback()
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	// 扫描
	if err := st.scanning(m); err != nil {
		tx.Rollback()
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	tx.Commit()

	var res = struct {
		Code    int         `json:"code"`
		Data    interface{} `json:"data"`
		Message string      `json:"message"`
	}{
		Code:    20000,
		Data:    m,
		Message: "OK",
	}

	c.JSON(http.StatusOK, res)
}

func (st *ScanTask) scanning(m governance.ScanTask) (err error) {
	if m.Protocol == "TCP" {
		err = st.scanViaMasscan(m)
	} else if m.Protocol == "UDP" {
		err = st.scanViaNmap(m)
	}

	return err
}

func (st *ScanTask) scanViaMasscan(m governance.ScanTask) error {
	scanner, err := masscan.NewScanner(
		masscan.SetParamTargets(strings.Join(m.Targets, ",")),
		masscan.SetParamPorts(strings.Join(m.Ports, ",")),
		masscan.SetParamWait(0),
		masscan.SetParamRate(1000),
	)
	if err != nil {
		return errors.New(fmt.Sprintf("未能成功创建masscan扫描器：%v", err))
	}

	// 记录扫描开始时间
	start := time.Now()

	if err := scanner.RunAsync(); err != nil {
		return err
	}

	// 异步获取扫描结果并入库
	go func() {
		stdout := scanner.GetStdout()
		stderr := scanner.GetStderr()

		go func() {
			for stdout.Scan() {
				sr, err := masscan.ParseResult(stdout.Bytes())
				if err != nil {
					logger.Error("扫描结果解析失败：" + string(stdout.Bytes()))
					continue
				}
				// 过滤掉已录入的ip和port
				// var key = fmt.Sprintf("%s:%d", sr.IP, sr.Port)
				// if _, ok := st.IpPorts[key]; !ok {
				if err := orm.DB.Create(&governance.ScanResult{ScanTaskId: m.ID, IP: sr.IP, Port: sr.Port}).Error; err != nil {
					logger.Error(fmt.Sprintf("(%s:%d)扫描结果入库失败：%s", sr.IP, sr.Port, err.Error()))
				}
				// }
			}
		}()

		go func() {
			for stderr.Scan() {
				if st, err := masscan.ParseStatus(stderr.Bytes()); err == nil {
					m.Progress, _ = json.Marshal(st.Progress)
					if st.State == "waiting" {
						m.State = "done"
						// 记录扫描耗时
						m.Duration = time.Since(start).String()
					}
					if err := orm.DB.Save(&m).Error; err != nil {
						logger.Error("扫描状态更新失败：" + err.Error())
					}
				}
			}
		}()

		scanner.Wait()
	}()

	return err
}

func (st *ScanTask) scanViaNmap(m governance.ScanTask) error {
	var (
		resultBytes []byte
	)

	scanner, err := nmap.NewScanner(
		nmap.WithTargets(strings.Join(m.Targets, ",")),
		nmap.WithPorts(strings.Join(m.Ports, ",")),
		nmap.WithSkipHostDiscovery(),
	)
	if err != nil {
		return errors.New(fmt.Sprintf("未能成功创建nmap扫描器：%v", err))
	}

	// 记录扫描开始时间
	start := time.Now()

	if err := scanner.RunAsync(); err != nil {
		return errors.New(fmt.Sprintf("未能成功运行nmap扫描器：%v", err))
	}

	// 异步获取扫描结果并入库
	go func() {
		// Connect to stdout of scanner.
		stdout := scanner.GetStdout()

		go func() {
			for stdout.Scan() {
				resultBytes = append(resultBytes, stdout.Bytes()...)
			}
		}()

		scanner.Wait()

		sr, err := nmap.Parse(resultBytes)
		if err != nil {
			logger.Error("扫描结果解析失败：" + string(stdout.Bytes()))
		} else {
			for _, host := range sr.Hosts {
				if len(host.Ports) == 0 || len(host.Addresses) == 0 {
					continue
				}

				for _, port := range host.Ports {
					var ip = host.Addresses[0].Addr
					var port = int64(port.ID)
					var key = fmt.Sprintf("%s:%d", ip, port)
					// 过滤掉已录入的ip和port
					if _, ok := st.IpPorts[key]; !ok {
						if err := orm.DB.Create(&governance.ScanResult{ScanTaskId: m.ID, IP: ip, Port: port}).Error; err != nil {
							logger.Error(fmt.Sprintf("(%v:%v)扫描结果入库失败：%s", host.Addresses, host.Ports, err.Error()))
						}
					}
				}
			}
		}

		// 扫描进度和状态
		m.Progress, _ = json.Marshal(map[string]float32{"percent": 100})
		m.State = "done"
		// 扫描耗时
		m.Duration = time.Since(start).String()
		if err := orm.DB.Save(&m).Error; err != nil {
			logger.Error("扫描状态更新失败：" + err.Error())
		}

	}()

	return err
}

func GetScanTaskById(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	var m governance.ScanTask
	if err := orm.DB.Where(&governance.ScanTask{ID: id}).First(&m).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	// 获取扫描结果
	var results []*governance.ScanResult
	if err := orm.DB.Where(&governance.ScanResult{ScanTaskId: m.ID}).Find(&results).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}

	/* 统计 */
	// 获取端口和资源的关系
	p2m, err := getPortModels()
	if err != nil {
		errno.Abort(v.ErrDatabase, errors.New("获取端口对应的资源列表时出错："+err.Error()), c)
	}

	var stats = make(map[int]*resultStat)
	// unknown
	var unknown = &resultStat{
		ID:    0,
		Name:  "未知资源",
		Ports: []string{},
		Count: 0,
		Icon:  "",
	}
	var ips = make(map[string]bool)
	var ports = make(map[int64]bool)
	var count = map[string]int{"ip": 0, "port": 0}
	for _, r := range results {
		// IP和端口数量统计
		if _, ok := ips[r.IP]; !ok {
			ips[r.IP] = true
			count["ip"] += 1
		}
		if _, ok := ports[r.Port]; !ok {
			ports[r.Port] = true
			count["port"] += 1
		}
		// 资源类型扫描统计
		port := strconv.Itoa(int(r.Port))
		if models, ok := p2m[port]; ok {
			for _, model := range models {
				id := model["id"].(int)
				if d, found := stats[id]; found {
					d.Ports = append(d.Ports, port)
					d.Count += 1
				} else {
					stats[id] = &resultStat{
						ID:    id,
						Name:  model["name"].(string),
						Ports: []string{port},
						Count: 1,
						Icon:  model["icon"].(string),
					}
				}
			}
		} else {
			unknown.Ports = append(unknown.Ports, port)
			unknown.Count += 1
		}
	}
	var rs []*resultStat
	for _, stat := range stats {
		if stat.ID > 0 {
			rs = append(rs, stat)
		}
	}
	sort.Stable(resultStatSlice(rs))
	if unknown.Count > 0 {
		rs = append(rs, unknown)
	}
	m.Stats = map[string]interface{}{
		"ips":    count["ip"],
		"ports":  count["port"],
		"models": rs,
	}

	var res = struct {
		Code    int         `json:"code"`
		Data    interface{} `json:"data"`
		Message string      `json:"message"`
	}{
		Code:    20000,
		Data:    m,
		Message: "OK",
	}

	c.JSON(http.StatusOK, res)
}

// 扫描结果统计
type resultStat struct {
	ID    int      `json:"id"`
	Name  string   `json:"name"`
	Ports []string `json:"ports"`
	Count int      `json:"count"`
	Icon  string   `json:"icon"`
}

type resultStatSlice []*resultStat

// 重写 Len() 方法
func (m resultStatSlice) Len() int {
	return len(m)
}

// 重写 Swap() 方法
func (m resultStatSlice) Swap(i, j int) {
	m[i], m[j] = m[j], m[i]
}

// 重写 Less() 方法， 按count从大到小排序
func (m resultStatSlice) Less(i, j int) bool {
	return m[i].Count > m[j].Count
}

func GetScanTasks(c *gin.Context) {
	p, err := url.GetParams(c)
	if err != nil {
		errno.Abort(v.ErrBind, err, c)
		return
	}

	p.Where = strings.ReplaceAll(p.Where, "targets", "ARRAY_TO_STRING(targets,',')")
	p.Where = strings.ReplaceAll(p.Where, "ports", "ARRAY_TO_STRING(ports,',')")
	p.Where = strings.ReplaceAll(p.Where, "^^^", ",")

	var ml []governance.ScanTask
	var cnt int
	if err := orm.DB.Model(&governance.ScanTask{}).Where(p.Where).Count(&cnt).Error; err != nil {
		errno.Abort(v.ErrDatabase, err, c)
		return
	}
	if err := orm.DB.Where(p.Where).Order(p.Order).
		Limit(p.Limit).Offset(p.Offset).Find(&ml).Error; err != nil {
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
			Items: ml,
			Total: cnt,
		},
		Message: "OK",
	}

	c.JSON(http.StatusOK, res)
}

// 获取端口对应的资源列表
func getPortModels() (map[string][]map[string]interface{}, error) {
	var p2m = make(map[string][]map[string]interface{})
	var ml []resource.Model
	if err := orm.DB.Select("id,name,icon,ports").Find(&ml).Error; err != nil {
		return p2m, err
	}

	for _, m := range ml {
		for _, port := range m.Ports {
			if _, ok := p2m[port]; !ok {
				p2m[port] = make([]map[string]interface{}, 0)
			}
			p2m[port] = append(p2m[port], map[string]interface{}{
				"id":   m.ID,
				"name": m.Name,
				"icon": m.Icon,
			})
		}
	}

	return p2m, nil
}
