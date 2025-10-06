#!/bin/bash
set -e

STACK_NAME=${1:-keyforge}
SECRET_NAME=$2
ROTATION_DAYS=${3:-7}
SECRET_TYPE=${4:-rand32}
MAX_SECRETS=${5:-5}
OUTPUT_PREFIX=$6
S3_BUCKET=$7
REGION=${8:-us-west-2}
S3_KEY=${9:-keyforge-lambda.zip}

if [ -z "$SECRET_NAME" ]; then
    echo "Error: SECRET_NAME is required"
    echo "Usage: $0 <stack-name> <secret-name> <rotation-days> <secret-type> <max-secrets> <output-prefix> <s3-bucket> [region] [s3-key]"
    exit 1
fi

if [ -z "$S3_BUCKET" ]; then
    echo "Error: S3_BUCKET is required"
    echo "Usage: $0 <stack-name> <secret-name> <rotation-days> <secret-type> <max-secrets> <output-prefix> <s3-bucket> [region] [s3-key]"
    exit 1
fi

echo "Deploying KeyForge stack..."
echo "Stack Name: $STACK_NAME"
echo "Secret Name: $SECRET_NAME"
echo "Rotation Days: $ROTATION_DAYS"
echo "Secret Type: $SECRET_TYPE"
echo "Max Secrets: $MAX_SECRETS"
echo "Output Prefix: ${OUTPUT_PREFIX:-<none>}"
echo "S3 Bucket: $S3_BUCKET"
echo "S3 Key: $S3_KEY"
echo "Region: $REGION"

# Build parameter overrides
PARAM_OVERRIDES="SecretName=$SECRET_NAME RotationIntervalDays=$ROTATION_DAYS SecretType=$SECRET_TYPE MaxSecrets=$MAX_SECRETS LambdaCodeBucket=$S3_BUCKET LambdaCodeKey=$S3_KEY"

# Add OutputPrefix only if it's not empty
if [ -n "$OUTPUT_PREFIX" ]; then
    PARAM_OVERRIDES="$PARAM_OVERRIDES OutputPrefix=$OUTPUT_PREFIX"
fi

aws cloudformation deploy \
    --template-file cloudformation.template \
    --stack-name "$STACK_NAME" \
    --capabilities CAPABILITY_IAM \
    --parameter-overrides $PARAM_OVERRIDES \
    --region "$REGION"

echo ""
echo "Deployment complete!"
echo ""
echo "Stack outputs:"
aws cloudformation describe-stacks \
    --stack-name "$STACK_NAME" \
    --region "$REGION" \
    --query 'Stacks[0].Outputs' \
    --output table
