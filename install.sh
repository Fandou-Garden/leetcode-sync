#!/bin/bash
set -e

OS="$(uname -s | tr '[:upper:]' '[:lower:]')"
ARCH="$(uname -m)"

if [ "$ARCH" = "x86_64" ]; then
    ARCH="amd64"
elif [ "$ARCH" = "aarch64" ] || [ "$ARCH" = "arm64" ]; then
    ARCH="arm64"
else
    echo "Unsupported architecture: $ARCH"
    exit 1
fi

BINARY_NAME="leetcode-sync-${OS}-${ARCH}"
if [ -f "release/${BINARY_NAME}" ]; then
    echo "Installing from local release directory..."
    sudo cp "release/${BINARY_NAME}" /usr/local/bin/leetcode-sync
    sudo chmod +x /usr/local/bin/leetcode-sync
    echo "Successfully installed leetcode-sync to /usr/local/bin/"
    exit 0
fi

echo "To download from GitHub, please set up GitHub Actions to upload to releases, then update this script."
