#!/bin/bash

set -e

echo "🚀 Installing go-build-context..."

# Check if Go is installed
if ! command -v go &> /dev/null; then
    echo "❌ Go is not installed. Please install Go first."
    echo "Visit: https://golang.org/doc/install"
    exit 1
fi

echo "✅ Go found: $(go version)"

# Build go-build-context from root main.go
echo "📦 Building go-build-context..."
go build -o go-build-context .

# Install to /usr/local/bin (requires sudo)
echo "📥 Installing to /usr/local/bin..."
sudo mv go-build-context /usr/local/bin/

# Make executable
sudo chmod +x /usr/local/bin/go-build-context

echo "✅ Installation complete!"
echo ""
echo "Usage:"
echo "  go-build-context /path/to/project"
echo "  go-build-context -convert file.pptx"
echo "  go-build-context -auto-convert -o context.txt ."
echo ""
echo "For more information, run:"
echo "  go-build-context -h"