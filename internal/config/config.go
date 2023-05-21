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
	StateDir     string
	Address      string
	Participants []string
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

	return c, nil
}

func (c Config) ParticipantNumber(participant string) (int, error) {
	for i, participant_ := range c.Participants {
		if participant == utils.StripPort(participant_) {
			return i, nil
		}
	}

	return 0, fmt.Errorf("participant %s not found", participant)
}

func (c Config) IsParticipant(remoteAddr string) bool {
	remoteAddr = utils.StripPort(remoteAddr)

	for _, participant := range c.Participants {
		if remoteAddr == utils.StripPort(participant) {
			return true
		}
	}

	return false
}

func (c Config) IsParticipantWithLookup(remoteAddr string, lookupIP func(string) ([]net.IP, error)) bool {
	remoteAddr = utils.StripPort(remoteAddr)

	for _, participant := range c.Participants {
		ips, err := lookupIP(utils.StripPort(participant))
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
