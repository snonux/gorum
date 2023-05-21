package internal

import (
	"testing"
	"time"

	"codeberg.org/snonux/gorum/internal/config"
)

func TestVote(t *testing.T) {
	conf := config.Config{Participants: []string{"foo:1234", "bay:4321"}}
	v := newVote(conf, "earth:334234", " foo bar baz bay\n")

	if v.from != "earth" {
		t.Errorf("Expected vote to come from earth but came from %s", v.from)
	}

	if len(v.ids) != 2 {
		t.Errorf("Expected vote length to be 2 but is %d", len(v.ids))
	}

	if v.ids[0] != "foo" {
		t.Errorf("Expected vote 1 to be foo but is %s", v.ids[0])
	}

	if v.ids[1] != "bay" {
		t.Errorf("Expected vote 2 to be bay but is %s", v.ids[1])
	}
}

func TestVoteExpiry(t *testing.T) {
	conf := config.Config{Participants: []string{"foo:1234", "bay:4321"}}
	v := newVote(conf, "earth:334234", " foo bar baz bay\n")

	// Set expiry 1h into the future
	v.expiresAt = time.Now().Add(1 * time.Hour)
	if v.expired() {
		t.Errorf("Didn't expect vote to be expired")
	}

	// Set expiry to now
	v.expiresAt = time.Now()
	if !v.expired() {
		t.Errorf("Expected vote to be expired")
	}
}
