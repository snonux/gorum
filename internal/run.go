package internal

import "context"

func Run(ctx context.Context, configFile string) {
	_, err := newConfig(configFile)
	if err != nil {
		panic(err)
	}
}
