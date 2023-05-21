package internal

import (
	"context"

	"codeberg.org/snonux/gorum/internal/client"
	"codeberg.org/snonux/gorum/internal/config"
	"codeberg.org/snonux/gorum/internal/server"
)

func Start(ctx context.Context, configFile string) {
	conf, err := config.New(configFile)
	if err != nil {
		panic(err)
	}

	client.Start(ctx, conf)
	server.Start(ctx, conf)
}
