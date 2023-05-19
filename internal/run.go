package internal

import (
	"context"
)

func Run(ctx context.Context, configFile string) {
	config, err := newConfig(configFile)
	if err != nil {
		panic(err)
	}

	runServer(ctx, config)
}
