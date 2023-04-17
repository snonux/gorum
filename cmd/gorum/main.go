package main

import (
	"context"
	"flag"
	"fmt"

	"codeberg.org/snonux/gorum/internal"
)

const versionStr = "v0.0.0"

func main() {
	configFile := flag.String("cfg", "/etc/gorum.json", "The config file")
	version := flag.Bool("version", false, "Display version")
	flag.Parse()

	if *version {
		fmt.Printf("This is Gorum version %s; (C) by Paul Buetow\n", versionStr)
		fmt.Println("https://codeberg.org/snonux/gorum")
		return
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	internal.Run(ctx, *configFile)
}
