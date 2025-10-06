// Package rand64 provides a generator for 64-byte (512-bit) random secrets.
package rand64

import (
	"crypto/rand"
	"fmt"

	"github.com/savaki/keyforge/internal/forge"
)

// Generator generates 64-byte (512-bit) random secrets using cryptographically secure random number generation
type Generator struct{}

// New creates a new rand64 generator that produces 512-bit random secrets
func New() forge.Generator {
	return &Generator{}
}

// Generate creates a new 64-byte random secret using crypto/rand
func (g *Generator) Generate() ([]byte, error) {
	bytes := make([]byte, 64)
	if _, err := rand.Read(bytes); err != nil {
		return nil, fmt.Errorf("failed to generate random bytes: %w", err)
	}
	return bytes, nil
}
