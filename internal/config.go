package internal

import (
	"encoding/json"
	"io/ioutil"
	"os"
)

type config struct {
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
