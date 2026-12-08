#!/usr/bin/env bash
# The wiring/interface slice of the queue's go-whole gate, in about a minute: the breaks per-package runs miss because a type
# stops satisfying an optional interface that bot.Runner or cmd/d2bot reaches by type assertion (an adapter hid new methods:
# TestProductionTypesSatisfyTheRunnersOptionalInterfaces; earlier fighttrace, dlmana and sorcstatic failed go-whole the same way).
# Run it for ANY change under internal/bot, internal/combat or cmd/d2bot, before tools/preflight-local.sh. It does not replace go-whole.
#   vet of the packages that wire the bot, then the wiring tests of cmd/d2bot and the packages it adapts.
# Where: NOT whole-repo and not cmd/d2bot on the small head box (4 GB). Without --here the script sends itself to the worker host
# at nice 19 through labrun (run it from INSIDE your worktree; the worktree is synced by labrun). --here runs on this machine.
# Usage: tools/ci/gowhole-early.sh [--here]
set -eu
# Go temp files on disk, not on a tmpfs /tmp (see tools/agentrun.sh); only when GOTMPDIR is unset.
if [ -z "${GOTMPDIR:-}" ]; then GOTMPDIR=$HOME/.cache/gotmp; mkdir -p "$GOTMPDIR" 2>/dev/null && export GOTMPDIR; fi
cd "$(dirname "$0")/../.."
if [ "${1:-}" != "--here" ]; then
	command -v labrun >/dev/null || { echo "gowhole-early: no labrun; run with --here on a machine with enough memory" >&2; exit 2; }
	exec labrun auto -- nice -n 19 tools/ci/gowhole-early.sh --here
fi
go vet ./cmd/d2bot ./internal/bot/... ./internal/combat/...
go test -count=1 -p 2 -run 'Wiring|Satisf|Adapter|Production' ./cmd/d2bot ./internal/bot/... ./internal/combat/...
echo "gowhole-early: ok"
