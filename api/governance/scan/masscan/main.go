package masscan

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
)

type (
	// Scanner ...
	Scanner struct {
		cmd *exec.Cmd

		args       []string
		binaryPath string
		ctx        context.Context

		debug bool `default:"false"`

		stderr, stdout bufio.Scanner
	}

	ScannerResult struct {
		IP   string `json:"ip"`
		Port int64  `json:"port"`
	}

	// MasscanResult masscan output struct
	// eg:
	// [
	// 		{ "ip": "192.168.88.120", "timestamp": "1614306482", "ports": [{"port": 80, "proto": "tcp", "status": "open", "reason": "syn-ack", "ttl": 51}] }
	// ]
	MasscanResult struct {
		Hosts []Hosts `json:"hosts"`
		Ports []Ports `json:"ports"`
	}

	// Hosts  masscan hosts output struct
	Hosts struct {
		IP        string  `json:"ip"`
		Ports     []Ports `json:"ports"`
		Timestamp string  `json:"timestamp"`
	}

	// Ports  masscan ports output struct
	Ports struct {
		Port   int    `json:"port"`
		Proto  string `json:"proto"`
		Status string `json:"status"`
		Reason string `json:"reason"`
		TTL    int    `json:"ttl"`
	}

	// MasscanStatus masscan status struct
	// eg:
	// {"state":"running","rate":{"kpps":1.98,"pps":90.11},"progress":{"percent":0.00,"eta":{"hours":6484,"mins":216989823,"seconds":3425402880},"syn":{"sent":65535,"total":6484,"remaining":4511957119},"found":59051}}
	// {"state":"waiting","rate":{"kpps":0.00,"pps":100.00},"progress":{"percent":0.00,"seconds":0,"found":4511957119,"syn":{"sent":65535,"total":0,"remaining":4511957119}}}
	MasscanStatus struct {
		State string `json:"state"`
		Rate  struct {
			KPPS float64 `json:"kpps"`
			PPS  float64 `json:"pps"`
		} `json:"rate"`
		Progress struct {
			Percent float64 `json:"percent"`
			Eta     struct {
				Hours   int `json:"hours"`
				Mins    int `json:"mins"`
				Seconds int `json:"seconds"`
			} `json:"eta"`
			Syn struct {
				Sent      int `json:"sent"`
				Total     int `json:"total"`
				Remaining int `json:"remaining"`
			} `json:"syn"`
			Found int `json:"found"`
		} `json:"progress"`
	}
)

type Option func(*Scanner)

// NewScanner Create a new Scanner, and can take options to apply to the scanner
func NewScanner(options ...Option) (*Scanner, error) {
	scanner := &Scanner{}
	var err error

	for _, opt := range options {
		opt(scanner)
	}

	if scanner.binaryPath == "" {
		scanner.binaryPath, err = exec.LookPath("masscan")
		if err != nil {
			return nil, errors.New("masscan未安装")
		}
	}

	if scanner.ctx == nil {
		scanner.ctx = context.Background()
	}

	return scanner, err
}

// Run  run masscan and returns the result of the scan
func (s *Scanner) Run() (result *MasscanResult, warnings []string, err error) {
	var (
		cmd            *exec.Cmd
		stdout, stderr bytes.Buffer
	)

	// Enable JSON output and output in stdout
	s.args = append(s.args, "-oJ")
	s.args = append(s.args, "-")

	// debugFlag is true
	if s.debug == true {
		ss := strings.Join(s.args, " ")
		println(s.binaryPath, ss)
	}

	// Prepare masscan process
	if os.Getuid() > 0 {
		sudo, _ := exec.LookPath("sudo")
		cmd = exec.Command("/bin/sh", "-c", fmt.Sprintf("%s %s %s", sudo, s.binaryPath, strings.Join(s.args, " ")))
	} else {
		cmd = exec.Command(s.binaryPath, s.args...)
	}
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err = cmd.Start()
	if err != nil {
		return nil, warnings, err
	}

	// Make a goroutine to notify the select when the scan is done
	done := make(chan error, 1)
	go func() {
		done <- cmd.Wait()
	}()

	// Wait for masscan process or timout
	select {
	case <-s.ctx.Done():

		// Context was done before the scan was finished
		// Killed process.
		_ = cmd.Process.Kill()

		// return a timeout error
		return nil, warnings, errors.New("masscan扫描超时")
	case <-done:

		// Although it is a warning, it needs to be clear
		if stderr.Len() > 0 {
			warnings = strings.Split(strings.Trim(stderr.String(), "\n"), "\n")
		}

		// Parse masscan JSON ouput
		if stdout.Len() > 0 {
			result, err := ParseJson(stdout.Bytes())
			if err != nil {
				warnings = append(warnings, err.Error())
				return nil, warnings, errors.New("maascan扫描结果解析失败")
			}
			// Return result, optional warnings but no error
			return result, warnings, err
		}

	}
	return nil, nil, nil
}

