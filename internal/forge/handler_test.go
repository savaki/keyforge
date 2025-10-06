package forge

import (
	"context"
	"testing"

	"github.com/rs/zerolog"
)

// MockGenerator is a test generator that returns predictable values
type MockGenerator struct {
	value []byte
	err   error
}

func (m *MockGenerator) Generate() ([]byte, error) {
	if m.err != nil {
		return nil, m.err
	}
	return m.value, nil
}

func TestNew(t *testing.T) {
	mockGen := &MockGenerator{value: []byte("test-secret")}
	handler := New(nil, mockGen, "rand32", 5)

	if handler == nil {
		t.Fatal("New() returned nil")
	}

	if handler.maxSecrets != 5 {
		t.Errorf("Expected maxSecrets=5, got %d", handler.maxSecrets)
	}

	if handler.generator != mockGen {
		t.Error("Generator not set correctly")
	}

	if handler.secretType != "rand32" {
		t.Errorf("Expected secretType=rand32, got %s", handler.secretType)
	}
}

func TestGenerateSecret(t *testing.T) {
	mockGen := &MockGenerator{value: []byte("test-secret-12345")}
	handler := New(nil, mockGen, "rand32", 5)

	secret, err := handler.generateSecret()
	if err != nil {
		t.Fatalf("generateSecret() failed: %v", err)
	}

	if len(secret) == 0 {
		t.Error("Generated secret is empty")
	}

	// The secret should be base64 encoded
	// "test-secret-12345" base64 encoded should have some length
	if len(secret) < 10 {
		t.Error("Generated secret seems too short")
	}
}

func TestHandleRotationInvalidStep(t *testing.T) {
	logger := zerolog.Nop()
	ctx := logger.WithContext(context.Background())

	mockGen := &MockGenerator{value: []byte("test-secret")}
	handler := New(nil, mockGen, "rand32", 5)

	event := RotationEvent{
		SecretId:           "arn:aws:secretsmanager:us-east-1:123456789012:secret:test",
		ClientRequestToken: "test-token",
		Step:               "invalidStep",
	}

	err := handler.HandleRotation(ctx, event)
	if err == nil {
		t.Error("Expected error for invalid step, got nil")
	}

	if err.Error() != "invalid step: invalidStep" {
		t.Errorf("Unexpected error message: %v", err)
	}
}

func TestRotationEventStructure(t *testing.T) {
	event := RotationEvent{
		SecretId:           "test-secret-id",
		ClientRequestToken: "test-token",
		Step:               StepCreateSecret,
	}

	if event.SecretId != "test-secret-id" {
		t.Error("SecretId not set correctly")
	}

	if event.ClientRequestToken != "test-token" {
		t.Error("ClientRequestToken not set correctly")
	}

	if event.Step != StepCreateSecret {
		t.Error("Step not set correctly")
	}
}

func TestSecretEntryStructure(t *testing.T) {
	entry := SecretEntry{
		Secret:    "test-secret-value",
		Timestamp: "2024-01-01T00:00:00Z",
	}

	if entry.Secret != "test-secret-value" {
		t.Error("Secret not set correctly")
	}

	if entry.Timestamp != "2024-01-01T00:00:00Z" {
		t.Error("Timestamp not set correctly")
	}
}

func TestStepConstants(t *testing.T) {
	steps := []string{
		StepCreateSecret,
		StepSetSecret,
		StepTestSecret,
		StepFinishSecret,
	}

	expected := []string{
		"createSecret",
		"setSecret",
		"testSecret",
		"finishSecret",
	}

	for i, step := range steps {
		if step != expected[i] {
			t.Errorf("Step constant mismatch: expected %s, got %s", expected[i], step)
		}
	}
}

func TestGeneratorInterface(t *testing.T) {
	// Verify MockGenerator implements the Generator interface
	var _ Generator = &MockGenerator{}
}
