#!/bin/bash
set -e

echo "Building KeyForge Lambda..."

# Build for Linux ARM64 (Lambda runtime)
GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -tags lambda.norpc -o bootstrap main.go

echo "Build complete: bootstrap"
