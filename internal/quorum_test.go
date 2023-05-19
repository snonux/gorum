package internal

import (
	"testing"
	"time"
)

func TestCleanExpired(t *testing.T) {
	quorum := make(quorumMap)
	config := config{Participants: []string{"foo:1234", "bay:4321"}}

	vote1 := newVote(config, "earth:334234", " foo bar baz bay\n")
	vote1.expiresAt = time.Now().Add(1 * time.Hour)
	quorum.vote(vote1)

	vote2 := newVote(config, "bay:334234", " foo bar baz bay\n")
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
