package internal

import (
	"encoding/json"
	"io/ioutil"
	"os"
)

type participant struct {
	Hostname string
	Port     int
}

type config struct {
	Hostname     string
	Port         int
	Participants []participant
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
