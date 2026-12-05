#!/usr/bin/env bash
# Runs cmd/leakcheck from a cached binary (tools/leakcheck-bin/, gitignored) keyed by a hash of its sources, so the many
# preflight calls compile it once instead of `go run` rebuilding per call. Same arguments as the command.
set -eu
root=$(cd "$(dirname "$0")/.." && pwd)
cd "$root"
key=$(cat cmd/leakcheck/*.go go.mod | sha256sum | cut -c1-16)
bin=tools/leakcheck-bin/leakcheck-$key
if [ ! -x "$bin" ]; then
	mkdir -p tools/leakcheck-bin
	tmp=$bin.$$
	go build -o "$tmp" ./cmd/leakcheck
	mv -f "$tmp" "$bin"
	# drop stale binaries of older source versions
	for f in tools/leakcheck-bin/leakcheck-*; do [ "$f" = "$bin" ] || rm -f "$f"; done
fi
exec "$bin" "$@"
