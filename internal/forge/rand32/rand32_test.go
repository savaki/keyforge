package rand32

import (
	"testing"
)

func TestGenerate(t *testing.T) {
	generator := New()

	// Test basic generation
	secret, err := generator.Generate()
	if err != nil {
		t.Fatalf("Generate() failed: %v", err)
	}

	// Verify the length is 32 bytes (256 bits)
	if len(secret) != 32 {
		t.Errorf("Expected 32 bytes, got %d", len(secret))
	}

	// Verify it's not all zeros
	allZeros := true
	for _, b := range secret {
		if b != 0 {
			allZeros = false
			break
		}
	}
	if allZeros {
		t.Error("Generated secret is all zeros, which is unlikely to be random")
	}
}

func TestGenerateUniqueness(t *testing.T) {
	generator := New()

	// Generate multiple secrets and ensure they're different
	secret1, err := generator.Generate()
	if err != nil {
		t.Fatalf("Generate() failed: %v", err)
	}

	secret2, err := generator.Generate()
	if err != nil {
		t.Fatalf("Generate() failed: %v", err)
	}

	// Verify they're different
	if string(secret1) == string(secret2) {
		t.Error("Generated secrets are identical, which is statistically unlikely")
	}
}

func TestGeneratorInterface(t *testing.T) {
	// Verify that Generator implements forge.Generator interface
	generator := New()
	if generator == nil {
		t.Error("New() returned nil")
	}
}
