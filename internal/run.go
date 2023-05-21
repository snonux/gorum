package internal

import (
	"context"

	"codeberg.org/snonux/gorum/internal/client"
	"codeberg.org/snonux/gorum/internal/config"
	"codeberg.org/snonux/gorum/internal/server"
)

func Run(ctx context.Context, configFile string) {
	conf, err := config.New(configFile)
	if err != nil {
		panic(err)
	}

	go client.Start(ctx, conf)
	server.Start(ctx, conf)
}
