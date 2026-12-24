package quorum

import (
	"context"
	"log"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"testing"
	"time"

	"git.buetow.org/gorum/internal/config"
	"git.buetow.org/gorum/internal/vote"
)

var inOneHour = time.Now().Add(1 * time.Hour)

func TestScore(t *testing.T) {
	t.Parallel()

	conf, _ := config.New(config.WithNodes(
		config.Node{Hostname: "foo", Port: 1234, Priority: 3},
		config.Node{Hostname: "bar", Port: 4321, Priority: 2},
		config.Node{Hostname: "baz", Port: 3444, Priority: 1}))

	quo := New(conf)

	vote1, _ := vote.New(conf, "foo", "bar")
	vote1.FromID = "foo"
	vote1.ExpiresAt = inOneHour
	quo.vote(vote1)

	vote2, _ := vote.New(conf, "bar", "baz")
	vote2.FromID = "bar"
	vote2.ExpiresAt = inOneHour
	quo.vote(vote2)

	vote3_dup, _ := vote.New(conf, "bar", "baz")
	vote3_dup.FromID = "bar"
	vote3_dup.ExpiresAt = inOneHour
	quo.vote(vote3_dup)

	vote4, _ := vote.New(conf, "foo", "bar", "baz")
	vote4.FromID = "baz"
	vote4.ExpiresAt = inOneHour
	quo.vote(vote4)

	scores := quo.scores()
	if len(scores) != 3 {
		t.Errorf("Expected scores to be of length 3: %v", scores)
	}

	t.Log(scores)
	if scores[0].ID != "bar" || scores[0].Value != 222 {
		t.Errorf("Expected score[0] to be {bar,222}: %v", scores[0])
	}

	winner, _ := scores.Winner()
	if winner.ID != "bar" {
		t.Errorf("expectted bar to be the winner, but the winner is %s", winner.ID)
	}
}

func TestTieScore(t *testing.T) {
	addVotes := func(conf config.Config, quo Quorum) {
		vote1, _ := vote.New(conf, "foo", "bar", "baz")
		vote1.FromID = "foo"
		vote1.ExpiresAt = inOneHour
		quo.vote(vote1)

		vote2, _ := vote.New(conf, "foo", "bar", "baz")
		vote2.FromID = "bar"
		vote2.ExpiresAt = inOneHour
		quo.vote(vote2)

		vote3, _ := vote.New(conf, "foo", "bar", "baz")
		vote3.FromID = "baz"
		vote3.ExpiresAt = inOneHour
		quo.vote(vote3)
	}

	t.Run("First tie score test", func(t *testing.T) {
		// If it is a tie, the particpant with the highest prio (here: "foo") will win.
		conf, _ := config.New(config.WithNodes(
			config.Node{Hostname: "foo", Port: 1234, Priority: 3},
			config.Node{Hostname: "bar", Port: 4321, Priority: 2},
			config.Node{Hostname: "baz", Port: 3444, Priority: 1}))
		quo := New(conf)

		addVotes(conf, quo)
		scores := quo.scores()
		t.Log("scores", scores)

		if len(scores) != 3 {
			t.Errorf("Expected scores to be of length 3: %v", scores)
		}
		if scores[0].ID != "foo" || scores[0].Value != 333 {
			t.Errorf("Expected score[0] to be {foo,333}: %v", scores[0])
		}

		winner := scores[0].ID
		if winner != "foo" {
			t.Errorf("Expected the winner to be foo but is: %s", winner)
		}
	})

	t.Run("Second tie score test", func(t *testing.T) {
		// If it is a tie, the particpant with the highest prio (here: "bar") will win.
		conf, _ := config.New(config.WithNodes(
			config.Node{Hostname: "bar", Port: 1234, Priority: 3},
			config.Node{Hostname: "foo", Port: 4321, Priority: 2},
			config.Node{Hostname: "baz", Port: 3444, Priority: 1}))
		quo := New(conf)

		addVotes(conf, quo)
		scores := quo.scores()

		if len(scores) != 3 {
			t.Errorf("Expected scores to be of length 3: %v", scores)
		}
		if scores[0].ID != "bar" || scores[0].Value != 333 {
			t.Errorf("Expected score[0] to be {bar,333}: %v", scores[0])
		}

		winner := scores[0].ID
		if winner != "bar" {
			t.Errorf("Expected the winner to be bar but is: %s", winner)
		}
	})
}

