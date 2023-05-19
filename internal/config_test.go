package internal

import (
	"fmt"
	"net"
	"testing"
)

func TestStripPort(t *testing.T) {
	if "localhost" != stripPort("localhost:1234") {
		t.Errorf("Unable to split port from \"localhost:1234\"")
	}
}

func TestParticipantNumber(t *testing.T) {
	config := config{Participants: []string{"localhost:1234", "hamburger:4321"}}

	num, err := config.participantNumber("localhost")
	if err != nil {
		t.Errorf(err.Error())
	}
	if num != 0 {
		t.Errorf("localhost should be participant number 0 but is %d", num)
	}

	num, err = config.participantNumber("hamburger")
	if err != nil {
		t.Errorf(err.Error())
	}
	if num != 1 {
		t.Errorf("hamburger should be participant number 1 but is %d", num)
	}

	_, err = config.participantNumber("doener")
	if err == nil {
		t.Errorf("doener is not a participant")
	}
}

func TestIsParticipant(t *testing.T) {
	config := config{Participants: []string{"localhost:1234", "hamburger:4321"}}

	remoteAddr := "localhost:323232"
	if !config.isParticipant(remoteAddr) {
		t.Errorf("%s should be participant of %v", remoteAddr, config.Participants)
	}

	remoteAddr = "foo.zone:2345"
	if config.isParticipant(remoteAddr) {
		t.Errorf("%s should not be participant of %v", remoteAddr, config.Participants)
	}
}

func TestIsParticipantWithLookup(t *testing.T) {
	config := config{Participants: []string{"localhost:1234", "hamburger:4321"}}

	lookupIP := func(addr string) ([]net.IP, error) {
		switch addr {
		case "localhost":
			return []net.IP{{127, 0, 0, 1}}, nil
		case "hamburger":
			return []net.IP{{8, 8, 8, 8}}, nil
		default:
			return []net.IP{}, fmt.Errorf("Can't resolve %s", addr)
		}
	}

	remoteAddr := "127.0.0.1:323232"
	if !config.isParticipantWithLookup(remoteAddr, lookupIP) {
		t.Errorf("%s should be participant of %v", remoteAddr, config.Participants)
	}

	remoteAddr = "9.9.9.9:2345"
	if config.isParticipantWithLookup(remoteAddr, lookupIP) {
		t.Errorf("%s should not be participant of %v", remoteAddr, config.Participants)
	}
}
