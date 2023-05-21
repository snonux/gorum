package internal

import (
	"context"
	"log"
	"time"

	"codeberg.org/snonux/gorum/internal/config"
	"codeberg.org/snonux/gorum/internal/quorum"
	"codeberg.org/snonux/gorum/internal/vote"
)

func runServer(ctx context.Context, conf config.Config) {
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
			case <-ctx.Done():
				return
			}
		}
	}()

	if err := startTcpServer(ctx, conf, ch); err != nil {
		panic(err)
	}
}