func TestExpire(t *testing.T) {
	conf, _ := config.New(config.WithNodes(
		config.Node{Hostname: "foo", Port: 1234, Priority: 3},
		config.Node{Hostname: "bar", Port: 4321, Priority: 2},
		config.Node{Hostname: "bay", Port: 2212, Priority: 1}))
	quo := New(conf)

	vote1, _ := vote.New(conf, "bar", "baz", "bay")
	vote1.FromID = "foo"
	vote1.ExpiresAt = inOneHour
	quo.vote(vote1)

	vote2, _ := vote.New(conf, "foo", "bar", "baz")
	vote2.FromID = "bar"
	vote2.ExpiresAt = time.Now()
	quo.vote(vote2)

	if len(quo.votes) != 2 {
		t.Errorf("Expected to have two votes before expiry: %v", quo)
	}

	newVote, _ := quo.expireOldVotes()
	if len(quo.votes) != 1 {
		t.Errorf("Expected to have one vote after expiry: %v", quo)
	}

	if len(newVote.IDs) != 1 {
		t.Errorf("Expected to have one live node after expiry: %v", quo)
	}

	if newVote.IDs[0] != "foo" {
		t.Errorf("Expected 'foo' to be the live node, but got : %v", newVote.IDs[0])
	}
}

func TestLiveNodes(t *testing.T) {
	conf, _ := config.New(config.WithNodes(
		config.Node{Hostname: "foo", Port: 1234, Priority: 3},
		config.Node{Hostname: "bay", Port: 4321, Priority: 1}))
	quo := New(conf)

	vote1, _ := vote.New(conf, "bar", "baz", "bay")
	vote1.ExpiresAt = inOneHour
	quo.vote(vote1)

	vote2, _ := vote.New(conf, "foo", "bar", "baz")
	vote2.ExpiresAt = inOneHour
	quo.vote(vote2)

	if newVote, changed := quo.makeMyVote(); !changed {
		t.Errorf("Expected live node list to be changed: %v", newVote)
	}

	if newVote, changed := quo.makeMyVote(); changed {
		t.Errorf("Expected live node list not to be changed: %v", newVote)
	}
}

// TestLogWinner captures the global logger, so it must not run in parallel.
func TestLogWinner(t *testing.T) {
	conf, _ := config.New(config.WithNodes(
		config.Node{Hostname: "foo", Port: 1234, Priority: 1},
		config.Node{Hostname: "bar", Port: 4321, Priority: 2}))
	quo := New(conf)

	logged := func() string {
		var sb strings.Builder
		out := log.Writer()
		log.SetOutput(&sb)
		quo.strs()
		log.SetOutput(out)
		return sb.String()
	}

	if got := logged(); strings.Contains(got, "winner") {
		t.Errorf("Expected no winner of an empty score, got log:\n%s", got)
	}

	quo.vote(vote.Vote{FromID: "peer", IDs: []string{"foo", "bar"}, ExpiresAt: inOneHour})
	if got := logged(); !strings.HasSuffix(got, "the winner is bar\n") {
		t.Errorf("Expected bar to be logged as the winner, got log:\n%s", got)
	}
}

// startQuorum starts a quorum of two nodes with the same priority, ticking every
// second. It returns a function to vote as "peer", and a function to wait up to
// two ticks for the next published score.
func startQuorum(t *testing.T) (func(time.Duration, ...string), func() (string, bool)) {
	t.Helper()

	conf, _ := config.New(config.WithMyID("me"), config.WithNodes(
		config.Node{Hostname: "foo", Port: 1234, Priority: 1},
		config.Node{Hostname: "bar", Port: 4321, Priority: 1}))
	conf.LoopIntervalS = 1

	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)

	quo := New(conf)
	voteCh, scoreCh := quo.Start(ctx)
	go func() {
		// The quorum blocks until its own votes are read.
		for range voteCh {
		}
	}()

	peerVote := func(expiry time.Duration, ids ...string) {
		quo.Vote(vote.Vote{FromID: "peer", IDs: ids, ExpiresAt: time.Now().Add(expiry)})
	}
	nextScore := func() (string, bool) {
		select {
		case score := <-scoreCh:
			return score, true
		case <-time.After(2 * time.Second):
			return "", false
		}
	}

	return peerVote, nextScore
}

