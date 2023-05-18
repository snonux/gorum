package internal

import (
	"context"
)

func Run(ctx context.Context, configFile string) {
	config, err := newConfig(configFile)
	if err != nil {
		panic(err)
	}

	ch := make(chan vote)
	quorum := make(quorumMap)

	go func() {
		for {
			select {
			case vote := <-ch:
				quorum.vote(vote)
			case <-ctx.Done():
				return
			}
		}
	}()

	if err := startTcpServer(ctx, config, ch); err != nil {
		panic(err)
	}
}
