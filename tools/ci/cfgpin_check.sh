#!/usr/bin/env bash
# release/gates.json config_hash must equal the top-level hash `go run ./cmd/effcfg --app` prints (card cfgpincheck, review Q1-3).
# On main a mismatch FAILs; on a branch it FAILs when the diff against origin/main touches code or data that can move the effective config
# (internal/, data/, cmd/effcfg/, release/) and WARNs otherwise (the pin is stale for a reason that is not this branch).
# Fix: write the printed hash into release/gates.json config_hash in the same commit that changes the shipped config.
# Test seams: CFGPIN_EFFCFG (command that prints the effcfg JSON), CFGPIN_GATES (file), CFGPIN_BRANCH, CFGPIN_CHANGED (file list, one per line).
set -u
cd "$(git -C "$(dirname "$0")" rev-parse --show-toplevel)" || exit 2
gates=${CFGPIN_GATES:-release/gates.json}
pin=$(python3 -I -c 'import json,sys; print(json.load(open(sys.argv[1])).get("config_hash",""))' "$gates") || { echo "FAIL: cfgpin: cannot read $gates"; exit 1; }
[ -n "$pin" ] || { echo "cfgpin: $gates has no config_hash, nothing to compare"; exit 0; }
if [ -n "${CFGPIN_EFFCFG:-}" ]; then out=$(eval "$CFGPIN_EFFCFG" 2>/dev/null); else command -v go >/dev/null 2>&1 || { echo "cfgpin: WARN: no go, skipped"; exit 0; }; out=$(go run ./cmd/effcfg --app 2>/dev/null); fi
now=$(printf '%s' "$out" | python3 -I -c 'import json,sys
try: print(json.load(sys.stdin).get("hash",""))
except ValueError: print("")')
[ -n "$now" ] || { echo "FAIL: cfgpin: effcfg --app printed no hash"; exit 1; }
[ "$now" = "$pin" ] && { echo "cfgpin: ok ($pin)"; exit 0; }
br=${CFGPIN_BRANCH:-$(git rev-parse --abbrev-ref HEAD 2>/dev/null)}
msg="release/gates.json config_hash is $pin, effcfg --app prints $now: bump it in the same commit that changes the shipped config"
if [ "$br" = main ]; then echo "FAIL: cfgpin: $msg"; exit 1; fi
if [ -n "${CFGPIN_CHANGED+x}" ]; then changed=$CFGPIN_CHANGED; else changed=$(git diff --name-only origin/main...HEAD 2>/dev/null); fi
if printf '%s\n' "$changed" | grep -qE '^(internal/|data/|cmd/effcfg/|release/)'; then echo "FAIL: cfgpin: $msg (this branch changes code or data)"; exit 1; fi
echo "WARN: cfgpin: $msg (stale before this branch; not its change)"; exit 0
