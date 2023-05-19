package internal

import (
	"log"
	"sort"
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
	q.cleanExpired()
	scoreMap := make(map[string]int)

	for _, vote := range q {
		for _, id := range vote.ids {
			score, _ := scoreMap[id]
			scoreMap[id] = score + 1
		}
	}

	for id, score_ := range scoreMap {
		scores = append(scores, score{id, score_})
	}

	sort.Slice(scores, func(i, j int) bool {
		return scores[i].score < scores[j].score
	})

	return
}

func (q quorumMap) cleanExpired() {
	var expired []string

	for from, vote := range q {
		if vote.expired() {
			expired = append(expired, from)
		}
	}

	for _, e := range expired {
		delete(q, e)
	}
}
