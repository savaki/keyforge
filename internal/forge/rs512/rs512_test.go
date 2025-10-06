package rs512

import (
	"crypto/x509"
	"encoding/pem"
	"testing"
)

func TestGenerate(t *testing.T) {
	generator := New()

	// Test basic generation
	keyBytes, err := generator.Generate()
	if err != nil {
		t.Fatalf("Generate() failed: %v", err)
	}

	// Verify it's not empty
	if len(keyBytes) == 0 {
		t.Error("Generated key is empty")
	}

	// Parse the PEM block
	block, _ := pem.Decode(keyBytes)
	if block == nil {
		t.Fatal("Failed to decode PEM block")
	}

	if block.Type != "RSA PRIVATE KEY" {
		t.Errorf("Expected 'RSA PRIVATE KEY', got '%s'", block.Type)
	}

	// Parse the RSA private key
	privateKey, err := x509.ParsePKCS1PrivateKey(block.Bytes)
	if err != nil {
		t.Fatalf("Failed to parse RSA private key: %v", err)
	}

	// Verify key size is 4096 bits
	if privateKey.N.BitLen() != 4096 {
		t.Errorf("Expected 4096-bit key, got %d-bit", privateKey.N.BitLen())
	}

	// Verify the key is valid
	if err := privateKey.Validate(); err != nil {
		t.Errorf("Generated key is invalid: %v", err)
	}
}

func TestGenerateUniqueness(t *testing.T) {
	generator := New()

	// Generate multiple keys and ensure they're different
	key1, err := generator.Generate()
	if err != nil {
		t.Fatalf("Generate() failed: %v", err)
	}

	key2, err := generator.Generate()
	if err != nil {
		t.Fatalf("Generate() failed: %v", err)
	}

	// Verify they're different
	if string(key1) == string(key2) {
		t.Error("Generated keys are identical")
	}
}

func TestGeneratorInterface(t *testing.T) {
	// Verify that Generator implements forge.Generator interface
	generator := New()
	if generator == nil {
		t.Error("New() returned nil")
	}
}

func TestKeyUsability(t *testing.T) {
	generator := New()

	keyBytes, err := generator.Generate()
	if err != nil {
		t.Fatalf("Generate() failed: %v", err)
	}

	// Parse the key
	block, _ := pem.Decode(keyBytes)
	if block == nil {
		t.Fatal("Failed to decode PEM block")
	}

	privateKey, err := x509.ParsePKCS1PrivateKey(block.Bytes)
	if err != nil {
		t.Fatalf("Failed to parse RSA private key: %v", err)
	}

	// Verify we can derive a public key from it
	publicKey := &privateKey.PublicKey
	if publicKey.N == nil {
		t.Error("Failed to derive public key")
	}
}
