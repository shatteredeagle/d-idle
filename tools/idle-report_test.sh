#!/bin/bash
# Offline test of tools/idle-report.sh on a synthetic queue file.
set -u
here=$(cd "$(dirname "$0")" && pwd); I=$here/idle-report.sh
T=$(mktemp -d); trap 'rm -rf "$T"' EXIT; fails=0
ok() { echo "ok   $1"; }; bad() { echo "FAIL $1"; fails=$((fails+1)); }
now=100000
# window 2 h = 7200 s: [92800,100000]. a: 60 min closed; b overlaps a (30 min extra: union 90 min); c open since 99400 (10 min); d before window.
cat > "$T/q" <<Q
{"id":1,"branch":"agent/a","added":93000,"finished":96600}
{"id":2,"branch":"agent/b","added":96000,"finished":98400}
{"id":3,"branch":"agent/c","added":99400,"finished":null}
{"id":4,"branch":"agent/d","added":1000,"finished":2000}
not json
Q
out=$("$I" --queue "$T/q" --hours 2 --now $now)
echo "$out" | grep -q '^all *100 *20 ' && ok "union of overlapping items, open item runs to now, old item ignored" || { bad "single lane"; echo "$out"; }
printf 'agent/a\tops\nagent/b\tbot\nagent/c\tops\n' > "$T/lanes"
out=$("$I" --queue "$T/q" --lanes "$T/lanes" --hours 2 --now $now)
echo "$out" | grep -q '^ops *70 *50 ' && echo "$out" | grep -q '^bot *40 *80 ' && ok "per lane from a lane map" || { bad "lanes"; echo "$out"; }
"$I" --queue "$T/none" 2>/dev/null; [ $? = 2 ] && ok "missing queue exits 2" || bad "missing file"
[ "$fails" = 0 ] && echo "idle-report_test: all ok" || { echo "idle-report_test: $fails failed"; exit 1; }
