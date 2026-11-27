package securepackage

import (
	"bytes"
	"net"
	"os"
	"path/filepath"
	"testing"

	"github.com/MaiN25/ReadyStack/internal/peer"
)

const testPassphrase = "test-only sufficiently long passphrase"

func TestEncryptedPackageFailures(t *testing.T) {
	plain := []byte("non-sensitive migration fixture")
	sealed, err := Seal(plain, testPassphrase)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(sealed, plain) {
		t.Fatal("plaintext appears in package")
	}
	opened, err := Open(sealed, testPassphrase)
	if err != nil || !bytes.Equal(opened, plain) {
		t.Fatalf("round trip failed: %v", err)
	}
	if p, err := Open(sealed, "different test passphrase"); err == nil || p != nil {
		t.Fatal("wrong passphrase accepted")
	}
	modified := append([]byte(nil), sealed...)
	modified[len(modified)-1] ^= 1
	if p, err := Open(modified, testPassphrase); err == nil || p != nil {
		t.Fatal("modified ciphertext accepted")
	}
	if p, err := Open(sealed[:len(sealed)-1], testPassphrase); err == nil || p != nil {
		t.Fatal("truncated ciphertext accepted")
	}
}
func TestEncryptedPeerRoundTrip(t *testing.T) {
	plain := []byte("non-sensitive end-to-end fixture")
	sealed, err := Seal(plain, testPassphrase)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	source := filepath.Join(dir, "ciphertext")
	destination := filepath.Join(dir, "received")
	if err = os.WriteFile(source, sealed, 0600); err != nil {
		t.Fatal(err)
	}
	cert, fp, err := peer.Certificate()
	if err != nil {
		t.Fatal(err)
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	done := make(chan error, 1)
	go func() {
		c, e := ln.Accept()
		if e != nil {
			done <- e
			return
		}
		done <- peer.Receive(c, cert, []byte("test transport password"), destination)
	}()
	c, err := net.Dial("tcp", ln.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	if err = peer.Send(c, fp, []byte("test transport password"), source); err != nil {
		t.Fatal(err)
	}
	if err = <-done; err != nil {
		t.Fatal(err)
	}
	received, err := os.ReadFile(destination)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(received, plain) {
		t.Fatal("received file contains plaintext")
	}
	opened, err := Open(received, testPassphrase)
	if err != nil || !bytes.Equal(opened, plain) {
		t.Fatalf("decrypt failed: %v", err)
	}
}
