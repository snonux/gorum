package internal

import (
	"context"
	"log"
	"time"

	"codeberg.org/snonux/gorum/internal/config"
)

func runServer(ctx context.Context, conf config.Config) {
	ch := make(chan vote)
	quorum := make(quorumMap)

	go func() {
		for {
			select {
			case vote := <-ch:
				quorum.vote(vote)
				winner, err := quorum.winner(conf)
				if err != nil {
					log.Println(err.Error())
					continue
				}
				log.Printf("The current leader node is %s", winner)
			case <-time.After(voteExpiry):
				quorum.cleanExpired()
			case <-ctx.Done():
				return
			}
		}
	}()

	if err := startTcpServer(ctx, conf, ch); err != nil {
		panic(err)
	}
}
