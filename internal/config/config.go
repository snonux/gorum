package config

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
	"net"
	"os"

	"codeberg.org/snonux/gorum/internal/utils"
)

type Config struct {
	StateDir      string
	Address       string
	Nodes         []string
	LoopIntervalS int64 `json:"LoopIntervalS,omitempty"`
}

func New(configFile string) (Config, error) {
	var c Config

	file, err := os.Open(configFile)
	if err != nil {
		return c, err
	}
	defer file.Close()

	bytes, err := ioutil.ReadAll(file)
	if err != nil {
		return c, err
	}

	err = json.Unmarshal(bytes, &c)
	if err != nil {
		return c, err
	}

	if c.LoopIntervalS == 0 {
		c.LoopIntervalS = 10
	}

	log.Println("config: using loop interval of", c.LoopIntervalS)

	return c, nil
}

func (c Config) NodeNumber(node string) (int, error) {
	for i, node_ := range c.Nodes {
		if node == utils.StripPort(node_) {
			return i, nil
		}
	}

	return 0, fmt.Errorf("node %s not found", node)
}

func (c Config) IsNode(remoteAddr string) bool {
	remoteAddr = utils.StripPort(remoteAddr)

	for _, node := range c.Nodes {
		if remoteAddr == utils.StripPort(node) {
			return true
		}
	}

	return false
}

func (c Config) IsNodeWithLookup(remoteAddr string, lookupIP func(string) ([]net.IP, error)) bool {
	remoteAddr = utils.StripPort(remoteAddr)

	for _, node := range c.Nodes {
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
