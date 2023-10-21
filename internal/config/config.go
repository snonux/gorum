package config

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net"
	"os"

	"codeberg.org/snonux/gorum/internal/utils"
)

type Config struct {
	StateDir        string
	ScoreFile       string
	WinnerFile      string
	Address         string
	Nodes           []string
	LoopIntervalS   int64  `json:"LoopIntervalS,omitempty"`
	MyID            string `json:"MyID,omitempty"`
	RelaxedMode     bool   `json:"RelaxedMode,omitempty"`
	nodeNumberCache map[string]int
	EmailTo         string `json:"EmailTo,omitempty"`
	EmailFrom       string `json:"EmailFrom,omitempty"`
	SMTPServer      string `json:"SMTPServer,omitempty"`
}

func NewFromConfigFile(configFile string) (Config, error) {
	var conf Config

	file, err := os.Open(configFile)
	if err != nil {
		return conf, err
	}
	defer file.Close()

	bytes, err := io.ReadAll(file)
	if err != nil {
		return conf, err
	}

	err = json.Unmarshal(bytes, &conf)
	if err != nil {
		return conf, err
	}

	return conf.setDefaults()
}

func New(options ...func(*Config)) (Config, error) {
	var conf Config

	for _, opt := range options {
		opt(&conf)
	}

	return conf.setDefaults()
}

func WithStateDir(stateDir string) func(*Config) {
	return func(conf *Config) {
		conf.StateDir = stateDir
	}
}

func WithAddress(address string) func(*Config) {
	return func(conf *Config) {
		conf.Address = address
	}
}

func WithNodes(nodes ...string) func(*Config) {
	return func(conf *Config) {
		conf.Nodes = append(conf.Nodes, nodes...)
	}
}

func WithMyID(id string) func(*Config) {
	return func(conf *Config) {
		conf.MyID = id
	}
}

func WithRelaxedMode() func(*Config) {
	return func(conf *Config) {
		conf.RelaxedMode = true
	}
}

func (conf Config) setDefaults() (Config, error) {
	if conf.ScoreFile == "" {
		conf.ScoreFile = "scores"
	}
	if conf.WinnerFile == "" {
		conf.WinnerFile = "is_winner"
	}
	if conf.LoopIntervalS == 0 {
		conf.LoopIntervalS = 10
	}
	if conf.MyID == "" {
		hostname, err := os.Hostname()
		if err != nil {
			return conf, err
		}
		conf.MyID = hostname
	}

	conf.nodeNumberCache = make(map[string]int, len(conf.Nodes))
	for i, node := range conf.Nodes {
		conf.nodeNumberCache[utils.StripPort(node)] = i
	}
	return conf, nil
}

func (conf Config) NodeNumber(node string) int {
	node = utils.StripPort(node)
	nodeNumber, ok := conf.nodeNumberCache[node]
	if ok {
		return nodeNumber
	}

	log.Println("config:",
		fmt.Errorf("node %s not found - it will affect it's score!", node))
	return 0
}

func (conf Config) IsNode(remoteAddr string) bool {
	remoteAddr = utils.StripPort(remoteAddr)

	for _, node := range conf.Nodes {
		if remoteAddr == utils.StripPort(node) {
			return true
		}
	}

	return false
}

func (conf Config) IsNodeWithLookup(remoteAddr string,
	lookupIP func(string) ([]net.IP, error)) bool {

	remoteAddr = utils.StripPort(remoteAddr)

	for _, node := range conf.Nodes {
		ips, err := lookupIP(utils.StripPort(node))
		if err != nil {
			log.Println("config:", err)
			continue
		}

		for _, ip := range ips {
			if remoteAddr == ip.String() {
				return true
			}
		}
	}

	return false
}
