#!/usr/bin/env bash
# Runs the agent once, non-interactively. Usage: ./agent.sh "prompt"
exec claude -p "$1" \
  --permission-mode acceptEdits \
  --allowedTools "Bash(go:*)" "Bash(git add:*)" "Bash(git commit:*)" "Bash(git status:*)" "Bash(git diff:*)" "Bash(./check.sh)" "Bash(make test-unit)"
