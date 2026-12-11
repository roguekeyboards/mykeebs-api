#!/usr/bin/env bash
set -euo pipefail
golangci-lint run ./...
actionlint
# actionlint only shellchecks workflows' inline run: blocks.
shellcheck scripts/*.sh
