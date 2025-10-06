# KeyForge

[![Test](https://github.com/savaki/keyforge/actions/workflows/test.yml/badge.svg)](https://github.com/savaki/keyforge/actions/workflows/test.yml)
[![Go Report Card](https://goreportcard.com/badge/github.com/savaki/keyforge)](https://goreportcard.com/report/github.com/savaki/keyforge)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)

KeyForge is an AWS key rotation tool that automatically rotates secrets stored in AWS Secrets Manager using Lambda functions and CloudFormation.

## Why KeyForge?

Security best practices require regular secret rotation, but implementing rotation manually is error-prone and time-consuming. KeyForge solves this by:

- **Automating Rotation**: Schedule automatic rotations at configurable intervals (daily, weekly, monthly, etc.)
- **Graceful Rollover**: Maintains a history of previous secrets, allowing services to validate old credentials during the transition period
- **Zero-Downtime**: Applications can continue using old secrets while new ones propagate across your infrastructure
- **Cryptographic Strength**: Supports multiple secret types including high-entropy random values and RSA keys for JWT signing
- **Infrastructure as Code**: Deploy and manage rotation infrastructure declaratively with CloudFormation

**Common Use Cases:**
- JWT signing key rotation for authentication services
- API key rotation for third-party integrations
- Database encryption key rotation for field-level encryption
- Session secret rotation for web applications

## Features

- **Automatic Rotation**: Configurable rotation intervals
- **Secret History**: Maintains a configurable number of previous secrets
- **CloudFormation Deployment**: Infrastructure as code for easy deployment
- **Multiple Secret Types**: Supports rand32, rand64, rs256, rs384, rs512
- **Extensible Architecture**: Plugin-like generator interface for adding new secret types
- **Graceful Error Handling**: Continues rotation even if current secret is corrupted or invalid
- **Structured Logging**: Uses zerolog for detailed logging

## Architecture

KeyForge consists of:
1. **Lambda Function**: Go-based function that performs rotation
2. **Secret Generators**: Pluggable generators for different secret types
   - `rand32`: 32-byte (256-bit) random secrets
   - `rand64`: 64-byte (512-bit) random secrets
   - `rs256`: RSA 2048-bit keys for RS256 signing
   - `rs384`: RSA 3072-bit keys for RS384 signing
   - `rs512`: RSA 4096-bit keys for RS512 signing
3. **Secrets Manager**: Stores the rotated secrets as a JSON array
4. **CloudFormation**: Deploys and configures the stack

Each secret in Secrets Manager is stored as a JSON array of objects:

```json
[
  {
    "secret": "base64-encoded-secret-value",
    "timestamp": "2024-01-15T10:30:00Z",
    "type": "rs256"
  },
  {
    "secret": "base64-encoded-previous-secret",
    "timestamp": "2024-01-14T10:30:00Z",
    "type": "rs256"
  }
]
```

**Fields:**
- `secret`: Base64-encoded secret value (random bytes or PEM-encoded RSA key)
- `timestamp`: UTC time when the secret was created (RFC3339 format)
- `type`: Generator type used (rand32, rand64, rs256, rs384, rs512)

## Prerequisites

- Go 1.21 or later
- AWS CLI configured with appropriate credentials
- An S3 bucket for deployment artifacts
  - **IMPORTANT**: The S3 bucket must be in the same AWS region as your deployment

## Installation

```bash
# Clone the repository
git clone https://github.com/savaki/keyforge.git
cd keyforge

# Install dependencies
make deps

# View all available make targets
make
```

## Deployment

> **⚠️ Important**: Your S3 bucket must be in the same AWS region as your deployment. The package script will validate this automatically.

### Create S3 Bucket (if needed)

```bash
# Create a bucket in your deployment region
aws s3 mb s3://your-deployment-bucket --region us-west-2
```

### Quick Deploy

```bash
make deploy S3_BUCKET=your-deployment-bucket SECRET_NAME=your-secret-name
```

### Custom Configuration

```bash
make deploy \
  STACK_NAME=my-keyforge \
  SECRET_NAME=my-rotating-secret \
  ROTATION_DAYS=7 \
  SECRET_TYPE=rs256 \
  MAX_SECRETS=10 \
  OUTPUT_PREFIX=myapp \
  S3_BUCKET=your-deployment-bucket \
  REGION=us-west-2
```

**Note on OUTPUT_PREFIX:**
- When set (e.g., `OUTPUT_PREFIX=myapp`), creates CloudFormation exports for cross-stack references:
  - `myapp-SecretArn`
  - `myapp-SecretName`
  - `myapp-LambdaArn`
- When omitted, no outputs are created (useful for standalone stacks that don't need to share values)

### Step-by-Step Deployment

```bash
# 1. Build the Lambda function
make build

# 2. Package for deployment
make package S3_BUCKET=your-deployment-bucket

# 3. Deploy the stack
make deploy S3_BUCKET=your-deployment-bucket
```

## Parameters

| Parameter | Description | Default |
|-----------|-------------|---------|
| `STACK_NAME` | CloudFormation stack name | `keyforge` |
| `SECRET_NAME` | Name of the secret in Secrets Manager | *required* |
| `ROTATION_DAYS` | Days between automatic rotations | `7` |
| `SECRET_TYPE` | Type of secret to generate (rand32, rand64, rs256, rs384, rs512) | `rand32` |
| `MAX_SECRETS` | Maximum number of secrets to keep | `5` |
| `OUTPUT_PREFIX` | Optional prefix for CloudFormation exports (if not set, no outputs created) | *(none)* |
| `S3_BUCKET` | S3 bucket for deployment artifacts | *required* |
| `REGION` | AWS region | `us-west-2` |

## Usage

### Accessing Secrets

After deployment, retrieve secrets using the AWS CLI:

```bash
aws secretsmanager get-secret-value \
  --secret-id keyforge-secret \
  --query SecretString \
  --output text | jq .
```

Example output:
```json
[
  {
    "secret": "SGVsbG8gV29ybGQhIFRoaXMgaXMgYSBzYW1wbGUgc2VjcmV0Lg==",
    "timestamp": "2024-01-15T10:30:00Z",
    "type": "rand32"
  },
  {
    "secret": "T2xkZXIgc2VjcmV0IHZhbHVlIGZvciBncmFjZWZ1bCByb3RhdGlvbg==",
    "timestamp": "2024-01-14T10:30:00Z",
    "type": "rand32"
  }
]
```

### Programmatic Access

#### Go

```go
package main

import (
    "context"
    "encoding/base64"
    "encoding/json"
    "fmt"
    "log"

    "github.com/aws/aws-sdk-go-v2/aws"
    "github.com/aws/aws-sdk-go-v2/config"
    "github.com/aws/aws-sdk-go-v2/service/secretsmanager"
)

type SecretEntry struct {
    Secret    string `json:"secret"`
    Timestamp string `json:"timestamp"`
}

func main() {
    cfg, err := config.LoadDefaultConfig(context.Background())
    if err != nil {
        log.Fatal(err)
    }

    client := secretsmanager.NewFromConfig(cfg)
    result, err := client.GetSecretValue(context.Background(), &secretsmanager.GetSecretValueInput{
        SecretId: aws.String("keyforge-secret"),
    })
    if err != nil {
        log.Fatal(err)
    }

    var secrets []SecretEntry
    if err := json.Unmarshal([]byte(*result.SecretString), &secrets); err != nil {
        log.Fatal(err)
    }

    // Get the current (newest) secret
    currentSecret, _ := base64.StdEncoding.DecodeString(secrets[0].Secret)
    fmt.Printf("Current secret: %s\n", currentSecret)
}
```

#### Python

```python
import boto3
import json
import base64

def get_current_secret(secret_name):
    client = boto3.client('secretsmanager')
    response = client.get_secret_value(SecretId=secret_name)

    secrets = json.loads(response['SecretString'])

    # Get the current (newest) secret
    current_secret = base64.b64decode(secrets[0]['secret'])
    return current_secret

secret = get_current_secret('keyforge-secret')
print(f"Current secret: {secret}")
```

#### Node.js

```javascript
const { SecretsManagerClient, GetSecretValueCommand } = require('@aws-sdk/client-secrets-manager');

async function getCurrentSecret(secretName) {
    const client = new SecretsManagerClient({ region: 'us-east-1' });
    const response = await client.send(new GetSecretValueCommand({
        SecretId: secretName
    }));

    const secrets = JSON.parse(response.SecretString);

    // Get the current (newest) secret
    const currentSecret = Buffer.from(secrets[0].secret, 'base64').toString();
    return currentSecret;
}

getCurrentSecret('keyforge-secret')
    .then(secret => console.log('Current secret:', secret))
    .catch(err => console.error(err));
```

### Manual Rotation

Trigger manual rotation:

```bash
aws secretsmanager rotate-secret \
  --secret-id keyforge-secret
```

### Retrieving Stack Outputs

Stack outputs are only created when `OUTPUT_PREFIX` is provided during deployment.

**View outputs:**
```bash
aws cloudformation describe-stacks \
  --stack-name keyforge \
  --query 'Stacks[0].Outputs' \
  --output table
```

**Using exports in other CloudFormation stacks:**

If you deployed with `OUTPUT_PREFIX=myapp`, you can reference the exported values in other stacks:

```yaml
Resources:
  MyFunction:
    Type: AWS::Lambda::Function
    Properties:
      Environment:
        Variables:
          SECRET_ARN: !ImportValue myapp-SecretArn
          SECRET_NAME: !ImportValue myapp-SecretName
```

This enables cross-stack references without hardcoding ARNs or names.

## Sample Deployments

### JWT Signing Key Rotation

Deploy KeyForge to manage RS256 JWT signing keys with weekly rotation:

```bash
make deploy \
  S3_BUCKET=my-deployment-bucket \
  SECRET_NAME=jwt-signing-keys \
  STACK_NAME=jwt-key-rotation \
  ROTATION_DAYS=7 \
  SECRET_TYPE=rs256 \
  MAX_SECRETS=4 \
  OUTPUT_PREFIX=jwt-keys \
  REGION=us-east-1
```

**Use Case**: Automatically rotate JWT signing keys while keeping previous keys available for token validation during the transition period. The `OUTPUT_PREFIX` allows other stacks (API Gateway, Lambda functions) to reference the secret ARN.

### API Key Management

Deploy KeyForge for high-entropy API key rotation:

```bash
make deploy \
  S3_BUCKET=my-deployment-bucket \
  SECRET_NAME=external-api-keys \
  STACK_NAME=api-key-rotation \
  ROTATION_DAYS=30 \
  SECRET_TYPE=rand64 \
  MAX_SECRETS=3 \
  REGION=us-west-2
```

**Use Case**: Manage external API keys with monthly rotation and maintain a 3-month history.

### Database Encryption Keys

Deploy KeyForge for database field-level encryption keys:

```bash
make deploy \
  S3_BUCKET=my-deployment-bucket \
  SECRET_NAME=field-encryption-keys \
  STACK_NAME=db-encryption-keys \
  ROTATION_DAYS=90 \
  SECRET_TYPE=rand32 \
  MAX_SECRETS=10 \
  REGION=eu-west-1
```

**Use Case**: Rotate database encryption keys quarterly while maintaining a longer history for decrypting older data.

### Multi-Environment Setup

Deploy separate stacks for different environments with unique export prefixes:

```bash
# Production
make deploy \
  S3_BUCKET=prod-deployment-bucket \
  SECRET_NAME=app-secrets-prod \
  STACK_NAME=keyforge-prod \
  ROTATION_DAYS=30 \
  SECRET_TYPE=rs384 \
  MAX_SECRETS=5 \
  OUTPUT_PREFIX=prod-secrets \
  REGION=us-east-1

# Staging
make deploy \
  S3_BUCKET=staging-deployment-bucket \
  SECRET_NAME=app-secrets-staging \
  STACK_NAME=keyforge-staging \
  ROTATION_DAYS=7 \
  SECRET_TYPE=rs384 \
  MAX_SECRETS=3 \
  OUTPUT_PREFIX=staging-secrets \
  REGION=us-east-1
```

Using different `OUTPUT_PREFIX` values prevents naming conflicts and allows application stacks to reference the appropriate environment's secrets.

## CloudFormation Template

You can also deploy directly with AWS CLI:

```bash
# Build the Lambda function
make build

# Package and upload to S3
zip keyforge-lambda.zip bootstrap
aws s3 cp keyforge-lambda.zip s3://my-deployment-bucket/keyforge-lambda.zip

# Deploy the stack
aws cloudformation deploy \
  --template-file cloudformation.template \
  --stack-name keyforge \
  --parameter-overrides \
    SecretName=my-app-secrets \
    RotationIntervalDays=7 \
    SecretType=rs256 \
    MaxSecrets=5 \
    OutputPrefix=myapp \
    LambdaCodeBucket=my-deployment-bucket \
    LambdaCodeKey=keyforge-lambda.zip \
  --capabilities CAPABILITY_IAM \
  --region us-west-2
```

**Note**: Omit `OutputPrefix=myapp` if you don't need CloudFormation exports.

Or use the AWS Console:
1. Build and upload the Lambda package to S3:
   ```bash
   make build
   zip keyforge-lambda.zip bootstrap
   aws s3 cp keyforge-lambda.zip s3://your-bucket/keyforge-lambda.zip
   ```
2. Navigate to CloudFormation in AWS Console
3. Create a new stack
4. Upload the `cloudformation.template` file
5. Configure parameters (including LambdaCodeBucket and LambdaCodeKey)
6. Deploy

## Best Practices

### Secret History Management

- **Short-lived secrets** (API keys): Keep `MAX_SECRETS=3-5`
- **Long-lived secrets** (encryption keys): Keep `MAX_SECRETS=10+` to decrypt older data
- **JWT signing keys**: Keep `MAX_SECRETS=4-6` to validate tokens during rotation

### Rotation Intervals

- **High-security environments**: Rotate weekly (`ROTATION_DAYS=7`)
- **Standard environments**: Rotate monthly (`ROTATION_DAYS=30`)
- **Low-frequency secrets**: Rotate quarterly (`ROTATION_DAYS=90`)

### Application Integration

1. **Always read the secret array**: Don't hardcode array indices
2. **Try current secret first**: Use `secrets[0]` for new operations
3. **Fallback to previous secrets**: Try `secrets[1]`, `secrets[2]`, etc. for validation
4. **Cache with TTL**: Cache secrets with a TTL shorter than rotation interval
5. **Handle rotation gracefully**: Expect secrets to change and implement retry logic

### Monitoring

Monitor Lambda execution in CloudWatch:

```bash
aws logs tail /aws/lambda/keyforge-RotationLambda --follow
```

Set up CloudWatch alarms for rotation failures:

```bash
aws cloudwatch put-metric-alarm \
  --alarm-name keyforge-rotation-failures \
  --alarm-description "Alert on KeyForge rotation failures" \
  --metric-name Errors \
  --namespace AWS/Lambda \
  --statistic Sum \
  --period 300 \
  --evaluation-periods 1 \
  --threshold 1 \
  --comparison-operator GreaterThanThreshold \
  --dimensions Name=FunctionName,Value=keyforge-RotationLambda
```

## Troubleshooting

### S3 Region Mismatch Error

**Error**: `Error occurred while GetObject. S3 Error Code: PermanentRedirect`

**Cause**: The S3 bucket is in a different region than your deployment.

**Solution**: Ensure your S3 bucket is in the same region as your deployment:

```bash
# Check bucket region
aws s3api get-bucket-location --bucket your-bucket-name

# Option 1: Create a bucket in the correct region
aws s3 mb s3://your-bucket-name --region us-west-2

# Option 2: Deploy to the same region as your bucket
make deploy S3_BUCKET=your-bucket SECRET_NAME=your-secret REGION=us-east-1
```

The package script will automatically validate this and show a clear error if there's a mismatch.

### Rotation Failures

Check Lambda logs:
```bash
aws logs tail /aws/lambda/keyforge-RotationLambda --since 1h
```

### Corrupted or Invalid Secrets

**Symptom**: Warning in Lambda logs: `failed to unmarshal current secret, starting fresh rotation`

**Cause**: The current secret value contains invalid JSON or was manually edited incorrectly.

**What Happens**: KeyForge uses graceful error handling:
1. Logs a warning with the unmarshal error details
2. Starts rotation with an empty secret history
3. Generates a new valid secret and continues successfully
4. System self-heals without manual intervention

**No action required** - rotation will complete successfully and create a new valid secret. Previous secret history will be lost, but the rotation process continues normally.

### Secret Not Rotating

Verify rotation schedule:
```bash
aws secretsmanager describe-secret --secret-id your-secret-name \
  --query 'RotationEnabled' --output text
```

### Permission Issues

Ensure the Lambda role has the necessary permissions:
```bash
aws iam get-role-policy \
  --role-name keyforge-RotationLambdaRole \
  --policy-name SecretsManagerRotation
```

### Testing Rotation

Force an immediate rotation for testing:
```bash
aws secretsmanager rotate-secret \
  --secret-id your-secret-name \
  --rotation-lambda-arn $(aws cloudformation describe-stacks \
    --stack-name keyforge \
    --query 'Stacks[0].Outputs[?OutputKey==`LambdaArn`].OutputValue' \
    --output text)
```

## Development

### Available Commands

View all available make targets:

```bash
make
```

### Running Tests

```bash
make test
```

### Building Locally

```bash
make build
```

### Cleaning Build Artifacts

```bash
make clean
```

## Project Structure

```
keyforge/
├── main.go                      # Lambda entrypoint
├── internal/
│   └── forge/
│       ├── forge.go             # Generator interface and types
│       ├── handler.go           # Core rotation logic
│       ├── rand32/
│       │   └── rand32.go        # 32-byte random generator
│       ├── rand64/
│       │   └── rand64.go        # 64-byte random generator
│       ├── rs256/
│       │   └── rs256.go         # RSA 2048-bit generator
│       ├── rs384/
│       │   └── rs384.go         # RSA 3072-bit generator
│       └── rs512/
│           └── rs512.go         # RSA 4096-bit generator
├── scripts/
│   ├── build.sh                # Build script
│   ├── clean.sh                # Cleanup script
│   ├── package.sh              # Package and upload to S3
│   └── deploy.sh               # Deployment script
├── cloudformation.template     # CloudFormation template
├── Makefile                    # Build automation
└── go.mod                      # Go dependencies
```

## How It Works

KeyForge implements the AWS Secrets Manager rotation process, which consists of four phases executed by the Lambda function:

### Rotation Phases

**1. createSecret** - Generate New Secret
- Generates a new cryptographic secret using the configured generator (rand32, rand64, rs256, etc.)
- Retrieves the current secret array from Secrets Manager
- Prepends the new secret to the array with a timestamp
- Stores the updated array with the `AWSPENDING` version label
- The old `AWSCURRENT` secret remains active during this phase

**2. setSecret** - Update External Services (No-op for KeyForge)
- This phase is typically used to update external services (databases, APIs) with new credentials
- KeyForge performs no action here since it manages self-contained keys (not service credentials)
- Applications fetch rotated secrets from Secrets Manager directly

**3. testSecret** - Validate New Secret
- Retrieves the `AWSPENDING` secret version
- Validates the JSON structure is correct
- Verifies the secret array contains at least one entry
- Confirms required fields (secret, timestamp) are present
- Ensures the secret can be successfully parsed

**4. finishSecret** - Promote and Cleanup
- Moves the `AWSCURRENT` label from the old version to the new `AWSPENDING` version
- The new secret is now active
- Trims the secret array to the configured `MAX_SECRETS` limit
- Old versions beyond the limit are removed to prevent unbounded growth

### Secret Version Labels

AWS Secrets Manager uses version labels to track secret lifecycle:
- **AWSCURRENT**: The active secret version that applications should use
- **AWSPENDING**: The new secret being rotated in (not yet active)
- **AWSPREVIOUS**: The previous active version (kept for rollback)

During rotation, KeyForge maintains multiple secrets in the array so applications can:
1. Use the current secret for new operations
2. Validate tokens/data using previous secrets during the transition period
3. Gradually migrate to new secrets without downtime

### Graceful Error Handling

If the current secret cannot be decoded during rotation (corrupted JSON, manual edits, format changes), KeyForge will:
- Log a warning with the decoding error
- Start a fresh rotation with an empty history
- Continue generating the new secret instead of failing

This graceful degradation ensures that rotation doesn't get stuck due to data corruption, allowing the system to self-heal by creating new valid secrets.

## License

MIT

## Contributing

Contributions welcome! Please open an issue or submit a pull request.
