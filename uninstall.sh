#!/usr/bin/env bash
set -euo pipefail

INSTALL_DIR="${INSTALL_DIR:-}"
BINARY_NAME="leetcode-sync"

resolve_target() {
    if [ -n "$INSTALL_DIR" ]; then
        printf '%s/%s\n' "$INSTALL_DIR" "$BINARY_NAME"
        return
    fi

    if command -v "$BINARY_NAME" >/dev/null 2>&1; then
        command -v "$BINARY_NAME"
        return
    fi

    printf '/usr/local/bin/%s\n' "$BINARY_NAME"
}

remove_binary() {
    local target="$1"

    if [ ! -e "$target" ]; then
        echo "${BINARY_NAME} is not installed at ${target}"
        exit 0
    fi

    if [ -w "$target" ] || [ -w "$(dirname "$target")" ]; then
        rm -f "$target"
        return
    fi

    if command -v sudo >/dev/null 2>&1; then
        sudo rm -f "$target"
        return
    fi

    echo "no permission to remove ${target}, and sudo is unavailable" >&2
    exit 1
}

target="$(resolve_target)"
remove_binary "$target"
echo "removed ${target}"
