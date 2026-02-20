#!/usr/bin/env bash
# Example: dump messages from a public channel for March 2024
set -euo pipefail

go run . \
  --channel "t.me/AsanovBeyondFormat" \
  --from 2024-03-01 \
  --to 2024-03-31 \
  --output ./march2024 \
  --media \
  --workers 8 \
  --verbose
