package internal

import (
	"log"
	"strings"
	"time"
)

const voteExpiry = 20 * time.Second

type vote struct {
	from      string
	ids       []string
	expiresAt time.Time
}

func newVote(config config, from, message string) vote {
	var ids []string
	for _, id := range strings.Split(strings.TrimSpace(message), " ") {
		if !config.isParticipant(id) {
			log.Printf("%s is not a participant, excluding from the vote", id)
			continue
		}
		ids = append(ids, id)
	}

	return vote{stripPort(from), ids, time.Now().Add(voteExpiry)}
}

func (v vote) expired() bool {
	now := time.Now()
	return now.After(v.expiresAt) || now.Equal(v.expiresAt)
}
