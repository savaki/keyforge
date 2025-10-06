// Package rs256 provides a generator for RS256 (RSA-SHA256) signing keys.
package rs256

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"fmt"

	"github.com/savaki/keyforge/internal/forge"
)

// Generator generates 2048-bit RSA private keys suitable for RS256 (RSA-SHA256) JWT signing
type Generator struct{}

// New creates a new rs256 generator that produces 2048-bit RSA keys
func New() forge.Generator {
	return &Generator{}
}

// Generate creates a new 2048-bit RSA private key in PEM format suitable for RS256 signing
func (g *Generator) Generate() ([]byte, error) {
	// Generate 2048-bit RSA key
	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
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
