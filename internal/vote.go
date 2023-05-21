package internal

import (
	"log"
	"strings"
	"time"

	"codeberg.org/snonux/gorum/internal/config"
	"codeberg.org/snonux/gorum/internal/utils"
)

const voteExpiry = 20 * time.Second

type vote struct {
	from      string
	ids       []string
	expiresAt time.Time
}

func newVote(conf config.Config, from, message string) vote {
	var ids []string
	for _, id := range strings.Split(strings.TrimSpace(message), " ") {
		if !conf.IsParticipant(id) {
			log.Printf("%s is not a participant, excluding from the vote", id)
			continue
		}
		ids = append(ids, id)
	}

	return vote{utils.StripPort(from), ids, time.Now().Add(voteExpiry)}
}

func (v vote) expired() bool {
	now := time.Now()
	return now.After(v.expiresAt) || now.Equal(v.expiresAt)
}
