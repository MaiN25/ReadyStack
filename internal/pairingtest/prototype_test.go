// Package pairingtest explores a typed-code pairing flow on loopback only.
// It is deliberately not wired into the CLI and must not handle user data.
package pairingtest

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/url"
	"strings"
	"time"

	"github.com/psanford/wormhole-william/wormhole"
)

const testMessage = "ReadyStack pairing test only"
const appID = "readystack.local/pairing-test-v1"

// client rejects external endpoints and requires explicit verifier approval.
func client(endpoint string, confirm func(string) bool) (*wormhole.Client, error) {
	u, err := url.Parse(endpoint)
	if err != nil || u.Scheme != "ws" || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return nil, fmt.Errorf("invalid loopback test endpoint")
	}
	ip := net.ParseIP(u.Hostname())
	if ip == nil || !ip.IsLoopback() || u.Port() == "" {
		return nil, fmt.Errorf("only explicit loopback test servers are allowed")
	}
	if confirm == nil {
		return nil, fmt.Errorf("verifier confirmation required")
	}
	return &wormhole.Client{AppID: appID, RendezvousURL: endpoint, PassPhraseComponentLength: 8, VerifierOk: confirm}, nil
}

// Start transmits only a fixed harmless marker, never an arbitrary payload.
func Start(ctx context.Context, endpoint string, confirm func(string) bool) (string, <-chan wormhole.SendResult, error) {
	if _, ok := ctx.Deadline(); !ok {
		return "", nil, fmt.Errorf("deadline required")
	}
	c, err := client(endpoint, confirm)
	if err != nil {
		return "", nil, err
	}
	return c.SendText(ctx, testMessage)
}
func Join(ctx context.Context, endpoint, code string, confirm func(string) bool) error {
	if _, ok := ctx.Deadline(); !ok {
		return fmt.Errorf("deadline required")
	}
	if strings.TrimSpace(code) == "" {
		return fmt.Errorf("pairing code required")
	}
	c, err := client(endpoint, confirm)
	if err != nil {
		return err
	}
	msg, err := c.Receive(ctx, code)
	if err != nil {
		return err
	}
	if msg.Type != wormhole.TransferText {
		_ = msg.Reject()
		return fmt.Errorf("unexpected message type")
	}
	b, err := io.ReadAll(io.LimitReader(msg, int64(len(testMessage)+1)))
	if err != nil {
		return err
	}
	if string(b) != testMessage {
		return fmt.Errorf("unexpected test marker")
	}
	return nil
}

// TestTimeout is short because this package supports local experiments only.
const TestTimeout = 15 * time.Second
