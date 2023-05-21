package internal

import (
	"context"

	"codeberg.org/snonux/gorum/internal/client"
	"codeberg.org/snonux/gorum/internal/config"
	"codeberg.org/snonux/gorum/internal/server"
)

func Run(ctx context.Context, configFile string) error {
	conf, err := config.New(configFile)
	if err != nil {
		return err
	}

	client.Start(ctx, conf)
	server.Start(ctx, conf)
	return nil
}
