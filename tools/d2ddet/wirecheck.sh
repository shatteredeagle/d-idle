#!/bin/bash
# Golden wire files against a real headless d2d (card dxwirelive, docs/probes/dx-wirelive.md).
#   usage: tools/d2ddet/wirecheck.sh [D2D_BIN] [extra d2ddet wirecheck flags]
# Default binary: the lab default link ~/d2d-lab/fork/bin/d2d.current. Game data dir: $D2D_DATA or ~/d2d-lab/data.
# One headless engine at a time, private socket and HOME, no window. Run from the repo root, on the worker host, at nice 19.
# The exit code is d2ddet's own: 0 every checked block passes, 1 a block differs, 2 usage or engine did not start.
set -u
BIN=${1:-$HOME/d2d-lab/fork/bin/d2d.current}
[ $# -gt 0 ] && shift
export D2D_DATA=${D2D_DATA:-$HOME/d2d-lab/data}
echo "binary: $(readlink -f "$BIN") sha256 $(sha256sum "$BIN" | cut -d' ' -f1)"
go build -o "${TMPDIR:-/tmp}/d2ddet.$$" ./cmd/d2ddet || exit 2
nice -n 19 "${TMPDIR:-/tmp}/d2ddet.$$" wirecheck -bin "$BIN" -golden internal/d2dctl/testdata/wire "$@"
rc=$?
rm -f "${TMPDIR:-/tmp}/d2ddet.$$"
echo "exit code: $rc"
exit $rc
