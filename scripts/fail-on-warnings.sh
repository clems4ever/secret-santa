#!/usr/bin/env bash
# Runs a command and fails if it fails or prints any warning.
# Usage: scripts/fail-on-warnings.sh <command> [args...]
set -uo pipefail
log=$(mktemp)
trap 'rm -f "$log"' EXIT
"$@" 2>&1 | tee "$log"
status=${PIPESTATUS[0]}
if [ "$status" -ne 0 ]; then
  exit "$status"
fi
if grep -qiE '(^|[^[:alnum:]])(warn(ing)?s?|deprecated)([^[:alnum:]]|$)|\(!\)' "$log"; then
  echo "::error::'$*' printed warnings (warnings are treated as errors):"
  grep -iE '(^|[^[:alnum:]])(warn(ing)?s?|deprecated)([^[:alnum:]]|$)|\(!\)' "$log"
  exit 1
fi
