package internal

import (
	"context"
	"log"
	"time"
)

func runServer(ctx context.Context, config config) {
	ch := make(chan vote)
	quorum := make(quorumMap)

	go func() {
		for {
			select {
			case vote := <-ch:
				quorum.vote(vote)
				winner, err := quorum.winner(config)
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

	if err := startTcpServer(ctx, config, ch); err != nil {
		panic(err)
	}
}
