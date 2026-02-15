#!/usr/bin/env bash
set -euo pipefail

# Local Go toolchain (installed without sudo)
export GOROOT="$HOME/.local/go"
export PATH="$GOROOT/bin:$PATH"

exec "$@"

