package internal

import (
	"log"
	"time"
)

type quorum struct {
	ID    string
	Age   time.Duration
	Votes int
}

type quorumMap map[string]quorum

func (q quorumMap) vote(v vote) {
	log.Printf("Adding vote %v", v)
}
