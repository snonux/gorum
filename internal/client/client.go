package client

import (
	"context"
	"log"

	"codeberg.org/snonux/gorum/internal/config"
)

func Start(ctx context.Context, conf config.Config, liveNodesCh <-chan []string) {
	log.Println("Starting client")
	fanOut := make([]chan []string, len(conf.Nodes))

	for i := 0; i < len(fanOut); i++ {
		fanOut[i] = make(chan []string, 1)
	}

	go func() {
		defer func() {
			for _, ch := range fanOut {
				close(ch)
			}
		}()

		for {
			select {
			case liveNodes := <-liveNodesCh:
				log.Printf("Notifying live nodes %v to all partner nodes", liveNodes)
				for _, ch := range fanOut {
					select {
					case <-ch:
					default:
					}
					ch <- liveNodes
				}
			case <-ctx.Done():
				return
			}
		}
	}()
}
