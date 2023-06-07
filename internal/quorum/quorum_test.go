package quorum

import (
	"testing"
	"time"

	"codeberg.org/snonux/gorum/internal/config"
	"codeberg.org/snonux/gorum/internal/vote"
)

func TestScore(t *testing.T) {
	var (
		conf = config.Config{Nodes: []string{"foo:1234", "bar:4321", "baz:3444"}}
		quo  = New(conf)
	)

	vote1 := vote.New(conf, "foo foo bar\n")
	vote1.ExpiresAt = time.Now().Add(1 * time.Hour)
	quo.vote(vote1)

	vote2 := vote.New(conf, "bar bar baz\n")
	vote2.ExpiresAt = time.Now().Add(1 * time.Hour)
	quo.vote(vote2)

	vote3_dup := vote.New(conf, "bar bar baz\n")
	vote3_dup.ExpiresAt = time.Now().Add(1 * time.Hour)
	quo.vote(vote3_dup)

	vote4 := vote.New(conf, "baz foo bar baz\n")
	vote4.ExpiresAt = time.Now().Add(1 * time.Hour)
	quo.vote(vote4)

	scores := quo.score()
	if len(scores) != 3 {
		t.Errorf("Expected scores to be of length 3: %v", scores)
	}

	if scores[0].ID != "bar" || scores[0].Value != 3 {
		t.Errorf("Expected score[0] to be {bar,3}: %v", scores[0])
	}
}

func TestTieScore(t *testing.T) {
	addVotes := func(conf config.Config, quo Quorum) {
		vote1 := vote.New(conf, "foo foo bar baz\n")
		vote1.ExpiresAt = time.Now().Add(1 * time.Hour)
		quo.vote(vote1)

		vote2 := vote.New(conf, "bar foo bar baz\n")
		vote2.ExpiresAt = time.Now().Add(1 * time.Hour)
		quo.vote(vote2)

		vote3 := vote.New(conf, "baz foo bar baz\n")
		vote3.ExpiresAt = time.Now().Add(1 * time.Hour)
		quo.vote(vote3)
	}

	t.Run("First tie score test", func(t *testing.T) {
		// If it is a tie, the first particpant (here: "foo") will win.
		var (
			conf = config.Config{Nodes: []string{"foo:1234", "bar:4321", "baz:3444"}}
			quo  = New(conf)
		)

		addVotes(conf, quo)
		scores := quo.score()

		if len(scores) != 3 {
			t.Errorf("Expected scores to be of length 3: %v", scores)
		}
		if scores[0].ID != "foo" || scores[0].Value != 3 {
			t.Errorf("Expected score[0] to be {foo,3}: %v", scores[0])
		}

		winner := scores[0].ID
		if winner != "foo" {
			t.Errorf("Expected the winner to be foo but is: %s", winner)
		}
	})

	t.Run("Second tie score test", func(t *testing.T) {
		// If it is a tie, the first particpant (here: "bar") will win.
		var (
			conf = config.Config{Nodes: []string{"bar:1234", "foo:4321", "baz:3444"}}
			quo  = New(conf)
		)

		addVotes(conf, quo)
		scores := quo.score()

		if len(scores) != 3 {
			t.Errorf("Expected scores to be of length 3: %v", scores)
		}
		if scores[0].ID != "bar" || scores[0].Value != 3 {
			t.Errorf("Expected score[0] to be {bar,3}: %v", scores[0])
		}

		winner := scores[0].ID
		if winner != "bar" {
			t.Errorf("Expected the winner to be bar but is: %s", winner)
		}
	})
}

func TestExpire(t *testing.T) {
	var (
		conf = config.Config{Nodes: []string{"foo:1234", "bay:4321"}}
		quo  = New(conf)
	)

	vote1 := vote.New(conf, " foo bar baz bay\n")
	vote1.ExpiresAt = time.Now().Add(1 * time.Hour)
	quo.vote(vote1)

	vote2 := vote.New(conf, " bay foo bar baz\n")
	vote2.ExpiresAt = time.Now()
	quo.vote(vote2)

	if len(quo.votes) != 2 {
		t.Errorf("Expected to have two votes before expiry: %v", quo)
	}

	liveNodes := quo.deleteExpiredVotes()
	if len(quo.votes) != 1 {
		t.Errorf("Expected to have one vote after expiry: %v", quo)
	}

	if len(liveNodes) != 1 {
		t.Errorf("Expected to have one live node after expiry: %v", quo)
	}

	if liveNodes[0] != "foo" {
		t.Errorf("Expected 'foo' to be the live node, but got : %v", liveNodes[0])
	}
}

func TestLiveNodes(t *testing.T) {
	var (
		conf = config.Config{Nodes: []string{"foo:1234", "bay:4321"}}
		quo  = New(conf)
	)

	vote1 := vote.New(conf, " foo bar baz bay\n")
	vote1.ExpiresAt = time.Now().Add(1 * time.Hour)
	quo.vote(vote1)

	vote2 := vote.New(conf, " bay foo bar baz\n")
	vote2.ExpiresAt = time.Now().Add(1 * time.Hour)
	quo.vote(vote2)

	if liveNodes, changed := quo.liveNodes(); !changed {
		t.Errorf("Expected live node list to be changed: %v", liveNodes)
	}

	t.Log(quo.prevLiveNodes)
	if liveNodes, changed := quo.liveNodes(); changed {
		t.Log(quo.prevLiveNodes)
		t.Errorf("Expected live node list not to be changed: %v", liveNodes)
	}
}
