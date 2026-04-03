#!/usr/bin/env bash
set -euo pipefail

REPO="${REPO:-Fandou-Garden/leetcode-sync}"
INSTALL_DIR="${INSTALL_DIR:-/usr/local/bin}"
BINARY_NAME="leetcode-sync"
VERSION="${VERSION:-latest}"

need_cmd() {
    if ! command -v "$1" >/dev/null 2>&1; then
        echo "missing required command: $1" >&2
        exit 1
    fi
}

detect_os() {
    local os
    os="$(uname -s | tr '[:upper:]' '[:lower:]')"
    case "$os" in
        darwin|linux)
            printf '%s\n' "$os"
            ;;
        *)
            echo "unsupported operating system: $os" >&2
            exit 1
            ;;
    esac
}

detect_arch() {
    local arch
    arch="$(uname -m)"
    case "$arch" in
        x86_64|amd64)
            printf 'amd64\n'
            ;;
        arm64|aarch64)
            printf 'arm64\n'
            ;;
        *)
            echo "unsupported architecture: $arch" >&2
            exit 1
            ;;
    esac
}

build_download_url() {
    local asset
    asset="${BINARY_NAME}-$(detect_os)-$(detect_arch)"
    if [ "$VERSION" = "latest" ]; then
        printf 'https://github.com/%s/releases/latest/download/%s\n' "$REPO" "$asset"
        return
    fi
    printf 'https://github.com/%s/releases/download/%s/%s\n' "$REPO" "$VERSION" "$asset"
}

install_binary() {
    local src="$1"
    local dest="${INSTALL_DIR}/${BINARY_NAME}"

    if [ -w "$INSTALL_DIR" ]; then
        install -m 0755 "$src" "$dest"
        return
    fi

    if command -v sudo >/dev/null 2>&1; then
        sudo mkdir -p "$INSTALL_DIR"
        sudo install -m 0755 "$src" "$dest"
        return
    fi

    echo "no write permission to ${INSTALL_DIR}, and sudo is unavailable" >&2
    exit 1
}

need_cmd curl
need_cmd install
mkdir -p "$INSTALL_DIR" 2>/dev/null || true

tmp_dir="$(mktemp -d)"
trap 'rm -rf "$tmp_dir"' EXIT

download_url="$(build_download_url)"
tmp_bin="${tmp_dir}/${BINARY_NAME}"

echo "downloading ${download_url}"
curl -fsSL "$download_url" -o "$tmp_bin"
chmod +x "$tmp_bin"
install_binary "$tmp_bin"

echo "installed ${BINARY_NAME} to ${INSTALL_DIR}/${BINARY_NAME}"
"${INSTALL_DIR}/${BINARY_NAME}" version || true
