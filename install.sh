#!/usr/bin/env bash
# install.sh - Build and install go-build-context as a system tool on Ubuntu
set -e

BINARY_NAME="go-build-context"
INSTALL_DIR="/usr/local/bin"

echo "==> Checking for Go..."
if ! command -v go &>/dev/null; then
    echo "Go not found. Installing Go..."
    sudo apt-get update -q
    sudo apt-get install -y golang-go
fi

echo "==> Go version: $(go version)"

echo "==> Building $BINARY_NAME..."
go build -ldflags="-s -w" -o "$BINARY_NAME" .

echo "==> Installing to $INSTALL_DIR/$BINARY_NAME (requires sudo)..."
sudo mv "$BINARY_NAME" "$INSTALL_DIR/$BINARY_NAME"
sudo chmod +x "$INSTALL_DIR/$BINARY_NAME"

echo ""
echo "✅ Installed! Try it:"
echo "   go-build-context --root . --output context.txt"
echo "   go-build-context --root ./myproject --include '*.go,*.md'"
echo "   go-build-context --help"