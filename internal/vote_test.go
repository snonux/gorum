package internal

import (
	"testing"
)

func TestVote(t *testing.T) {
	v := newVote("earth:334234", " foo bar baz bay\n")

	if v.from != "earth" {
		t.Errorf("Expected vote to come from earth but came from %s", v.from)
	}

	if len(v.ids) != 4 {
		t.Errorf("Expected vote length to be 4 but is %d", len(v.ids))
	}

	if v.ids[0] != "foo" {
		t.Errorf("Expected vote 1 to be foo but is %s", v.ids[0])
	}

	if v.ids[1] != "bar" {
		t.Errorf("Expected vote 2 to be bar but is %s", v.ids[1])
	}

	if v.ids[2] != "baz" {
		t.Errorf("Expected vote 3 to be baz but is %s", v.ids[2])
	}

	if v.ids[3] != "bay" {
		t.Errorf("Expected vote 3 to be bay but is %s", v.ids[3])
	}
}
