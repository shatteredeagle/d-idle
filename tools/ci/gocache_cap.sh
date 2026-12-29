#!/usr/bin/env bash
# Guarded cap for the Go build cache on the worker host (TASK-76157).
# Runs `go clean -cache` when the cache dir is above a threshold and nothing Go is running.
# Touches only the Go cache dir (never scans / or /mnt). One log line per run.
#   gocache_cap.sh [--dry-run]
# Env: GOCACHE_CAP_BYTES  threshold, bytes or with K/M/G/T suffix (default 30G)
#      GOCACHE             cache dir (default: `go env GOCACHE`, else ~/.cache/go-build)
#      GOCACHE_CAP_GATE_LOCK  merge gate lock dir (default /tmp/d2lod-merge.lock, mkdir lock of merge.sh)
#      GOCACHE_CAP_PGREP_RE   regex of Go processes that block a clean
# Exit 0 on every normal outcome (including skips); 1 only on a failed clean; 2 on bad usage.
set -u
dry=0
case "${1:-}" in "") ;; --dry-run|-n) dry=1 ;; *) echo "usage: gocache_cap.sh [--dry-run]" >&2; exit 2 ;; esac

log() { printf '%s gocache_cap %s\n' "$(date -u +%FT%TZ)" "$*"; }

tobytes() { # 30G -> bytes; plain number = bytes
	local v=${1%[KkMmGgTt]} u=${1: -1}
	case $v in ''|*[!0-9]*) return 1 ;; esac
	case $u in
	K|k) echo $((v * 1024)) ;; M|m) echo $((v * 1024 * 1024)) ;;
	G|g) echo $((v * 1024 * 1024 * 1024)) ;; T|t) echo $((v * 1024 * 1024 * 1024 * 1024)) ;;
	*) echo "$1" ;;
	esac
}

cap=$(tobytes "${GOCACHE_CAP_BYTES:-30G}") || { log "bad GOCACHE_CAP_BYTES=${GOCACHE_CAP_BYTES}"; exit 2; }

dir=${GOCACHE:-}
[ -n "$dir" ] || dir=$(go env GOCACHE 2>/dev/null || true)
[ -n "$dir" ] || dir=$HOME/.cache/go-build
case $dir in off|/|"$HOME"|"$HOME"/) log "skip: refuse unsafe cache dir '$dir'"; exit 0 ;; esac

if [ ! -d "$dir" ]; then log "skip: no cache dir $dir"; exit 0; fi

size=$(du -sb "$dir" 2>/dev/null | cut -f1)
case $size in ''|*[!0-9]*) log "skip: du failed on $dir"; exit 0 ;; esac
gb=$((size / 1073741824))

if [ "$size" -le "$cap" ]; then
	log "ok: $dir ${gb}G <= cap $((cap / 1073741824))G dry=$dry"; exit 0
fi

# Gate detection. When unsure, skip: never clean while anything Go may run.
lock=${GOCACHE_CAP_GATE_LOCK:-/tmp/d2lod-merge.lock}
if [ -e "$lock" ]; then log "skip: $dir ${gb}G over cap, merge gate lock present ($lock) dry=$dry"; exit 0; fi
re=${GOCACHE_CAP_PGREP_RE:-'(^|/)go (build|test|vet|install|run|list|generate)|/compile |/link |/cgo |/vet |/asm '}
if pgrep -f "$re" >/dev/null 2>&1; then
	log "skip: $dir ${gb}G over cap, a go build/test process is running dry=$dry"; exit 0
fi

if [ "$dry" = 1 ]; then log "dry-run: would run go clean -cache on $dir ${gb}G > cap $((cap / 1073741824))G"; exit 0; fi

if GOCACHE=$dir go clean -cache >/dev/null 2>&1; then
	after=$(du -sb "$dir" 2>/dev/null | cut -f1); after=${after:-0}
	log "cleaned: $dir ${gb}G -> $((after / 1073741824))G"
else
	log "error: go clean -cache failed on $dir (${gb}G)"; exit 1
fi
