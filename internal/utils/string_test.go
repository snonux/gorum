package utils

import (
	"testing"
)

func TestStripPort(t *testing.T) {
	t.Parallel()
	if "localhost" != StripPort("localhost:1234") {
		t.Errorf("unable to split port from \"localhost:1234\"")
	}
}
