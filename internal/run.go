package internal

import (
	"context"
	"log"
	"log/syslog"

	"git.buetow.org/gorum/internal/client"
	"git.buetow.org/gorum/internal/config"
	"git.buetow.org/gorum/internal/notifier"
	"git.buetow.org/gorum/internal/quorum"
	"git.buetow.org/gorum/internal/server"
)

func Run(ctx context.Context, configFile string, loopIntervalS int64) error {
	conf, err := config.NewFromConfigFile(configFile)
	if err != nil {
		return err
	}
	if loopIntervalS > 0 {
		conf.LoopIntervalS = loopIntervalS
	}

	if conf.LogToSyslog {
		syslogWriter, err := syslog.New(syslog.LOG_DAEMON, "gorum")
		if err != nil {
			return err
		}
		log.SetOutput(syslogWriter)

	}

	log.Println("Starting everything up!")

	quo := quorum.New(conf)
	myVoteCh, scoreCh := quo.Start(ctx)

	server.Start(ctx, conf, quo)
	client.Start(ctx, conf, myVoteCh)
	notifier.Start(ctx, conf, scoreCh)

	<-ctx.Done()
	log.Println("Good bye and have a nice day!")

	return nil
}
