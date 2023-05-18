package internal

import (
	"log"
	"strings"
	"time"
)

type vote struct {
	from string
	ids  []string
	time time.Time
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

	return vote{stripPort(from), ids, time.Now()}
}
