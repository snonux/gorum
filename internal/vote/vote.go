package vote

import (
	"log"
	"strings"
	"time"

	"codeberg.org/snonux/gorum/internal/config"
	"codeberg.org/snonux/gorum/internal/utils"
)

const Expiry = 20 * time.Second

type Vote struct {
	From      string
	IDs       []string
	ExpiresAt time.Time
}

func New(conf config.Config, from, message string) Vote {
	var ids []string
	for _, id := range strings.Split(strings.TrimSpace(message), " ") {
		if !conf.IsParticipant(id) {
			log.Printf("%s is not a participant, excluding from the vote", id)
			continue
		}
		ids = append(ids, id)
	}

	return Vote{utils.StripPort(from), ids, time.Now().Add(Expiry)}
}

func (v Vote) Expired() bool {
	now := time.Now()
	return now.After(v.ExpiresAt) || now.Equal(v.ExpiresAt)
}
