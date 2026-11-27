package pairingtest

import (
	"context"
	"strings"
	"testing"

	"github.com/psanford/wormhole-william/rendezvous/rendezvousservertest"
)

func TestLoopbackEndpointOnly(t *testing.T) {
	for _, endpoint := range []string{"", "ws://relay.magic-wormhole.io:4000/v1", "ws://192.168.1.3:4000/v1", "ws://localhost:1234", "http://127.0.0.1:1234"} {
		if _, err := client(endpoint, func(string) bool { return true }); err == nil {
			t.Errorf("accepted %q", endpoint)
		}
	}
	if _, err := client("ws://127.0.0.1:1234/v1", nil); err == nil {
		t.Fatal("accepted missing verifier confirmation")
	}
}

func TestWrongPairingCode(t *testing.T) {
	server := rendezvousservertest.NewServer()
	defer server.Close()
	ctx, cancel := context.WithTimeout(context.Background(), TestTimeout)
	defer cancel()
	code, status, err := Start(ctx, server.WebSocketURL(), func(string) bool { return true })
	if err != nil {
		t.Fatal(err)
	}
	parts := strings.Split(code, "-")
	parts[len(parts)-1] += "wrong"
	err = Join(ctx, server.WebSocketURL(), strings.Join(parts, "-"), func(string) bool { return true })
	if err == nil {
		t.Fatal("accepted incorrect pairing code")
	}
	if result := <-status; result.OK {
		t.Fatal("sender accepted incorrect code")
	}
}

func TestPairingWithVerifier(t *testing.T) {
	server := rendezvousservertest.NewServer()
	defer server.Close()
	ctx, cancel := context.WithTimeout(context.Background(), TestTimeout)
	defer cancel()
	values := make(chan string, 2)
	decisions := make(chan bool, 2)
	confirm := func(value string) bool {
		values <- value
		select {
		case yes := <-decisions:
			return yes
		case <-ctx.Done():
			return false
		}
	}
	code, status, err := Start(ctx, server.WebSocketURL(), confirm)
	if err != nil {
		t.Fatal(err)
	}
	joined := make(chan error, 1)
	go func() { joined <- Join(ctx, server.WebSocketURL(), code, confirm) }()
	var first, second string
	select {
	case first = <-values:
	case <-ctx.Done():
		t.Fatal("sender verifier did not arrive")
	}
	select {
	case second = <-values:
	case <-ctx.Done():
		t.Fatal("receiver verifier did not arrive")
	}
	if first == "" || first != second {
		decisions <- false
		decisions <- false
		t.Fatal("verifiers differ")
	}
	decisions <- true
	decisions <- true
	if err = <-joined; err != nil {
		t.Fatal(err)
	}
	result := <-status
	if !result.OK {
		t.Fatalf("sender: %v", result.Error)
	}
}

func TestVerifierRejection(t *testing.T) {
	server := rendezvousservertest.NewServer()
	defer server.Close()
	ctx, cancel := context.WithTimeout(context.Background(), TestTimeout)
	defer cancel()
	code, status, err := Start(ctx, server.WebSocketURL(), func(string) bool { return false })
	if err != nil {
		t.Fatal(err)
	}
	joined := make(chan error, 1)
	go func() { joined <- Join(ctx, server.WebSocketURL(), code, func(string) bool { return false }) }()
	if err = <-joined; err == nil {
		t.Fatal("accepted rejected verifier")
	}
	if result := <-status; result.OK {
		t.Fatal("sender accepted rejection")
	}
}
