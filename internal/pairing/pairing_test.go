package pairing

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/psanford/wormhole-william/rendezvous/rendezvousservertest"
)

func TestEndpointPolicy(t *testing.T) {
	for _, v := range []string{"", "ws://example.com/v1", "wss://user:secret@example.com/v1", "https://example.com"} {
		if _, err := client(v, func(string) bool { return true }); err == nil {
			t.Errorf("accepted %q", v)
		}
	}
	if _, err := client("wss://example.com/v1", nil); err == nil {
		t.Fatal("accepted missing verifier")
	}
	if _, err := client("wss://example.com/v1", func(string) bool { return true }); err != nil {
		t.Fatal(err)
	}
}
func TestActualPairing(t *testing.T) {
	server := rendezvousservertest.NewServer()
	defer server.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	values := make(chan string, 2)
	accept := make(chan bool, 2)
	verify := func(v string) bool {
		values <- v
		select {
		case x := <-accept:
			return x
		case <-ctx.Done():
			return false
		}
	}
	code, status, err := Start(ctx, server.WebSocketURL(), verify)
	if err != nil {
		t.Fatal(err)
	}
	join := make(chan error, 1)
	go func() { join <- Join(ctx, server.WebSocketURL(), code, verify) }()
	var a, b string
	select {
	case a = <-values:
	case <-ctx.Done():
		t.Fatal("missing verifier")
	}
	select {
	case b = <-values:
	case <-ctx.Done():
		t.Fatal("missing second verifier")
	}
	if a == "" || a != b {
		accept <- false
		accept <- false
		t.Fatal("mismatched verifier")
	}
	accept <- true
	accept <- true
	if err = <-join; err != nil {
		t.Fatal(err)
	}
	if result := <-status; !result.OK {
		t.Fatalf("sender: %v", result.Error)
	}
}
func TestWrongCodeRejected(t *testing.T) {
	server := rendezvousservertest.NewServer()
	defer server.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	code, status, err := Start(ctx, server.WebSocketURL(), func(string) bool { return true })
	if err != nil {
		t.Fatal(err)
	}
	parts := strings.Split(code, "-")
	parts[len(parts)-1] += "wrong"
	if err = Join(ctx, server.WebSocketURL(), strings.Join(parts, "-"), func(string) bool { return true }); err == nil {
		t.Fatal("wrong code accepted")
	}
	if result := <-status; result.OK {
		t.Fatal("sender accepted wrong code")
	}
}
func TestVerifierDenial(t *testing.T) {
	server := rendezvousservertest.NewServer()
	defer server.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	code, status, err := Start(ctx, server.WebSocketURL(), func(string) bool { return false })
	if err != nil {
		t.Fatal(err)
	}
	joined := make(chan error, 1)
	go func() { joined <- Join(ctx, server.WebSocketURL(), code, func(string) bool { return false }) }()
	if err = <-joined; err == nil {
		t.Fatal("verification denial accepted")
	}
	if result := <-status; result.OK {
		t.Fatal("sender accepted denial")
	}
}
