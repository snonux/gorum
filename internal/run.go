package internal

import (
	"context"

	"codeberg.org/snonux/gorum/internal/config"
)

func Run(ctx context.Context, configFile string) {
	conf, err := config.New(configFile)
	if err != nil {
		panic(err)
	}

	go runClient(ctx, conf)
	runServer(ctx, conf)
}