func TestStartScoreAfterExpiry(t *testing.T) {
	t.Parallel()
	peerVote, nextScore := startQuorum(t)

	peerVote(500*time.Millisecond, "foo")
	if score, _ := nextScore(); score == "" {
		t.Fatal("Expected a score before the vote expires")
	}

	// Only the tick can notice this, as no other vote comes in.
	if score, published := nextScore(); !published || score != "" {
		t.Errorf("Expected an empty score after the vote expired, got %q (published: %v)",
			score, published)
	}
}

func TestStartScoreAfterChangedRanking(t *testing.T) {
	t.Parallel()
	peerVote, nextScore := startQuorum(t)

	peerVote(time.Hour, "foo")
	if score, _ := nextScore(); !strings.HasPrefix(score, "At position 1 is partner node foo ") {
		t.Fatalf("Expected foo to be at position 1, got %q", score)
	}

	// The peer stays live, so this does not change my own vote.
	peerVote(time.Hour, "bar")
	if score, published := nextScore(); !strings.HasPrefix(score, "At position 1 is partner node bar ") {
		t.Errorf("Expected bar to be at position 1, got %q (published: %v)", score, published)
	}
}

func TestStartNoScoreWithoutChange(t *testing.T) {
	t.Parallel()
	peerVote, nextScore := startQuorum(t)

	// Both nodes tie, so an unstable order would look like a changed score.
	peerVote(time.Hour, "foo", "bar")
	if score, _ := nextScore(); strings.Count(score, "\n") != 2 {
		t.Fatalf("Expected a score with two nodes, got %q", score)
	}

	go func() {
		for i := 0; i < 100; i++ {
			peerVote(time.Hour, "foo", "bar")
		}
	}()
	if score, published := nextScore(); published {
		t.Errorf("Expected no score as nothing changed, got %q", score)
	}
}

func TestStartVotesDespiteIncomingVotes(t *testing.T) {
	t.Parallel()

	conf, _ := config.New(config.WithMyID("me"))
	conf.LoopIntervalS = 1
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	quo := New(conf)
	voteCh, _ := quo.Start(ctx)

	// The peer votes more often than the quorum ticks. It votes for no node, so
	// there is no score to read.
	go func() {
		for ctx.Err() == nil {
			quo.Vote(vote.Vote{FromID: "peer", ExpiresAt: inOneHour})
			time.Sleep(300 * time.Millisecond)
		}
	}()

	// The new peer causes my first vote, but only a tick causes the second.
	for i := 1; i <= 2; i++ {
		select {
		case <-voteCh:
		case <-time.After(2 * time.Second):
			t.Fatalf("Expected my vote number %d within two ticks", i)
		}
	}
}

// TestStartInterval runs itself in a new process for every interval, as Start
// ends the process if the interval is invalid.
func TestStartInterval(t *testing.T) {
	if loopIntervalS := os.Getenv("TEST_LOOP_INTERVAL_S"); loopIntervalS != "" {
		conf, _ := config.New()
		conf.LoopIntervalS, _ = strconv.ParseInt(loopIntervalS, 10, 64)
		New(conf).Start(context.Background())
		// The ticker would panic in a goroutine, and Start doesn't wait for it.
		time.Sleep(100 * time.Millisecond)
		return
	}
	t.Parallel()

	for loopIntervalS, valid := range map[string]bool{
		"-1":                false,
		"10":                true,  // The default, and the longest valid interval
		"11":                false, // The vote expiry
		"9223372037":        false, // Overflows to a negative duration
		"36028797018963968": false, // Overflows to a duration of 0
		"18446744074":       false, // Overflows to 290ms, which looks valid
	} {
		t.Run(loopIntervalS, func(t *testing.T) {
			cmd := exec.Command(os.Args[0], "-test.run=^TestStartInterval$")
			cmd.Env = append(os.Environ(), "TEST_LOOP_INTERVAL_S="+loopIntervalS)
			out, err := cmd.CombinedOutput()

			rejected := strings.Contains(string(out), "quorum: LoopIntervalS "+loopIntervalS+" should be ")
			if rejected == valid || (err == nil) != valid {
				t.Errorf("Expected valid to be %v, got error %v and output:\n%s", valid, err, out)
			}
		})
	}
}
