package internal

import (
	"context"
	"fmt"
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

	address := fmt.Sprintf("%s:%d", config.Hostname, config.Port)
	if err := startTcpServer(ctx, address, ch); err != nil {
		panic(err)
	}
}
