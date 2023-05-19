package internal

import (
	"testing"
	"time"
)

func TestScore(t *testing.T) {
	quorum := make(quorumMap)
	config := config{Participants: []string{"foo:1234", "bar:4321", "baz:3444"}}

	vote1 := newVote(config, "foo:334234", "foo bar\n")
	vote1.expiresAt = time.Now().Add(1 * time.Hour)
	quorum.vote(vote1)

	vote2 := newVote(config, "bar:334234", "bar baz\n")
	vote2.expiresAt = time.Now().Add(1 * time.Hour)
	quorum.vote(vote2)

	vote3_dup := newVote(config, "bar:33234", "bar baz\n")
	vote3_dup.expiresAt = time.Now().Add(1 * time.Hour)
	quorum.vote(vote3_dup)

	vote4 := newVote(config, "baz:334234", "foo bar baz\n")
	vote4.expiresAt = time.Now().Add(1 * time.Hour)
	quorum.vote(vote4)

	scores := quorum.score(config)
	if len(scores) != 3 {
		t.Errorf("Expected scores to be of length 3: %v", scores)
	}

	if scores[0].id != "bar" || scores[0].score != 3 {
		t.Errorf("Expected score[0] to be {bar,3}: %v", scores[0])
	}
}

func TestTieScore(t *testing.T) {
	addVotes := func(config config, quorum quorumMap) {
		vote1 := newVote(config, "foo:334234", "foo bar baz\n")
		vote1.expiresAt = time.Now().Add(1 * time.Hour)
		quorum.vote(vote1)

		vote2 := newVote(config, "bar:334234", "foo bar baz\n")
		vote2.expiresAt = time.Now().Add(1 * time.Hour)
		quorum.vote(vote2)

		vote3 := newVote(config, "baz:334234", "foo bar baz\n")
		vote3.expiresAt = time.Now().Add(1 * time.Hour)
		quorum.vote(vote3)
	}

	t.Run("First tie score test", func(t *testing.T) {
		quorum := make(quorumMap)
		// If it is a tie, the first particpant (here: "foo") will win.
		config := config{Participants: []string{"foo:1234", "bar:4321", "baz:3444"}}

		addVotes(config, quorum)
		scores := quorum.score(config)

		if len(scores) != 3 {
			t.Errorf("Expected scores to be of length 3: %v", scores)
		}
		if scores[0].id != "foo" || scores[0].score != 3 {
			t.Errorf("Expected score[0] to be {foo,3}: %v", scores[0])
		}

		winner, _ := quorum.winner(config)
		if winner != "foo" {
			t.Errorf("Expected the winner to be foo but is: %s", winner)
		}
	})

	t.Run("Second tie score test", func(t *testing.T) {
		quorum := make(quorumMap)
		// If it is a tie, the first particpant (here: "bar") will win.
		config := config{Participants: []string{"bar:1234", "foo:4321", "baz:3444"}}

		addVotes(config, quorum)
		scores := quorum.score(config)

		if len(scores) != 3 {
			t.Errorf("Expected scores to be of length 3: %v", scores)
		}
		if scores[0].id != "bar" || scores[0].score != 3 {
			t.Errorf("Expected score[0] to be {bar,3}: %v", scores[0])
		}

		winner, _ := quorum.winner(config)
		if winner != "bar" {
			t.Errorf("Expected the winner to be bar but is: %s", winner)
		}
	})
}

func TestCleanExpired(t *testing.T) {
	quorum := make(quorumMap)
	config := config{Participants: []string{"foo:1234", "bay:4321"}}

	vote1 := newVote(config, "foo:334234", " foo bar baz bay\n")
	vote1.expiresAt = time.Now().Add(1 * time.Hour)
	quorum.vote(vote1)

	vote2 := newVote(config, "bar:334234", " foo bar baz bay\n")
	vote2.expiresAt = time.Now()
	quorum.vote(vote2)

	if len(quorum) != 2 {
		t.Errorf("Expected to have two votes before expiry: %v", quorum)
	}

	quorum.cleanExpired()
	if len(quorum) != 1 {
		t.Errorf("Expected to have only one vote after expiry: %v", quorum)
	}
}
