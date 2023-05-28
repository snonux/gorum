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
	inCh  chan vote.Vote
}

type Score struct {
	ID    string
	Value int
}

func New(conf config.Config) Quorum {
	return Quorum{
		conf:  conf,
		votes: make(map[string]vote.Vote),
		inCh:  make(chan vote.Vote),
	}
}

func (quo Quorum) Start(ctx context.Context) chan string {
	ch := make(chan string, 1)

	go func() {
		defer close(ch)
		var lastWinner string

		for {
			select {
			case <-time.After(vote.Expiry):
				quo.deleteExpiredVotes()
			case vote := <-quo.inCh:
				quo.vote(vote)
				winner, err := quo.winner()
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

func (quo Quorum) Vote(v vote.Vote) {
	log.Printf("Queing vote %v", v)
	quo.inCh <- v
}

func (quo Quorum) vote(v vote.Vote) {
	log.Printf("Adding vote %v", v)
	quo.votes[v.From] = v
}

func (quo Quorum) winner() (string, error) {
	scores := quo.score()
	if len(scores) == 0 {
		return "", fmt.Errorf("unable to find a winner, empty score list")
	}
	return scores[0].ID, nil
}

func (quo Quorum) score() (scores []Score) {
	scoreMap := make(map[string]int)

	for _, vote := range quo.votes {
		if vote.Expired() {
			continue
		}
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
		i_, _ := quo.conf.ParticipantNumber(scores[i].ID)
		j_, _ := quo.conf.ParticipantNumber(scores[j].ID)
		return i_ < j_
	})

	return
}

func (quo Quorum) deleteExpiredVotes() {
	var expired []string

	for from, vote := range quo.votes {
		if vote.Expired() {
			expired = append(expired, from)
		}
	}

	for _, e := range expired {
		delete(quo.votes, e)
	}
}
