// Package rand32 provides a generator for 32-byte (256-bit) random secrets.
package rand32

import (
	"crypto/rand"
	"fmt"

	"github.com/savaki/keyforge/internal/forge"
)

// Generator generates 32-byte (256-bit) random secrets using cryptographically secure random number generation
type Generator struct{}

// New creates a new rand32 generator that produces 256-bit random secrets
func New() forge.Generator {
	return &Generator{}
}

// Generate creates a new 32-byte random secret using crypto/rand
func (g *Generator) Generate() ([]byte, error) {
	bytes := make([]byte, 32)
	if _, err := rand.Read(bytes); err != nil {
		return nil, fmt.Errorf("failed to generate random bytes: %w", err)
	}
	return bytes, nil
}
