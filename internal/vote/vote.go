package vote

import (
	"log"
	"strings"
	"time"

	"codeberg.org/snonux/gorum/internal/config"
)

const Expiry = 20 * time.Second

type Vote struct {
	FromID    string
	IDs       []string
	ExpiresAt time.Time
}

func New(conf config.Config, message string) Vote {
	var (
		fromID string
		ids    []string
	)

	for _, id := range strings.Split(strings.TrimSpace(message), " ") {
		if !conf.IsNode(id) {
			log.Println("vote: is not a node, excluding from the vote", id)
			continue
		}
		if fromID == "" {
			fromID = id
			continue
		}
		ids = append(ids, id)
	}

	return Vote{fromID, ids, time.Now().Add(Expiry)}
}

func (v Vote) Expired() bool {
	now := time.Now()
	return now.After(v.ExpiresAt) || now.Equal(v.ExpiresAt)
}
