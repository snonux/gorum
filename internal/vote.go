package internal

import (
	"strings"
	"time"
)

type vote struct {
	from string
	ids  []string
	time time.Time
}

func newVote(from, message string) vote {
	return vote{stripPort(from), strings.Split(strings.TrimSpace(message), " "), time.Now()}
}
