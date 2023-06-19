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
	Address         string
	Nodes           []string
	LoopIntervalS   int64  `json:"LoopIntervalS,omitempty"`
	MyID            string `json:"MyID,omitempty"`
	RelaxedMode     bool   `json:"RelaxedMode,omitempty"`
	nodeNumberCache map[string]int
}

func New(arg any) (Config, error) {
	var conf *Config

	switch arg := arg.(type) {
	case string:
		// Used to read a config from a file.
		conf = &Config{}
		if err := conf.readConfigFile(arg); err != nil {
			return *conf, err
		}
	case Config:
		// Used to initialize a custom config from unit tests.
		conf = &arg
	default:
		log.Fatal("unable to initialize config")
	}

	if conf.LoopIntervalS == 0 {
		conf.LoopIntervalS = 10
	}

	if conf.MyID == "" {
		hostname, err := os.Hostname()
		if err != nil {
			return *conf, err
		}
		conf.MyID = hostname
	}

	conf.nodeNumberCache = make(map[string]int, len(conf.Nodes))
	for i, node := range conf.Nodes {
		conf.nodeNumberCache[utils.StripPort(node)] = i
	}

	return *conf, nil
}

func (conf *Config) readConfigFile(configFile string) error {
	file, err := os.Open(configFile)
	if err != nil {
		return err
	}
	defer file.Close()

	bytes, err := io.ReadAll(file)
	if err != nil {
		return err
	}

	err = json.Unmarshal(bytes, conf)
	if err != nil {
		return nil
	}

	return nil
}

func (conf Config) NodeNumber(node string) int {
	node = utils.StripPort(node)
	nodeNumber, ok := conf.nodeNumberCache[node]
	if ok {
		return nodeNumber
	}

	log.Println("config:", fmt.Errorf("node %s not found - it will affect it's score!", node))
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

func (conf Config) IsNodeWithLookup(remoteAddr string, lookupIP func(string) ([]net.IP, error)) bool {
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
