#!/bin/bash
# Offline test of wire.sh (run: bash tools/provingground/sidecar/wire_test.sh). A fake start.sh records its call; nothing is launched.
here=$(cd "$(dirname "$0")" && pwd)
T=$(mktemp -d); trap 'rm -rf "$T"' EXIT
printf '#!/bin/sh\necho "start $* base=$SIDECAR_BASE" >> "$CALLS"\n' > "$T/fake"; chmod +x "$T/fake"
export CALLS=$T/calls SIDECAR_START=$T/fake
fail=0; ck() { if eval "$2"; then echo "ok   $1"; else echo "FAIL $1"; fail=1; fi; }
unset SIDECAR SIDECAR_BASE
"$here/wire.sh" A1 2>/dev/null; ck "base unset refused (rc 2)" '[ $? -eq 2 ] && [ ! -e $CALLS ]'
mkdir -p "$T/b/A1"; export SIDECAR_BASE=$T/b
SIDECAR=0 "$here/wire.sh" A1; ck "SIDECAR=0 starts nothing" '[ $? -eq 0 ] && [ ! -e $CALLS ] && [ ! -d $T/b/A1/pprof ]'
"$here/wire.sh" A1; ck "default on: start called once with the arm and base" '[ "$(cat $CALLS)" = "start A1 base=$T/b" ]'
ck "pprof run dir exists" '[ -d $T/b/A1/pprof ]'
"$here/wire.sh" 2>/dev/null; ck "no arm refused" '[ $? -eq 2 ]'
exit $fail
