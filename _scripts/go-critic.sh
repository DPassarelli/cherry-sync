#!/usr/bin/env bash
#
# go-critic.sh — run the style checks that enforce STYLE.md's mechanical rules,
# over the whole module or the packages given as arguments.
#
# This is the single source of truth for the go-critic version, the checks it
# enables, and their settings, so the pre-push hook, CI, and the rules' own tests
# can't drift. Pinned via `go run @version`, like gosec, so the gate is
# reproducible without a separate global install. tooManyResultsChecker caps
# results at two, leaving the (T, error) and comma-ok pairs. ruleguard runs the
# project's own rules; failOn=all makes a rules file that fails to load an error
# instead of a silently skipped check.
set -euo pipefail

# Run from the repository root so the rules path and ./... resolve regardless of
# where the script is invoked from.
cd "$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"

if [ "$#" -eq 0 ]; then
  set -- ./...
fi

exec go run github.com/go-critic/go-critic/cmd/gocritic@v0.15.0 check \
  -enable ruleguard,tooManyResultsChecker \
  -@tooManyResultsChecker.maxResults 2 \
  -@ruleguard.rules internal/stylerules/rules.go \
  -@ruleguard.failOn all \
  "$@"
