// Package peer implements a single-file, mutually confirmed LAN transfer prototype.
package peer

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"crypto/tls"
	"crypto/x509"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"io"
	"math/big"
	"net"
	"os"
	"strings"
	"time"
)

const maxSize int64 = 256 << 20
const deadline = 10 * time.Minute

// Certificate creates a short-lived identity; the full fingerprint must be compared out of band.
func Certificate() (tls.Certificate, string, error) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return tls.Certificate{}, "", err
	}
	n, err := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 128))
	if err != nil {
		return tls.Certificate{}, "", err
	}
	t := x509.Certificate{SerialNumber: n, NotBefore: time.Now().Add(-time.Minute), NotAfter: time.Now().Add(time.Hour), KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}, BasicConstraintsValid: true}
	der, err := x509.CreateCertificate(rand.Reader, &t, &t, &key.PublicKey, key)
	if err != nil {
		return tls.Certificate{}, "", err
	}
	sum := sha256.Sum256(der)
	return tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key}, hex.EncodeToString(sum[:]), nil
}
func validPassword(p []byte) bool          { return len(p) >= 12 && len(p) <= 1024 }
func sendStatus(w io.Writer, b byte) error { _, err := w.Write([]byte{b}); return err }
func readStatus(r io.Reader) error {
	var b [1]byte
	if _, err := io.ReadFull(r, b[:]); err != nil {
		return err
	}
	if b[0] != 1 {
		return fmt.Errorf("receiver rejected or failed the transfer")
	}
	return nil
}

// Receive handles exactly one connection. Destination is created exclusively after authentication.
func Receive(raw net.Conn, cert tls.Certificate, password []byte, dest string) error {
	if !validPassword(password) {
		return fmt.Errorf("password must be 12 to 1024 bytes")
	}
	defer raw.Close()
	_ = raw.SetDeadline(time.Now().Add(deadline))
	c := tls.Server(raw, &tls.Config{Certificates: []tls.Certificate{cert}, MinVersion: tls.VersionTLS13})
	if err := c.Handshake(); err != nil {
		return err
	}
	defer c.Close()
	var size uint16
	if err := binary.Read(c, binary.BigEndian, &size); err != nil {
		return err
	}
	if size < 12 || size > 1024 {
		return fmt.Errorf("invalid authentication request")
	}
	received := make([]byte, size)
	if _, err := io.ReadFull(c, received); err != nil {
		return err
	}
	a, b := sha256.Sum256(received), sha256.Sum256(password)
	for i := range received {
		received[i] = 0
	}
	if subtle.ConstantTimeCompare(a[:], b[:]) != 1 {
		_ = sendStatus(c, 0)
		return fmt.Errorf("incorrect password")
	}
	if err := sendStatus(c, 1); err != nil {
		return err
	}
	var count uint64
	if err := binary.Read(c, binary.BigEndian, &count); err != nil {
		return err
	}
	if count > uint64(maxSize) {
		_ = sendStatus(c, 0)
		return fmt.Errorf("file exceeds 256 MiB")
	}
	f, err := os.OpenFile(dest, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		_ = sendStatus(c, 0)
		return err
	}
	success := false
	defer func() {
		f.Close()
		if !success {
			os.Remove(dest)
		}
	}()
	if err = sendStatus(c, 1); err != nil {
		return err
	}
	h := sha256.New()
	if _, err = io.CopyN(io.MultiWriter(f, h), c, int64(count)); err != nil {
		return err
	}
	var expected [32]byte
	if _, err = io.ReadFull(c, expected[:]); err != nil {
		return err
	}
	if subtle.ConstantTimeCompare(h.Sum(nil), expected[:]) != 1 {
		_ = sendStatus(c, 0)
		return fmt.Errorf("file integrity check failed")
	}
	if err = f.Close(); err != nil {
		_ = sendStatus(c, 0)
		return err
	}
	success = true
	return sendStatus(c, 1)
}

// Send pins the receiver's certificate before sending the password or file.
func Send(raw net.Conn, fingerprint string, password []byte, source string) error {
	if !validPassword(password) {
		return fmt.Errorf("password must be 12 to 1024 bytes")
	}
	wanted, err := hex.DecodeString(strings.TrimSpace(fingerprint))
	if err != nil || len(wanted) != 32 {
		return fmt.Errorf("fingerprint must be 64 hexadecimal characters")
	}
	f, err := os.Open(source)
	if err != nil {
		return err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() || info.Size() > maxSize {
		return fmt.Errorf("source must be a regular file no larger than 256 MiB")
	}
	defer raw.Close()
	_ = raw.SetDeadline(time.Now().Add(deadline))
	c := tls.Client(raw, &tls.Config{MinVersion: tls.VersionTLS13, InsecureSkipVerify: true, VerifyConnection: func(cs tls.ConnectionState) error {
		if len(cs.PeerCertificates) != 1 {
			return fmt.Errorf("unexpected certificate chain")
		}
		got := sha256.Sum256(cs.PeerCertificates[0].Raw)
		if subtle.ConstantTimeCompare(got[:], wanted) != 1 {
			return fmt.Errorf("receiver fingerprint mismatch")
		}
		return nil
	}})
	if err = c.Handshake(); err != nil {
		return err
	}
	defer c.Close()
	if err = binary.Write(c, binary.BigEndian, uint16(len(password))); err != nil {
		return err
	}
	if _, err = c.Write(password); err != nil {
		return err
	}
	if err = readStatus(c); err != nil {
		return err
	}
	if err = binary.Write(c, binary.BigEndian, uint64(info.Size())); err != nil {
		return err
	}
	if err = readStatus(c); err != nil {
		return err
	}
	h := sha256.New()
	if _, err = io.CopyN(io.MultiWriter(c, h), f, info.Size()); err != nil {
		return err
	}
	if _, err = c.Write(h.Sum(nil)); err != nil {
		return err
	}
	return readStatus(c)
}
