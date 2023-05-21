package utils

import (
	"testing"
)

func TestStripPort(t *testing.T) {
	if "localhost" != StripPort("localhost:1234") {
		t.Errorf("Unable to split port from \"localhost:1234\"")
	}
}
