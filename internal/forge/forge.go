// Package forge provides AWS Secrets Manager rotation functionality for various secret types.
package forge

// Rotation step constants define the four phases of AWS Secrets Manager rotation.
const (
	// StepCreateSecret creates a new secret version
	StepCreateSecret = "createSecret"
	// StepSetSecret updates any service credentials (not needed for key rotation)
	StepSetSecret = "setSecret"
	// StepTestSecret validates the new secret version
	StepTestSecret = "testSecret"
	// StepFinishSecret marks the new version as current and trims old versions
	StepFinishSecret = "finishSecret"
)

// SecretEntry represents a single secret in the rotation history
type SecretEntry struct {
	// Secret is the base64-encoded secret value
	Secret string `json:"secret"`
	// Timestamp is the UTC time when the secret was created in RFC3339 format
	Timestamp string `json:"timestamp"`
	// Type is the secret generator type (rand32, rand64, rs256, rs384, rs512)
	Type string `json:"type"`
}

// RotationEvent is the event received from AWS Secrets Manager
type RotationEvent struct {
	// SecretId is the ARN or name of the secret being rotated
	SecretId string `json:"SecretId"`
	// ClientRequestToken is a unique identifier for this rotation attempt
	ClientRequestToken string `json:"ClientRequestToken"`
	// Step is the current rotation phase (createSecret, setSecret, testSecret, finishSecret)
	Step string `json:"Step"`
}

// Generator is the interface that secret generators must implement
type Generator interface {
	// Generate creates a new secret value
	Generate() ([]byte, error)
}
