#!/usr/bin/env bash
# WSL side of .zed/dlv-wsl.cmd: puts Go/Delve on PATH (wsl -e skips the login profile)
# and runs Delve behind dlv-wsl.py, which rewrites Windows paths in the launch request.
set -euo pipefail
export PATH="$HOME/.local/go/bin:$HOME/go/bin:/usr/local/go/bin:$PATH"
# Delve runs `go build` from its own cwd, so start in the repo root (go.work lives there).
cd "$(dirname "$0")/.."
exec python3 .zed/dlv-wsl.py "$@"
