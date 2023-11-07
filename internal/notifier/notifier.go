package notifier

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"codeberg.org/snonux/gorum/internal/config"
)

type Notifier struct{}

func New() Notifier {
	return Notifier{}
}

func (notifier Notifier) Start(ctx context.Context, conf config.Config, scoreCh <-chan string) {
	// Email throttle channel
	ch := make(chan string, 1)

	go func() {
		for scoresStr := range scoreCh {
			if err := notifier.persistToDisk(conf, scoresStr); err != nil {
				log.Println(err)
				// TODO: This kind of email should be throttled, too. In case
				// there are many errors!
				emailNotifyError(conf, err)
			}
			if cap(ch) == len(ch) {
				// Remove the curret score, and replace it with a new score
				<-ch
				ch <- scoresStr
			}
		}
	}()

	// Throttle how quickly quorum changes are sent out via email.
	go func() {
		throttleDuration := time.Duration(conf.MailThrottle)

		for {
			select {
			case scoresStr := <-ch:
				if err := notifier.sendEmail(conf, scoresStr); err != nil {
					log.Println(err)
				}
			case <-ctx.Done():
				return
			}

			log.Println("notifier: sleeping some seconds before next E-Mail notification", throttleDuration)
			select {
			case <-time.After(throttleDuration):
			case <-ctx.Done():
				return
			}

		}
	}()
}

func (notifier Notifier) sendEmail(conf config.Config, scoresStr string) error {
	return emailNotify(conf, "GORUM: Quorum changed", scoresStr)
}

func (notifier Notifier) persistToDisk(conf config.Config, scoresStr string) error {
	if _, err := os.Stat(conf.StateDir); os.IsNotExist(err) {
		if err := os.MkdirAll(conf.StateDir, 0755); err != nil {
			return err
		}
	}
	return notifier.writeFileViaTmp(fmt.Sprintf("%s/%s", conf.StateDir, conf.ScoreFile), scoresStr)
}

func (Notifier) writeFileViaTmp(filePath, content string) error {
	tmpFilePath := fmt.Sprintf("%s.tmp", filePath)

	fd, err := os.Create(tmpFilePath)
	if err != nil {
		return err
	}
	defer fd.Close()

	if _, err := fd.WriteString(content); err != nil {
		return err
	}

	if err := fd.Sync(); err != nil {
		return err
	}

	return os.Rename(tmpFilePath, filePath)
}
