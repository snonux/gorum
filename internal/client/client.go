package client

import (
	"context"
	"log"
	"time"

	"codeberg.org/snonux/gorum/internal/config"
)

func Start(ctx context.Context, conf config.Config, winnerCh <-chan string) {
	go func() {
		for {
			log.Println("Starting client")
			run(ctx, conf, winnerCh)

			select {
			// Wait a second before restarting the clien
			case <-time.After(time.Second):
			case <-ctx.Done():
				return
			}
		}
	}()
}

func run(ctx context.Context, conf config.Config, winnerCh <-chan string) {
	fanOut := make([]chan string, len(conf.Participants))

	for i := 0; i < len(fanOut); i++ {
		fanOut[i] = make(chan string, 1)
	}

	go func() {
		defer func() {
			for _, ch := range fanOut {
				close(ch)
			}
		}()

		for {
			select {
			case winner := <-winnerCh:
				for _, ch := range fanOut {
					select {
					case <-ch:
					default:
					}
					ch <- winner
				}
			case <-ctx.Done():
				return
			}
		}
	}()
}
