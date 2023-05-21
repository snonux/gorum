package client

import (
	"context"
	"log"
	"time"

	"codeberg.org/snonux/gorum/internal/config"
)

func Start(ctx context.Context, conf config.Config) {
	go func() {
		for {
			log.Println("Starting client")
			start(ctx, conf)

			select {
			case <-time.After(time.Second):
			case <-ctx.Done():
				return
			}
		}
	}()
}

func start(ctx context.Context, conf config.Config) {
}
