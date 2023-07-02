package quorum

import (
	"context"
	"fmt"
	"log"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"

	"codeberg.org/snonux/gorum/internal/config"
	"codeberg.org/snonux/gorum/internal/vote"
)

type Quorum struct {
	conf config.Config
	// My own vote, sending to the partners
	myVote vote.Vote

	// From partners received votes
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

func (quo Quorum) Start(ctx context.Context) <-chan vote.Vote {
	ch := make(chan vote.Vote)

	interval := time.Second * time.Duration(quo.conf.LoopIntervalS)
	if vote.Expiry <= interval {
		log.Fatal("quorum: LoopIntervalS ", quo.conf.LoopIntervalS,
			" should be less than the vote expiry of ", vote.Expiry)
	}

	go func() {
		defer close(ch)

		var (
			myVote  vote.Vote
			changed bool
		)

		for {
			select {
			case <-time.After(interval):
				myVote, _ = quo.makeMyVote()
				log.Println("quorum: made my vote:", myVote)
				ch <- myVote
			case v := <-quo.voteCh:
				quo.vote(v)
				if myVote, changed = quo.makeMyVote(); changed {
					log.Println("quorum: changed my vote:", myVote)
					ch <- myVote
				}
			case <-ctx.Done():
				return
			}

			scoresStr, err := quo.persist()
			if err != nil {
				log.Println("quorum:", err)
				notifyError(quo.conf, err)
				continue
			}
			if changed {
				if err := notify(quo.conf, "GORUM: Quorum changed", scoresStr); err != nil {
					log.Println("quorum:", err)
				}
			}
		}
	}()

	return ch
}

func (quo Quorum) Vote(v vote.Vote) {
	log.Printf("quorum: queing vote %v", v)
	quo.voteCh <- v
}

func (quo Quorum) vote(v vote.Vote) {
	log.Printf("quorum: adding vote %v", v)
	quo.votes[v.FromID] = v
}

func (quo Quorum) scores() (scores []Score) {
	scoreMap := make(map[string]int)

	for _, vote := range quo.votes {
		if vote.Expired() {
			continue
		}
		for _, id := range vote.IDs {
			score := scoreMap[id]
			nodeNumber := quo.conf.NodeNumber(id)
			scoreMap[id] = score + 100 + (len(quo.conf.Nodes) - nodeNumber)
		}
	}

	for id, score_ := range scoreMap {
		scores = append(scores, Score{id, score_})
	}

	sort.Slice(scores, func(i, j int) bool {
		return scores[i].Value > scores[j].Value
	})

	return
}

func (quo *Quorum) str() string {
	scores := quo.scores()
	log.Println("quorum scores:", scores)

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

		sb.WriteString(" (node #")
		sb.WriteString(strconv.Itoa(quo.conf.NodeNumber(score.ID)))

		sb.WriteString(") with total score of ")
		sb.WriteString(strconv.Itoa(score.Value))

		sb.WriteString("\n")
	}

	return sb.String()
}

func (quo *Quorum) persist() (string, error) {
	scoresStr := quo.str()

	if _, err := os.Stat(quo.conf.StateDir); os.IsNotExist(err) {
		if err := os.MkdirAll(quo.conf.StateDir, 0755); err != nil {
			return scoresStr, err
		}
	}

	stateFile := fmt.Sprintf("%s/scores", quo.conf.StateDir)
	stateTmpFile := fmt.Sprintf("%s.tmp", stateFile)

	// TODO: Also create a "is_leader" marker file in the fs!
	fd, err := os.Create(stateTmpFile)
	if err != nil {
		return scoresStr, err
	}
	defer fd.Close()

	if _, err := fd.WriteString(scoresStr); err != nil {
		return scoresStr, err
	}

	if err := fd.Sync(); err != nil {
		return scoresStr, err
	}
	return scoresStr, os.Rename(stateTmpFile, stateFile)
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
