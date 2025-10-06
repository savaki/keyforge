#!/bin/bash
set -e

S3_BUCKET=$1
REGION=${2:-us-west-2}
S3_KEY=${3:-keyforge-lambda.zip}

if [ -z "$S3_BUCKET" ]; then
    echo "Error: S3_BUCKET is required"
    echo "Usage: $0 <s3-bucket> [region] [s3-key]"
    exit 1
fi

# Check if bootstrap binary exists
if [ ! -f "bootstrap" ]; then
    echo "Error: bootstrap binary not found. Run 'make build' first."
    exit 1
fi

echo "Packaging KeyForge for deployment..."
echo "S3 Bucket: $S3_BUCKET"
echo "S3 Key: $S3_KEY"
echo "Region: $REGION"

# Verify bucket exists and get its region
echo "Verifying S3 bucket region..."
BUCKET_REGION=$(aws s3api get-bucket-location --bucket "$S3_BUCKET" --query 'LocationConstraint' --output text 2>/dev/null || echo "")

if [ -z "$BUCKET_REGION" ] || [ "$BUCKET_REGION" == "None" ]; then
    # us-east-1 returns null/None for LocationConstraint
    BUCKET_REGION="us-east-1"
fi

if [ "$BUCKET_REGION" != "$REGION" ]; then
    echo ""
    echo "ERROR: S3 bucket region mismatch!"
    echo "  Bucket '$S3_BUCKET' is in region: $BUCKET_REGION"
    echo "  Deployment region is: $REGION"
    echo ""
    echo "The S3 bucket MUST be in the same region as your deployment."
    echo ""
    echo "Options:"
    echo "  1. Use a bucket in region $REGION"
    echo "  2. Change deployment region to $BUCKET_REGION by setting REGION=$BUCKET_REGION"
    echo ""
    exit 1
fi

echo "✓ Bucket region verified: $BUCKET_REGION"

# Create deployment package
echo "Creating deployment package..."
zip -q keyforge-lambda.zip bootstrap

# Upload to S3
echo "Uploading to S3..."
aws s3 cp keyforge-lambda.zip "s3://${S3_BUCKET}/${S3_KEY}" --region "$REGION"

echo ""
echo "✓ Package complete!"
echo "  Location: s3://${S3_BUCKET}/${S3_KEY}"
echo "  Region: $REGION"
