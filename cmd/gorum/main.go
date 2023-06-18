package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"codeberg.org/snonux/gorum/internal"
)

const versionStr = "v0.0.0"

func main() {
	configFile := flag.String("cfg", "/etc/gorum.json", "The config file")
	loopIntervalS := flag.Int64("loopIntervalOverride", 0, "Overriding the loop interval, if > 0")
	version := flag.Bool("version", false, "Display version")
	flag.Parse()

	if *version {
		fmt.Printf("This is Gorum version %s; (C) by Paul Buetow\n", versionStr)
		fmt.Println("https://codeberg.org/snonux/gorum")
		return
	}

	ctx, cancel := contextWithSignal()
	defer cancel()

	if err := internal.Run(ctx, *configFile, *loopIntervalS); err != nil {
		log.Fatal(err)
	}

	<-ctx.Done()
	log.Println("good bye!")
}

func contextWithSignal() (context.Context, context.CancelFunc) {
	ctx, cancel := context.WithCancel(context.Background())

	go func() {
		ch := make(chan os.Signal, 1)
		signal.Notify(ch, os.Interrupt, syscall.SIGTERM, syscall.SIGINT)
		<-ch
		cancel()
	}()

	return ctx, cancel
}
