#!/usr/bin/env bash
set -uo pipefail
cd "$(dirname "$0")"
MAX="${MAX:-2}"
git diff --quiet && git diff --cached --quiet || { echo "dirty tree: commit or stash first"; exit 1; }
PROMPT="Read AGENTS.md, SPEC.md and progress.md. Do the first unchecked item only, following the rules, then stop."
for i in $(seq 1 "$MAX"); do
  echo "=== iteration $i  $(date) ==="
  before=$(git rev-parse HEAD)
  if ! ./agent.sh "$PROMPT"; then
    echo "agent failed (auth or rate limit?). Stopping." | tee -a progress.md; exit 2
  fi
  ./check.sh || { echo "check.sh failed after iteration $i. Stopping."; exit 3; }
  [ "$(git rev-parse HEAD)" != "$before" ] || { echo "no new commit. Stopping."; exit 4; }
  grep -q '\- \[ \]' SPEC.md || { echo "ALL DONE"; exit 0; }
done
echo "reached MAX=$MAX"
