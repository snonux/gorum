package internal

import "time"

type quorum struct {
	ID    string
	Age   time.Duration
	Votes int
}

type quorumMap map[string]quorum
