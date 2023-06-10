package quorum

import (
	"context"
	"log"
	"sort"
	"time"

	"codeberg.org/snonux/gorum/internal/config"
	"codeberg.org/snonux/gorum/internal/vote"
)

type Quorum struct {
	conf          config.Config
	prevLiveNodes []string

	voteCh chan vote.Vote
	votes  map[string]vote.Vote
}

type Score struct {
	ID    string
	Value int
}

func New(conf config.Config) Quorum {
	return Quorum{
		conf:   conf,
		votes:  make(map[string]vote.Vote),
		voteCh: make(chan vote.Vote),
	}
}

func (quo Quorum) Start(ctx context.Context) <-chan []string {
	liveNodesCh := make(chan []string)

	go func() {
		defer close(liveNodesCh)

		for {
			select {
			case <-time.After(vote.Expiry):
				if liveNodes, changed := quo.liveNodes(); changed {
					quo.score()
					liveNodesCh <- liveNodes
				}
			case vote := <-quo.voteCh:
				quo.vote(vote)
				if liveNodes, changed := quo.liveNodes(); changed {
					liveNodesCh <- liveNodes
				}
				quo.score()
			case <-ctx.Done():
				return
			}
		}
	}()

	return liveNodesCh
}

func (quo Quorum) Vote(v vote.Vote) {
	log.Printf("quorum: queing vote %v", v)
	quo.voteCh <- v
}

func (quo Quorum) vote(v vote.Vote) {
	log.Printf("quorum: adding vote %v", v)
	quo.votes[v.FromID] = v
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

		// Score tie, use node number.
		i_, _ := quo.conf.NodeNumber(scores[i].ID)
		j_, _ := quo.conf.NodeNumber(scores[j].ID)
		return i_ < j_
	})

	log.Println("quorum: scores are ", scores)
	return
}

func (quo *Quorum) liveNodes() ([]string, bool) {
	newLiveNodes := quo.deleteExpiredVotes()
	defer func() { quo.prevLiveNodes = newLiveNodes }()

	if len(newLiveNodes) != len(quo.prevLiveNodes) {
		return newLiveNodes, true
	}

	for _, x := range newLiveNodes {
		var found bool
		for _, y := range quo.prevLiveNodes {
			if x == y {
				found = true
				break
			}
		}
		if !found {
			return newLiveNodes, true
		}
	}

	return newLiveNodes, false
}

func (quo Quorum) deleteExpiredVotes() (liveNodes []string) {
	var expired []string

	for fromNode, vote := range quo.votes {
		if vote.Expired() {
			expired = append(expired, fromNode)
			continue
		}
		liveNodes = append(liveNodes, fromNode)
	}

	for _, e := range expired {
		delete(quo.votes, e)
	}

	return
}
