#!/usr/bin/env bash
# Dry-run test of tools/macdeploy.sh and tools/macsoak.sh (no ssh, no Mac needed).
set -eu
here=$(cd "$(dirname "$0")" && pwd)
fail() { echo "FAIL: $*" >&2; exit 1; }

o=$("$here/macdeploy.sh" --dry-run --host tester@testhost didle-1.2.3-darwin-arm64.tar.gz) || fail "deploy dry-run"
case $o in *"scp -p didle-1.2.3-darwin-arm64.tar.gz tester@testhost:/tmp/"*) ;; *) fail "no scp line: $o" ;; esac
case $o in *"com.apple.quarantine"*"didle-1.2.3"*) ;; *) fail "no xattr line" ;; esac
case $o in *"didle status"*) ;; *) fail "no next steps" ;; esac
DEPLOY_HOST=tester@testhost "$here/macdeploy.sh" --dry-run didle-1.2.3-darwin-arm64.tar.gz >/dev/null || fail "env host"
"$here/macdeploy.sh" --dry-run didle-1.2.3-darwin-arm64.tar.gz 2>/dev/null && fail "missing host accepted"
"$here/macdeploy.sh" --dry-run --host 'a;b' x-darwin-arm64.tar.gz 2>/dev/null && fail "bad host accepted"
"$here/macdeploy.sh" --dry-run --host me@mac foo.tar.gz 2>/dev/null && fail "bad file name accepted"

s=$("$here/macsoak.sh" --dry-run --bundle /b/didle-1.2.3 --game /g --name Soaka --class Sorceress --hours 1 --out /tmp/x) || fail "soak dry-run"
case $s in *"sample 6 times"*) ;; *) fail "sample count: $s" ;; esac
"$here/macsoak.sh" --dry-run --bundle /b 2>/dev/null && fail "soak missing args accepted"
case $("$here/macsoak.sh" --dry-run --bundle /b --game /g --name S --class Sorceress --plan sorc_x --out /tmp/x) in *"plan=sorc_x"*) ;; *) fail "plan not in header" ;; esac

# verdict 7-points-spent on fake sample logs: lines `plan name=.. source=.. stat=N skill=N ts=T` every 600 s for 80 min
tmp=$(mktemp -d); trap 'rm -rf "$tmp"' EXIT
mk() { # NAME SOURCE STAT SKILL: a folder with 8 plan samples; SOURCE unavailable writes `plan unavailable`
  mkdir "$tmp/$1"; t=1000; : > "$tmp/$1/samples.log"; n=0
  while [ $n -lt 8 ]; do
    if [ "$2" = unavailable ]; then l="plan unavailable ts=$t"; else l="plan name=x source=$2 stat=$3 skill=$4 ts=$t"; fi
    printf '2026-12-08 10:00:00 %s\n' "$l" >> "$tmp/$1/samples.log"; t=$((t + 600)); n=$((n + 1))
  done
}
v7() { "$here/macsoak.sh" --verdict-only "$tmp/$1" | sed -n 's/.*7-points-spent=\([A-Z]*\).*/\1/p'; }
mk spent chosen 0 0;        [ "$(v7 spent)" = PASS ]    || fail "points spent not PASS"
mk banked default 4 4;      [ "$(v7 banked)" = FAIL ]   || fail "points banked not FAIL"
mk noplan none 0 0;         [ "$(v7 noplan)" = FAIL ]   || fail "plan none not FAIL"
mk missing unavailable;     [ "$(v7 missing)" = UNKNOWN ] || fail "missing data not UNKNOWN"
echo "macdeploy_test: ok"
