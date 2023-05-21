package quorum

import (
	"testing"
	"time"

	"codeberg.org/snonux/gorum/internal/config"
	"codeberg.org/snonux/gorum/internal/vote"
)

func TestScore(t *testing.T) {
	quo := make(Quorum)
	conf := config.Config{Participants: []string{"foo:1234", "bar:4321", "baz:3444"}}

	vote1 := vote.New(conf, "foo:334234", "foo bar\n")
	vote1.ExpiresAt = time.Now().Add(1 * time.Hour)
	quo.Vote(vote1)

	vote2 := vote.New(conf, "bar:334234", "bar baz\n")
	vote2.ExpiresAt = time.Now().Add(1 * time.Hour)
	quo.Vote(vote2)

	vote3_dup := vote.New(conf, "bar:33234", "bar baz\n")
	vote3_dup.ExpiresAt = time.Now().Add(1 * time.Hour)
	quo.Vote(vote3_dup)

	vote4 := vote.New(conf, "baz:334234", "foo bar baz\n")
	vote4.ExpiresAt = time.Now().Add(1 * time.Hour)
	quo.Vote(vote4)

	scores := quo.Score(conf)
	if len(scores) != 3 {
		t.Errorf("Expected scores to be of length 3: %v", scores)
	}

	if scores[0].ID != "bar" || scores[0].Value != 3 {
		t.Errorf("Expected score[0] to be {bar,3}: %v", scores[0])
	}
}

func TestTieScore(t *testing.T) {
	addVotes := func(conf config.Config, quo Quorum) {
		vote1 := vote.New(conf, "foo:334234", "foo bar baz\n")
		vote1.ExpiresAt = time.Now().Add(1 * time.Hour)
		quo.Vote(vote1)

		vote2 := vote.New(conf, "bar:334234", "foo bar baz\n")
		vote2.ExpiresAt = time.Now().Add(1 * time.Hour)
		quo.Vote(vote2)

		vote3 := vote.New(conf, "baz:334234", "foo bar baz\n")
		vote3.ExpiresAt = time.Now().Add(1 * time.Hour)
		quo.Vote(vote3)
	}

	t.Run("First tie score test", func(t *testing.T) {
		quo := make(Quorum)
		// If it is a tie, the first particpant (here: "foo") will win.
		conf := config.Config{Participants: []string{"foo:1234", "bar:4321", "baz:3444"}}

		addVotes(conf, quo)
		scores := quo.Score(conf)

		if len(scores) != 3 {
			t.Errorf("Expected scores to be of length 3: %v", scores)
		}
		if scores[0].ID != "foo" || scores[0].Value != 3 {
			t.Errorf("Expected score[0] to be {foo,3}: %v", scores[0])
		}

		winner, _ := quo.Winner(conf)
		if winner != "foo" {
			t.Errorf("Expected the winner to be foo but is: %s", winner)
		}
	})

	t.Run("Second tie score test", func(t *testing.T) {
		quo := make(Quorum)
		// If it is a tie, the first particpant (here: "bar") will win.
		conf := config.Config{Participants: []string{"bar:1234", "foo:4321", "baz:3444"}}

		addVotes(conf, quo)
		scores := quo.Score(conf)

		if len(scores) != 3 {
			t.Errorf("Expected scores to be of length 3: %v", scores)
		}
		if scores[0].ID != "bar" || scores[0].Value != 3 {
			t.Errorf("Expected score[0] to be {bar,3}: %v", scores[0])
		}

		winner, _ := quo.Winner(conf)
		if winner != "bar" {
			t.Errorf("Expected the winner to be bar but is: %s", winner)
		}
	})
}

func TestCleanExpired(t *testing.T) {
	quo := make(Quorum)
	conf := config.Config{Participants: []string{"foo:1234", "bay:4321"}}

	vote1 := vote.New(conf, "foo:334234", " foo bar baz bay\n")
	vote1.ExpiresAt = time.Now().Add(1 * time.Hour)
	quo.Vote(vote1)

	vote2 := vote.New(conf, "bar:334234", " foo bar baz bay\n")
	vote2.ExpiresAt = time.Now()
	quo.Vote(vote2)

	if len(quo) != 2 {
		t.Errorf("Expected to have two votes before expiry: %v", quo)
	}

	quo.CleanExpired()
	if len(quo) != 1 {
		t.Errorf("Expected to have only one vote after expiry: %v", quo)
	}
}
