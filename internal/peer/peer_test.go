package peer

import (
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func connections(t *testing.T) (net.Conn, net.Conn) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	client, err := net.Dial("tcp", ln.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	server, err := ln.Accept()
	if err != nil {
		t.Fatal(err)
	}
	return server, client
}

func TestTransfer(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "src")
	dst := filepath.Join(dir, "dst")
	if err := os.WriteFile(src, []byte("hello"), 0600); err != nil {
		t.Fatal(err)
	}
	cert, fp, err := Certificate()
	if err != nil {
		t.Fatal(err)
	}
	a, b := connections(t)
	done := make(chan error, 1)
	go func() { done <- Receive(a, cert, []byte("long-password-123"), dst) }()
	err = Send(b, fp, []byte("long-password-123"), src)
	if err != nil {
		t.Fatal(err)
	}
	if err = <-done; err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(dst)
	if err != nil || string(data) != "hello" {
		t.Fatalf("%q %v", data, err)
	}
}
func TestAuthenticationFailure(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "src")
	dst := filepath.Join(dir, "dst")
	os.WriteFile(src, []byte("secret"), 0600)
	cert, fp, err := Certificate()
	if err != nil {
		t.Fatal(err)
	}
	a, b := connections(t)
	done := make(chan error, 1)
	go func() { done <- Receive(a, cert, []byte("correct-password"), dst) }()
	err = Send(b, fp, []byte("different-password"), src)
	if err == nil {
		t.Fatal("accepted wrong password")
	}
	if err = <-done; err == nil {
		t.Fatal("receiver accepted wrong password")
	}
	if _, err = os.Stat(dst); !os.IsNotExist(err) {
		t.Fatal("created destination")
	}
}
func TestFingerprintMismatch(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "src")
	dst := filepath.Join(dir, "dst")
	os.WriteFile(src, []byte("secret"), 0600)
	cert, _, _ := Certificate()
	a, b := connections(t)
	done := make(chan error, 1)
	go func() { done <- Receive(a, cert, []byte("correct-password"), dst) }()
	err := Send(b, strings.Repeat("0", 64), []byte("correct-password"), src)
	if err == nil || !strings.Contains(err.Error(), "fingerprint mismatch") {
		t.Fatalf("%v", err)
	}
	<-done
	if _, err = os.Stat(dst); !os.IsNotExist(err) {
		t.Fatal("created destination")
	}
}
