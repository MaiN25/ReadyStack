// Package pairing implements an experimental pairing-only proof of concept.
// It must not be used to transfer personal data or credentials.
package pairing

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/url"
	"strings"

	"github.com/psanford/wormhole-william/wormhole"
)

const marker = "ReadyStack experimental pairing check v1"
const appID = "readystack.local/pairing-check-v1"

// client requires a chosen TLS-protected rendezvous service. Loopback ws is for tests only.
func client(endpoint string, confirm func(string) bool) (*wormhole.Client, error) {
	u, err := url.Parse(endpoint)
	if err != nil || u.User != nil || u.Fragment != "" || u.RawQuery != "" || u.Hostname() == "" {
		return nil, fmt.Errorf("invalid rendezvous endpoint")
	}
	if u.Scheme != "wss" {
		ip := net.ParseIP(u.Hostname())
		if u.Scheme != "ws" || ip == nil || !ip.IsLoopback() {
			return nil, fmt.Errorf("endpoint must use wss (ws is allowed only on loopback)")
		}
	}
	if confirm == nil {
		return nil, fmt.Errorf("verifier confirmation required")
	}
	return &wormhole.Client{AppID: appID, RendezvousURL: endpoint, PassPhraseComponentLength: 8, VerifierOk: confirm}, nil
}

func Start(ctx context.Context, endpoint string, confirm func(string) bool) (string, <-chan wormhole.SendResult, error) {
	if _, ok := ctx.Deadline(); !ok {
		return "", nil, fmt.Errorf("deadline required")
	}
	c, err := client(endpoint, confirm)
	if err != nil {
		return "", nil, err
	}
	return c.SendText(ctx, marker)
}

func Join(ctx context.Context, endpoint, code string, confirm func(string) bool) error {
	if _, ok := ctx.Deadline(); !ok {
		return fmt.Errorf("deadline required")
	}
	if len(code) > 512 || len(strings.Split(strings.TrimSpace(code), "-")) != 9 {
		return fmt.Errorf("expected the full eight-word pairing code")
	}
	c, err := client(endpoint, confirm)
	if err != nil {
		return err
	}
	msg, err := c.Receive(ctx, strings.TrimSpace(code))
	if err != nil {
		return err
	}
	if msg.Type != wormhole.TransferText {
		_ = msg.Reject()
		return fmt.Errorf("unexpected message type")
	}
	b, err := io.ReadAll(io.LimitReader(msg, int64(len(marker)+1)))
	if err != nil {
		return err
	}
	if string(b) != marker {
		return fmt.Errorf("unexpected pairing message")
	}
	return nil
}
