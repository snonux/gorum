package internal

import (
	"context"
	"log"
)

func Run(ctx context.Context, configFile string) {
	config, err := newConfig(configFile)
	if err != nil {
		panic(err)
	}

	ch := make(chan vote)

	go func() {
		for {
			select {
			case vote := <-ch:
				log.Println(vote)
			case <-ctx.Done():
				return
			}
		}
	}()

	if err := startTcpServer(ctx, config.Address, ch); err != nil {
		panic(err)
	}
}
