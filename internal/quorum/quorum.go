package quorum

import (
	"context"
	"log"
	"sort"
	"strconv"
	"strings"
	"time"

	"git.buetow.org/gorum/internal/config"
	"git.buetow.org/gorum/internal/vote"
)

type Quorum struct {
	conf config.Config
	// My own vote, sending to the partners
	myVote vote.Vote
	// Last score sent to the notifier, empty without any votes
	score string

	// From partners received votes
	voteCh chan vote.Vote
	votes  map[string]vote.Vote
}

func New(conf config.Config) Quorum {
	return Quorum{
		conf:   conf,
		votes:  make(map[string]vote.Vote),
		voteCh: make(chan vote.Vote),
	}
}

func (quo Quorum) Start(ctx context.Context) (<-chan vote.Vote, <-chan string) {
	voteCh := make(chan vote.Vote)
	scoreCh := make(chan string)

	// Check the seconds, as a large LoopIntervalS overflows the duration.
	if quo.conf.LoopIntervalS <= 0 || vote.Expiry.Seconds() <= float64(quo.conf.LoopIntervalS) {
		log.Fatal("quorum: LoopIntervalS ", quo.conf.LoopIntervalS,
			" should be greater than 0 and less than the vote expiry of ", vote.Expiry)
	}
	interval := time.Second * time.Duration(quo.conf.LoopIntervalS)

	go func() {
		defer close(voteCh)
		defer close(scoreCh)

		// Not time.After: every incoming vote would restart it, and my own vote
		// could then expire at the partners before they get the next one.
		ticker := time.NewTicker(interval)
		defer ticker.Stop()

		var (
			myVote  vote.Vote
			changed bool
		)

		for {
			select {
			case <-ticker.C:
				myVote, _ = quo.makeMyVote()
				log.Println("quorum: made my vote:", myVote)
				voteCh <- myVote
			case v := <-quo.voteCh:
				quo.vote(v)
				if myVote, changed = quo.makeMyVote(); changed {
					log.Println("quorum: changed my vote:", myVote)
					voteCh <- myVote
				}
			case <-ctx.Done():
				return
			}

			if score, changed := quo.makeScore(); changed {
				scoreCh <- score
			}
		}
	}()

	return voteCh, scoreCh
}

func (quo Quorum) Vote(v vote.Vote) {
	log.Printf("quorum: queing vote %v", v)
	quo.voteCh <- v
}

func (quo Quorum) vote(v vote.Vote) {
	log.Printf("quorum: adding vote %v", v)
	quo.votes[v.FromID] = v
}

func (quo Quorum) scores() (scores Scores) {
	scoreMap := make(map[string]int)

	for _, vote := range quo.votes {
		if vote.Expired() {
			continue
		}
		for _, id := range vote.IDs {
			score := scoreMap[id]
			priority, err := quo.conf.NodePriority(id)
			if err != nil {
				log.Println(err)
				scoreMap[id] = score
				continue
			}
			scoreMap[id] = 10*score + priority
		}
	}

	for id, score_ := range scoreMap {
		scores = append(scores, Score{id, score_, time.Now()})
	}

	// Order ties by ID. Otherwise they would keep the random order of the map
	// iteration, and an unchanged score would look like a changed one.
	sort.Slice(scores, func(i, j int) bool {
		if scores[i].Value == scores[j].Value {
			return scores[i].ID < scores[j].ID
		}
		return scores[i].Value > scores[j].Value
	})

	return
}

func (quo *Quorum) strs() string {
	scores := quo.scores()
	log.Println("quorum scores:", scores)
	// The error only means that there are no scores, which is already logged above.
	if winner, err := scores.Winner(); err == nil {
		log.Println("the winner is", winner.ID)
	}

	var sb strings.Builder

	for i, score := range scores {
		sb.WriteString("At position ")
		sb.WriteString(strconv.Itoa(i + 1))

		if score.ID == quo.conf.MyID {
			sb.WriteString(" is current node ")
		} else {
			sb.WriteString(" is partner node ")
		}
		sb.WriteString(score.ID)

		sb.WriteString(" (priority ")
		priority, _ := quo.conf.NodePriority(score.ID)
		sb.WriteString(strconv.Itoa(priority))

		sb.WriteString(") with total score of ")
		sb.WriteString(strconv.Itoa(score.Value))

		sb.WriteString("\n")
	}

	return sb.String()
}

// makeScore returns the score and whether it changed since the last call. A
// change of my own vote doesn't tell this, as the score also changes when a live
// node votes for other IDs.
func (quo *Quorum) makeScore() (string, bool) {
	newScore := quo.strs()
	if quo.score == newScore {
		return quo.score, false
	}

	quo.score = newScore
	return quo.score, true
}

func (quo *Quorum) makeMyVote() (vote.Vote, bool) {
	newVote, err := quo.expireOldVotes()
	if err != nil {
		log.Println("quorum:", err)
		return quo.myVote, false
	}

	if quo.myVote.Equal(newVote) {
		return quo.myVote, false
	}

	quo.myVote = newVote
	return quo.myVote, true
}

func (quo Quorum) expireOldVotes() (vote.Vote, error) {
	var expired []string
	var live []string

	for fromNode, vote := range quo.votes {
		if vote.Expired() {
			log.Println("quorum: vote", vote, "from node", fromNode, "expired!")
			expired = append(expired, fromNode)
			continue
		}
		live = append(live, fromNode)
	}

	for _, e := range expired {
		delete(quo.votes, e)
	}

	return vote.New(quo.conf, live...)
}
