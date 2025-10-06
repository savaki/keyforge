package forge

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/secretsmanager"
	"github.com/rs/zerolog"
)

// Handler manages AWS Secrets Manager rotation operations
type Handler struct {
	client     *secretsmanager.Client
	generator  Generator
	maxSecrets int
	secretType string
}

// New creates a new rotation handler with the specified AWS client, secret generator, secret type, and maximum secret history count
func New(client *secretsmanager.Client, generator Generator, secretType string, maxSecrets int) *Handler {
	return &Handler{
		client:     client,
		generator:  generator,
		maxSecrets: maxSecrets,
		secretType: secretType,
	}
}

// HandleRotation processes a rotation event from AWS Secrets Manager.
// It dispatches to the appropriate handler based on the rotation step.
func (h *Handler) HandleRotation(ctx context.Context, event RotationEvent) error {
	log := zerolog.Ctx(ctx)

	log.Info().
		Str("secret_id", event.SecretId).
		Str("token", event.ClientRequestToken).
		Str("step", event.Step).
		Msg("handling rotation step")

	switch event.Step {
	case StepCreateSecret:
		return h.createSecret(ctx, event.SecretId, event.ClientRequestToken)
	case StepSetSecret:
		return h.setSecret(ctx, event.SecretId, event.ClientRequestToken)
	case StepTestSecret:
		return h.testSecret(ctx, event.SecretId, event.ClientRequestToken)
	case StepFinishSecret:
		return h.finishSecret(ctx, event.SecretId, event.ClientRequestToken)
	default:
		return fmt.Errorf("invalid step: %s", event.Step)
	}
}

func (h *Handler) generateSecret() (string, error) {
	bytes, err := h.generator.Generate()
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(bytes), nil
}

func (h *Handler) createSecret(ctx context.Context, secretArn, token string) error {
	log := zerolog.Ctx(ctx)

	// Check if version already exists
	_, err := h.client.GetSecretValue(ctx, &secretsmanager.GetSecretValueInput{
		SecretId:     aws.String(secretArn),
		VersionId:    aws.String(token),
		VersionStage: aws.String("AWSPENDING"),
	})
	if err == nil {
		log.Info().
			Str("version", token).
			Msg("secret version already exists")
		return nil
	}

	// Get current secret value
	var secretList []SecretEntry
	currentSecret, err := h.client.GetSecretValue(ctx, &secretsmanager.GetSecretValueInput{
		SecretId:     aws.String(secretArn),
		VersionStage: aws.String("AWSCURRENT"),
	})
	if err == nil && currentSecret.SecretString != nil {
		if err := json.Unmarshal([]byte(aws.ToString(currentSecret.SecretString)), &secretList); err != nil {
			// Don't fail rotation if current secret can't be decoded (corrupted, wrong format, etc.)
			// Just log a warning and start fresh with empty list
			log.Warn().
				Err(err).
				Str("secret_string", aws.ToString(currentSecret.SecretString)).
				Msg("failed to unmarshal current secret, starting fresh rotation")
			secretList = []SecretEntry{}
		}
	}

	// Generate new secret
	newSecretValue, err := h.generateSecret()
	if err != nil {
		return err
	}

	newEntry := SecretEntry{
		Secret:    newSecretValue,
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		Type:      h.secretType,
	}

	// Prepend new secret to list
	secretList = append([]SecretEntry{newEntry}, secretList...)

	// Serialize to JSON
	secretJSON, err := json.Marshal(secretList)
	if err != nil {
		return fmt.Errorf("failed to marshal secret list: %w", err)
	}

	stages := []string{"AWSPENDING"}

	// Store as pending version
	_, err = h.client.PutSecretValue(ctx, &secretsmanager.PutSecretValueInput{
		SecretId:           aws.String(secretArn),
		ClientRequestToken: aws.String(token),
		SecretString:       aws.String(string(secretJSON)),
		VersionStages:      stages,
	})
	if err != nil {
		return fmt.Errorf("failed to put secret value: %w", err)
	}

	log.Info().
		Str("version", token).
		Msg("successfully created new secret version")
	return nil
}

func (h *Handler) setSecret(ctx context.Context, secretArn, token string) error {
	log := zerolog.Ctx(ctx)
	log.Info().Msg("no action needed for key rotation")
	return nil
}

