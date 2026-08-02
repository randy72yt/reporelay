#!/usr/bin/env bash

# Compatibility wrapper for the canonical Go CLI.

set -euo pipefail

REPORELAY_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
REPORELAY_TARGET="$(pwd)"
REPORELAY_TMP="$(mktemp -d)"
trap 'rm -rf "${REPORELAY_TMP}"' EXIT

cd "${REPORELAY_ROOT}"
go build -o "${REPORELAY_TMP}/reporelay" ./cmd/reporelay
cd "${REPORELAY_TARGET}"
"${REPORELAY_TMP}/reporelay" check "$@"
