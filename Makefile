.DEFAULT_GOAL := help

.PHONY: help build clean check-s3-bucket check-secret-name package deploy test deps

STACK_NAME ?= keyforge
SECRET_NAME ?=
ROTATION_DAYS ?= 7
SECRET_TYPE ?= rand32
MAX_SECRETS ?= 5
OUTPUT_PREFIX ?=
S3_BUCKET ?=
REGION ?= us-west-2

help: ## Display this help message
	@echo "KeyForge - AWS Secrets Manager Rotation"
	@echo ""
	@echo "Usage: make [target]"
	@echo ""
	@echo "Targets:"
	@awk 'BEGIN {FS = ":.*##"; printf ""} /^[a-zA-Z_-]+:.*?##/ { printf "  \033[36m%-15s\033[0m %s\n", $$1, $$2 } /^##@/ { printf "\n\033[1m%s\033[0m\n", substr($$0, 5) } ' $(MAKEFILE_LIST)
	@echo ""
	@echo "Configuration (environment variables):"
	@echo "  STACK_NAME       CloudFormation stack name (default: keyforge)"
	@echo "  SECRET_NAME      Secret name in Secrets Manager (REQUIRED for deploy)"
	@echo "  ROTATION_DAYS    Days between rotations (default: 7)"
	@echo "  SECRET_TYPE      Secret type: rand32, rand64, rs256, rs384, rs512 (default: rand32)"
	@echo "  MAX_SECRETS      Maximum secrets to keep (default: 5)"
	@echo "  OUTPUT_PREFIX    Optional prefix for CloudFormation exports (default: none)"
	@echo "  S3_BUCKET        S3 bucket for deployment (REQUIRED for package/deploy)"
	@echo "  REGION           AWS region (default: us-west-2)"
	@echo ""
	@echo "Example:"
	@echo "  make deploy S3_BUCKET=my-bucket SECRET_NAME=my-secret SECRET_TYPE=rs256 OUTPUT_PREFIX=myapp"

build: ## Build the Lambda function binary
	@./scripts/build.sh

clean: ## Remove build artifacts
	@./scripts/clean.sh

check-s3-bucket:
	@if [ -z "$(S3_BUCKET)" ]; then \
		echo "Error: S3_BUCKET is required"; \
		echo ""; \
		echo "Usage:"; \
		echo "  make package S3_BUCKET=your-bucket-name"; \
		echo "  make deploy S3_BUCKET=your-bucket-name SECRET_NAME=your-secret-name"; \
		echo ""; \
		echo "Run 'make help' for more information."; \
		exit 1; \
	fi

check-secret-name:
	@if [ -z "$(SECRET_NAME)" ]; then \
		echo "Error: SECRET_NAME is required"; \
		echo ""; \
		echo "Usage:"; \
		echo "  make deploy S3_BUCKET=your-bucket-name SECRET_NAME=your-secret-name"; \
		echo ""; \
		echo "Example:"; \
		echo "  make deploy S3_BUCKET=my-bucket SECRET_NAME=my-app-keys"; \
		echo ""; \
		echo "Run 'make help' for more information."; \
		exit 1; \
	fi

package: check-s3-bucket build ## Package the Lambda function for deployment
	@./scripts/package.sh $(S3_BUCKET) $(REGION)

deploy: check-s3-bucket check-secret-name package ## Deploy the CloudFormation stack
	@./scripts/deploy.sh $(STACK_NAME) $(SECRET_NAME) $(ROTATION_DAYS) $(SECRET_TYPE) $(MAX_SECRETS) $(OUTPUT_PREFIX) $(S3_BUCKET) $(REGION)

test: ## Run all tests
	go test -v ./...

deps: ## Install Go dependencies
	go mod download
	go mod tidy
