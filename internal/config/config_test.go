package config

import (
	"fmt"
	"net"
	"testing"
)

func TestNodePriority(t *testing.T) {
	t.Parallel()
	conf, _ := New(WithNodes(
		Node{Hostname: "localhost", Port: 1234, Priority: 200},
		Node{Hostname: "hamburger", Port: 4321, Priority: 100}))

	num, _ := conf.NodePriority("localhost")
	if num != 200 {
		t.Errorf("localhost should have priority 200 but has %d", num)
	}
	num, _ = conf.NodePriority("hamburger")
	if num != 100 {
		t.Errorf("hamburger should have priority 100 but has %d", num)
	}
}

func TestIsNode(t *testing.T) {
	t.Parallel()
	conf, _ := New(WithNodes(
		Node{Hostname: "localhost", Port: 1234, Priority: 200},
		Node{Hostname: "hamburger", Port: 4321, Priority: 100}))

	remoteAddr := "localhost:323232"
	if !conf.IsNode(remoteAddr) {
		t.Errorf("%s should be node of %v", remoteAddr, conf.Nodes)
	}
	remoteAddr = "foo.zone:2345"
	if conf.IsNode(remoteAddr) {
		t.Errorf("%s should not be node of %v", remoteAddr, conf.Nodes)
	}
}

func TestIsNodeWithLookup(t *testing.T) {
	t.Parallel()
	conf, _ := New(WithNodes(
		Node{Hostname: "localhost", Port: 1234, Priority: 200},
		Node{Hostname: "hamburger", Port: 4321, Priority: 100}))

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
	if !conf.IsNodeWithLookup(remoteAddr, lookupIP) {
		t.Errorf("%s should be node of %v", remoteAddr, conf.Nodes)
	}

	remoteAddr = "9.9.9.9:2345"
	if conf.IsNodeWithLookup(remoteAddr, lookupIP) {
		t.Errorf("%s should not be node of %v", remoteAddr, conf.Nodes)
	}
}
