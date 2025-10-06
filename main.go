package main

import (
	"context"
	"fmt"
	"os"

	"github.com/aws/aws-lambda-go/lambda"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/secretsmanager"
	"github.com/rs/zerolog"
	"github.com/urfave/cli/v2"

	"github.com/savaki/keyforge/internal/forge"
	"github.com/savaki/keyforge/internal/forge/rand32"
	"github.com/savaki/keyforge/internal/forge/rand64"
	"github.com/savaki/keyforge/internal/forge/rs256"
	"github.com/savaki/keyforge/internal/forge/rs384"
	"github.com/savaki/keyforge/internal/forge/rs512"
)

func main() {
	logger := zerolog.New(os.Stdout).With().Timestamp().Logger()
	ctx := logger.WithContext(context.Background())

	app := &cli.App{
		Name:  "keyforge",
		Usage: "AWS Secrets Manager key rotation Lambda",
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:    "secret-type",
				EnvVars: []string{"SECRET_TYPE"},
				Value:   "rand32",
				Usage:   "Type of secret to generate (rand32, rand64, rs256, rs384, rs512)",
			},
			&cli.IntFlag{
				Name:    "max-secrets",
				EnvVars: []string{"MAX_SECRETS"},
				Value:   5,
				Usage:   "Maximum number of secrets to keep",
			},
		},
		Action: func(c *cli.Context) error {
			secretType := c.String("secret-type")
			maxSecrets := c.Int("max-secrets")

			// Validate maxSecrets
			if maxSecrets <= 0 {
				return fmt.Errorf("max-secrets must be greater than 0, got: %d", maxSecrets)
			}

			// Select generator based on secret type
			var generator forge.Generator
			switch secretType {
			case "rand32":
				generator = rand32.New()
			case "rand64":
				generator = rand64.New()
			case "rs256":
				generator = rs256.New()
			case "rs384":
				generator = rs384.New()
			case "rs512":
				generator = rs512.New()
			default:
				return fmt.Errorf("unsupported secret type: %s (valid types: rand32, rand64, rs256, rs384, rs512)", secretType)
			}

			// Load AWS config
			cfg, err := config.LoadDefaultConfig(ctx)
			if err != nil {
				logger.Fatal().Err(err).Msg("failed to load AWS config")
				return err
			}

			// Create Secrets Manager client
			client := secretsmanager.NewFromConfig(cfg)

			// Create handler
			handler := forge.New(client, generator, secretType, maxSecrets)

			// Start Lambda
			lambda.Start(func(ctx context.Context, event forge.RotationEvent) error {
				ctx = logger.WithContext(ctx)
				return handler.HandleRotation(ctx, event)
			})

			return nil
		},
	}

	if err := app.Run(os.Args); err != nil {
		logger.Fatal().Err(err).Msg("application failed")
	}
}
