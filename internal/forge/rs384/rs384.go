// Package rs384 provides a generator for RS384 (RSA-SHA384) signing keys.
package rs384

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"fmt"

	"github.com/savaki/keyforge/internal/forge"
)

// Generator generates 3072-bit RSA private keys suitable for RS384 (RSA-SHA384) JWT signing
type Generator struct{}

// New creates a new rs384 generator that produces 3072-bit RSA keys
func New() forge.Generator {
	return &Generator{}
}

// Generate creates a new 3072-bit RSA private key in PEM format suitable for RS384 signing
func (g *Generator) Generate() ([]byte, error) {
	// Generate 3072-bit RSA key
	privateKey, err := rsa.GenerateKey(rand.Reader, 3072)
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
