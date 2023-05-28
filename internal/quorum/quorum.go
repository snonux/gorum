package quorum

import (
	"context"
	"fmt"
	"log"
	"sort"
	"time"

	"codeberg.org/snonux/gorum/internal/config"
	"codeberg.org/snonux/gorum/internal/vote"
)

type Quorum struct {
	conf  config.Config
	votes map[string]vote.Vote
}

type Score struct {
	ID    string
	Value int
}

func New(conf config.Config) Quorum {
	return Quorum{
		conf:  conf,
		votes: make(map[string]vote.Vote),
	}
}

func (q Quorum) Start(ctx context.Context) chan string {
	ch := make(chan string, 1)

	go func() {
		defer close(ch)
		var lastWinner string

		for {
			select {
			case <-time.After(vote.Expiry):
				q.deleteExpiredVotes()
				winner, err := q.winner()
				if err != nil {
					log.Println(err)
					continue
				}
				if lastWinner == winner {
					continue
				}
				lastWinner = winner

				// Remove current channel entry, and update with new winner
				select {
				case <-ch:
				default:
				}
				ch <- winner

			case <-ctx.Done():
				return
			}
		}
	}()

	return ch
}

func (q Quorum) Vote(v vote.Vote) {
	log.Printf("Adding vote %v", v)
	q.votes[v.From] = v
}

func (q Quorum) winner() (string, error) {
	scores := q.score()
	if len(scores) == 0 {
		return "", fmt.Errorf("unable to find a winner, empty score list")
	}
	return scores[0].ID, nil
}

func (q Quorum) score() (scores []Score) {
	scoreMap := make(map[string]int)

	for _, vote := range q.votes {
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
		i_, _ := q.conf.ParticipantNumber(scores[i].ID)
		j_, _ := q.conf.ParticipantNumber(scores[j].ID)
		return i_ < j_
	})

	return
}

func (q Quorum) deleteExpiredVotes() {
	var expired []string

	for from, vote := range q.votes {
		if vote.Expired() {
			expired = append(expired, from)
		}
	}

	for _, e := range expired {
		delete(q.votes, e)
	}
}
