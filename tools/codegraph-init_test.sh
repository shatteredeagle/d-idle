#!/bin/bash
# Offline test of tools/codegraph-init.sh with a fake codegraph-d2, load file and df.
set -u
here=$(cd "$(dirname "$0")" && pwd); S=$here/codegraph-init.sh
T=$(mktemp -d); trap 'rm -rf "$T"' EXIT; fails=0
ok() { echo "ok   $1"; }; bad() { echo "FAIL $1"; fails=$((fails+1)); }
mkdir "$T/wt"
printf '#!/bin/sh\nmkdir -p .codegraph && echo x > .codegraph/db\necho called >> "%s/calls"\n' "$T" > "$T/fake"; chmod +x "$T/fake"
export CG_BIN=$T/fake
echo "1.0 1 1 1/1 1" > "$T/load"; export CG_LOADAVG_FILE=$T/load
printf '#!/bin/sh\necho Filesystem\necho "x 1 1 %s 1 /"\n' 52428800 > "$T/df"; chmod +x "$T/df"; export CG_DF_CMD=$T/df
out=$("$S" --dir "$T/wt"); [ $? = 0 ] && [ -f "$T/calls" ] && echo "$out" | grep -q 'indexed' && ok "runs and reports size" || bad "run: $out"
rm -f "$T/calls"; echo "41.0 1 1 1/1 1" > "$T/load"
out=$("$S" --dir "$T/wt"); [ ! -f "$T/calls" ] && echo "$out" | grep -q 'load1 41' && ok "skips on load" || bad "load: $out"
echo "1.0 1 1 1/1 1" > "$T/load"; printf '#!/bin/sh\necho Filesystem\necho "x 1 1 1048576 1 /"\n' > "$T/df"
out=$("$S" --dir "$T/wt"); [ ! -f "$T/calls" ] && echo "$out" | grep -q 'free disk 1 GB' && ok "skips on disk" || bad "disk: $out"
out=$(CG_BIN=/nonexistent/x "$S" --dir "$T/wt"); [ $? = 1 ] && echo "$out" | grep -q 'not found' && ok "missing binary refused" || bad "missing: $out"
[ "$fails" = 0 ] && echo "codegraph-init_test: all ok" || { echo "codegraph-init_test: $fails failed"; exit 1; }