func (h *Handler) testSecret(ctx context.Context, secretArn, token string) error {
	log := zerolog.Ctx(ctx)

	// Verify we can retrieve the pending secret
	result, err := h.client.GetSecretValue(ctx, &secretsmanager.GetSecretValueInput{
		SecretId:     aws.String(secretArn),
		VersionId:    aws.String(token),
		VersionStage: aws.String("AWSPENDING"),
	})
	if err != nil {
		return fmt.Errorf("failed to retrieve secret: %w", err)
	}

	// Validate JSON structure
	if result.SecretString == nil {
		return fmt.Errorf("secret string is nil")
	}

	var secretList []SecretEntry
	if err := json.Unmarshal([]byte(aws.ToString(result.SecretString)), &secretList); err != nil {
		return fmt.Errorf("failed to parse secret as JSON: %w", err)
	}

	if len(secretList) == 0 {
		return fmt.Errorf("secret list is empty")
	}

	// Validate first entry has required fields
	if secretList[0].Secret == "" {
		return fmt.Errorf("secret value is empty")
	}

	if secretList[0].Timestamp == "" {
		return fmt.Errorf("timestamp is empty")
	}

	if secretList[0].Type == "" {
		return fmt.Errorf("type is empty")
	}

	log.Info().
		Str("version", token).
		Int("secret_count", len(secretList)).
		Str("secret_type", secretList[0].Type).
		Msg("successfully verified secret version")
	return nil
}

func (h *Handler) finishSecret(ctx context.Context, secretArn, token string) error {
	log := zerolog.Ctx(ctx)

	currentVersion, err := h.findCurrentVersion(ctx, secretArn)
	if err != nil {
		return err
	}

	if err := h.moveVersionStage(ctx, secretArn, token, currentVersion); err != nil {
		return err
	}

	if err := h.trimSecrets(ctx, secretArn); err != nil {
		return err
	}

	log.Info().
		Str("version", token).
		Msg("successfully completed rotation")
	return nil
}

func (h *Handler) findCurrentVersion(ctx context.Context, secretArn string) (string, error) {
	metadata, err := h.client.DescribeSecret(ctx, &secretsmanager.DescribeSecretInput{
		SecretId: aws.String(secretArn),
	})
	if err != nil {
		return "", fmt.Errorf("failed to describe secret: %w", err)
	}

	for versionId, stages := range metadata.VersionIdsToStages {
		for _, stage := range stages {
			if stage == "AWSCURRENT" {
				return versionId, nil
			}
		}
	}

	return "", fmt.Errorf("no current version found")
}

func (h *Handler) moveVersionStage(ctx context.Context, secretArn, newVersion, oldVersion string) error {
	_, err := h.client.UpdateSecretVersionStage(ctx, &secretsmanager.UpdateSecretVersionStageInput{
		SecretId:            aws.String(secretArn),
		VersionStage:        aws.String("AWSCURRENT"),
		MoveToVersionId:     aws.String(newVersion),
		RemoveFromVersionId: aws.String(oldVersion),
	})
	if err != nil {
		return fmt.Errorf("failed to update secret version stage: %w", err)
	}
	return nil
}

func (h *Handler) trimSecrets(ctx context.Context, secretArn string) error {
	log := zerolog.Ctx(ctx)

	secretResponse, err := h.client.GetSecretValue(ctx, &secretsmanager.GetSecretValueInput{
		SecretId:     aws.String(secretArn),
		VersionStage: aws.String("AWSCURRENT"),
	})
	if err != nil {
		return fmt.Errorf("failed to get secret value: %w", err)
	}

	var secretList []SecretEntry
	if err := json.Unmarshal([]byte(aws.ToString(secretResponse.SecretString)), &secretList); err != nil {
		return fmt.Errorf("failed to unmarshal secret: %w", err)
	}

	if len(secretList) <= h.maxSecrets {
		return nil
	}

	secretList = secretList[:h.maxSecrets]

	trimmedJSON, err := json.Marshal(secretList)
	if err != nil {
		return fmt.Errorf("failed to marshal trimmed secret list: %w", err)
	}

	_, err = h.client.PutSecretValue(ctx, &secretsmanager.PutSecretValueInput{
		SecretId:     aws.String(secretArn),
		SecretString: aws.String(string(trimmedJSON)),
	})
	if err != nil {
		return fmt.Errorf("failed to trim secrets: %w", err)
	}

	log.Info().
		Int("max_secrets", h.maxSecrets).
		Msg("trimmed secret list")
	return nil
}
