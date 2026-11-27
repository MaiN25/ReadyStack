// Package securepackage is an internal, bounded encryption experiment.
// It is not exposed to users or approved for sensitive information.
package securepackage

import (
	"bytes"
	"fmt"
	"io"

	"filippo.io/age"
)

const maxPlaintext = 8 << 20
const maxCiphertext = maxPlaintext + (1 << 20)
const maxWorkFactor = 18 // Cap untrusted scrypt parameters to the writer's default.

// Seal encrypts a bounded in-memory test payload; age owns salt and nonce generation.
func Seal(plain []byte, passphrase string) ([]byte, error) {
	if len(plain) > maxPlaintext {
		return nil, fmt.Errorf("payload exceeds prototype limit")
	}
	if len(passphrase) < 16 {
		return nil, fmt.Errorf("passphrase must be at least 16 bytes")
	}
	recipient, err := age.NewScryptRecipient(passphrase)
	if err != nil {
		return nil, err
	}
	var out bytes.Buffer
	w, err := age.Encrypt(&out, recipient)
	if err != nil {
		return nil, err
	}
	if _, err = w.Write(plain); err != nil {
		return nil, err
	}
	if err = w.Close(); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

// Open releases no plaintext to the caller unless the entire stream authenticates.
func Open(ciphertext []byte, passphrase string) ([]byte, error) {
	if len(ciphertext) > maxCiphertext {
		return nil, fmt.Errorf("package exceeds prototype limit")
	}
	if len(passphrase) < 16 {
		return nil, fmt.Errorf("passphrase must be at least 16 bytes")
	}
	id, err := age.NewScryptIdentity(passphrase)
	if err != nil {
		return nil, err
	}
	id.SetMaxWorkFactor(maxWorkFactor)
	r, err := age.Decrypt(bytes.NewReader(ciphertext), id)
	if err != nil {
		return nil, fmt.Errorf("cannot open package: %w", err)
	}
	plain, err := io.ReadAll(io.LimitReader(r, maxPlaintext+1))
	if err != nil || len(plain) > maxPlaintext {
		for i := range plain {
			plain[i] = 0
		}
		if err == nil {
			err = fmt.Errorf("payload exceeds prototype limit")
		}
		return nil, fmt.Errorf("cannot open package: %w", err)
	}
	return plain, nil
}