func (s *Scanner) RunAsync() error {
	// 打印状态信息
	s.args = append(s.args, "--status-ndjson")

	// debugFlag is true
	if s.debug == true {
		ss := strings.Join(s.args, " ")
		println(s.binaryPath, ss)
	}

	if os.Getuid() > 0 {
		sudo, _ := exec.LookPath("sudo")
		s.cmd = exec.Command("/bin/sh", "-c", fmt.Sprintf("%s %s %s", sudo, s.binaryPath, strings.Join(s.args, " ")))
	} else {
		s.cmd = exec.Command(s.binaryPath, s.args...)
	}

	stderr, err := s.cmd.StderrPipe()
	if err != err {
		return fmt.Errorf("unable to get error output from asynchronous masscan run: %v", err)
	}

	stdout, err := s.cmd.StdoutPipe()
	if err != nil {
		return fmt.Errorf("unable to get standard output from asynchronous masscan run: %v", err)
	}

	s.stdout = *bufio.NewScanner(stdout)
	s.stderr = *bufio.NewScanner(stderr)

	if err := s.cmd.Start(); err != nil {
		return fmt.Errorf("unable to execute asynchronous masscan run: %v", err)
	}

	go func() {
		<-s.ctx.Done()
		s.cmd.Process.Kill()
	}()

	return nil
}

// Wait waits for the cmd to finish and returns error.
func (s *Scanner) Wait() error {
	return s.cmd.Wait()
}

// GetStdout returns stdout variable for scanner.
func (s *Scanner) GetStdout() bufio.Scanner {
	return s.stdout
}

// GetStderr returns stderr variable for scanner.
func (s *Scanner) GetStderr() bufio.Scanner {
	return s.stderr
}

// EnableDebug set debug mode is true
// eg: /usr/local/bin/masscan 146.56.202.100/24 -p80,8000-8100 --rate=10000 -oJ -
func EnableDebug() func(*Scanner) {
	return func(s *Scanner) {
		s.debug = true
	}
}

// SetParamTargets set the target of a scanner
// eg: 192.168.88.0/24  192.168.88.0-255  192.168.88.0.255-192.168.88.255
func SetParamTargets(targets ...string) func(*Scanner) {
	return func(s *Scanner) {
		s.args = append(s.args, targets...)
	}
}

// SetParamPorts sets the ports which the scanner should scan on each host.
// eg: -p 80,8000-8100
func SetParamPorts(ports ...string) func(*Scanner) {
	portList := strings.Join(ports, ",")
	return func(s *Scanner) {
		s.args = append(s.args, "-p")
		s.args = append(s.args, portList)
	}
}

// SetParamTopPorts eg: --top-ports
func SetParamTopPorts() func(*Scanner) {
	return func(s *Scanner) {
		s.args = append(s.args, "--top-ports")
	}
}

// SetParamRate set the rate
// masscan -p80,8000-8100 10.0.0.0/8 --rate=10000
// scan some web ports on 10.x.x.x at 10kpps
func SetParamRate(maxRate int) func(*Scanner) {
	return func(s *Scanner) {
		s.args = append(s.args, fmt.Sprintf("--rate=%d", maxRate))
	}
}

// SetParamWait The waiting time after sending the packet, the default is 10 seconds
// --wait=10s   default is 10 seconds
func SetParamWait(delay int) func(*Scanner) {
	return func(s *Scanner) {
		s.args = append(s.args, fmt.Sprintf("--wait=%d", delay))
	}
}

func ParseResult(content []byte) (sr ScannerResult, err error) {
	items := strings.Split(string(content), " ")
	if len(items) < 6 {
		return sr, errors.New("数据异常")
	}

	sr.IP = items[5]
	ports := strings.Split(items[3], "/")
	sr.Port, _ = strconv.ParseInt(ports[0], 10, 64)
	return sr, nil
}

// ParseJson Parse takes a byte array of masscan json data and unmarshals it into a
// MasscanResult struct.
func ParseJson(content []byte) (*MasscanResult, error) {
	var m []Hosts

	err := json.Unmarshal(content, &m)
	if err != nil {
		return nil, err
	}

	var result MasscanResult
	for i := range m {
		result.Ports = append(result.Ports,
			Ports{Port: m[i].Ports[0].Port,
				Proto:  m[i].Ports[0].Proto,
				Status: m[i].Ports[0].Status,
				Reason: m[i].Ports[0].Reason,
				TTL:    m[i].Ports[0].TTL,
			})
		result.Hosts = append(result.Hosts,
			Hosts{IP: m[i].IP,
				Timestamp: m[i].Timestamp,
			})

	}

	return &result, nil
}

func ParseStatus(content []byte) (*MasscanStatus, error) {
	var status MasscanStatus
	err := json.Unmarshal(content, &status)
	if err != nil {
		return nil, err
	}

	return &status, nil
}
