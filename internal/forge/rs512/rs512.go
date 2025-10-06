// Package rs512 provides a generator for RS512 (RSA-SHA512) signing keys.
package rs512

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"fmt"

	"github.com/savaki/keyforge/internal/forge"
)

// Generator generates 4096-bit RSA private keys suitable for RS512 (RSA-SHA512) JWT signing
type Generator struct{}

// New creates a new rs512 generator that produces 4096-bit RSA keys
func New() forge.Generator {
	return &Generator{}
}

// Generate creates a new 4096-bit RSA private key in PEM format suitable for RS512 signing
func (g *Generator) Generate() ([]byte, error) {
	// Generate 4096-bit RSA key
	privateKey, err := rsa.GenerateKey(rand.Reader, 4096)
	if err != nil {
		return nil, fmt.Errorf("failed to generate RSA key: %w", err)
	}

	// Encode to PEM format
	privateKeyBytes := x509.MarshalPKCS1PrivateKey(privateKey)
	privateKeyPEM := pem.EncodeToMemory(&pem.Block{
		Type:  "RSA PRIVATE KEY",
		Bytes: privateKeyBytes,
	})

	return privateKeyPEM, nil
}
