package internal

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
	"net"
	"os"
	"strings"
)

type config struct {
	StateDir     string
	Address      string
	Participants []string
}

func newConfig(configFile string) (config, error) {
	var config config

	file, err := os.Open(configFile)
	if err != nil {
		return config, err
	}
	defer file.Close()

	bytes, err := ioutil.ReadAll(file)
	if err != nil {
		return config, err
	}

	err = json.Unmarshal(bytes, &config)
	if err != nil {
		return config, err
	}

	return config, nil
}

func (c config) participantNumber(participant string) (int, error) {
	for i, participant_ := range c.Participants {
		if participant == stripPort(participant_) {
			return i, nil
		}
	}

	return 0, fmt.Errorf("participant %s not found", participant)
}

func (c config) isParticipant(remoteAddr string) bool {
	remoteAddr = stripPort(remoteAddr)

	for _, participant := range c.Participants {
		if remoteAddr == stripPort(participant) {
			return true
		}
	}

	return false
}

func (c config) isParticipantWithLookup(remoteAddr string, lookupIP func(string) ([]net.IP, error)) bool {
	remoteAddr = stripPort(remoteAddr)

	for _, participant := range c.Participants {
		ips, err := lookupIP(stripPort(participant))
		if err != nil {
			log.Println(err)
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

func stripPort(addr string) string {
	parts := strings.Split(addr, ":")
	return parts[0]
}
