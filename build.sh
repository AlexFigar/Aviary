#!/bin/bash
set -e

BINARY_NAME="aviary"
BIN_DIR="bin"

mkdir -p "$BIN_DIR"

echo "Building for linux/amd64..."
GOOS=linux GOARCH=amd64 go build -o "$BIN_DIR/${BINARY_NAME}-linux-amd64" .

echo "Building for linux/arm64..."
GOOS=linux GOARCH=arm64 go build -o "$BIN_DIR/${BINARY_NAME}-linux-arm64" .

echo "Build complete. Binaries in $BIN_DIR/"
ls -lh "$BIN_DIR/"
