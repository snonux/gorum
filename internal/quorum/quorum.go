package quorum

import (
	"fmt"
	"log"
	"sort"

	"codeberg.org/snonux/gorum/internal/config"
	"codeberg.org/snonux/gorum/internal/vote"
)

type Quorum map[string]vote.Vote

type Score struct {
	ID    string
	Value int
}

func (q Quorum) Vote(v vote.Vote) {
	log.Printf("Adding vote %v", v)
	q[v.From] = v
}

func (q Quorum) Winner(conf config.Config) (string, error) {
	scores := q.Score(conf)
	if len(scores) == 0 {
		return "", fmt.Errorf("unable to find a winner, empty score list")
	}
	return scores[0].ID, nil
}

func (q Quorum) Score(conf config.Config) (scores []Score) {
	scoreMap := make(map[string]int)

	for _, vote := range q {
		for _, id := range vote.IDs {
			score, _ := scoreMap[id]
			scoreMap[id] = score + 1
		}
	}

	for id, score_ := range scoreMap {
		scores = append(scores, Score{id, score_})
	}

	sort.Slice(scores, func(i, j int) bool {
		if scores[i].Value != scores[j].Value {
			return scores[i].Value > scores[j].Value
		}

		// Score tie, use participant number.
		i_, _ := conf.ParticipantNumber(scores[i].ID)
		j_, _ := conf.ParticipantNumber(scores[j].ID)
		return i_ < j_
	})

	return
}

func (q Quorum) CleanExpired() {
	var expired []string

	for from, vote := range q {
		if vote.Expired() {
			expired = append(expired, from)
		}
	}

	for _, e := range expired {
		delete(q, e)
	}
}
