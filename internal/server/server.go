package server

import (
	"context"
	"log"
	"time"

	"codeberg.org/snonux/gorum/internal/config"
	"codeberg.org/snonux/gorum/internal/quorum"
	"codeberg.org/snonux/gorum/internal/vote"
)

func Start(ctx context.Context, conf config.Config) {
	go func() {
		for {
			log.Println("Starting server")
			if err := run(ctx, conf); err != nil {
				log.Println(err)
			}

			select {
			case <-time.After(time.Second):
			case <-ctx.Done():
				return
			}
		}
	}()
}

func run(ctx context.Context, conf config.Config) error {
	serverCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	ch := make(chan vote.Vote)
	quo := make(quorum.Quorum)

	go func() {
		for {
			select {
			case vote := <-ch:
				quo.Vote(vote)
				winner, err := quo.Winner(conf)
				if err != nil {
					log.Println(err.Error())
					continue
				}
				log.Printf("The current leader node is %s", winner)
			case <-time.After(vote.Expiry):
				quo.CleanExpired()
			case <-serverCtx.Done():
				return
			}
		}
	}()

	return tcpServerRun(serverCtx, conf, ch)
}
