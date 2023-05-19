package internal

import (
	"log"
)

type quorumMap map[string]vote

type score struct {
	id    string
	score int
}

func (q quorumMap) vote(v vote) {
	log.Printf("Adding vote %v", v)
	q[v.from] = v
}

func (q quorumMap) score() (scores []score) {
	/*
		scoreMap := make(map[string]int)
		var expired []string

		for from, vote := range q {

			for _, id := range vote.ids {
			}
		}
	*/
	return
}
