#!/usr/bin/env bash
# Test of tools/ci/cfgpin_check.sh with a fake effcfg and fake branch data. No go, nothing started.
set -u
C=$(cd "$(dirname "$0")" && pwd)/cfgpin_check.sh
T=$(mktemp -d); trap 'rm -rf "$T"' EXIT; fails=0
ok() { echo "ok   $1"; }; bad() { echo "FAIL $1"; fails=$((fails+1)); }
echo '{"config_hash": "aaaaaaaaaaaa"}' > "$T/g.json"
eff() { echo "echo '{\"schema\":1,\"mode\":\"app\",\"files\":{\"hash\":\"zzzz\"},\"hash\":\"$1\"}'"; }
run() { CFGPIN_GATES=$T/g.json "$@" "$C" 2>&1; }
out=$(run env CFGPIN_EFFCFG="$(eff aaaaaaaaaaaa)" CFGPIN_BRANCH=main); rc=$?; [ $rc = 0 ] && echo "$out" | grep -q 'cfgpin: ok' && ok "equal hash: ok" || bad "equal: $rc $out"
out=$(run env CFGPIN_EFFCFG="$(eff bbbbbbbbbbbb)" CFGPIN_BRANCH=main); rc=$?; [ $rc = 1 ] && echo "$out" | grep -q 'FAIL: cfgpin: .*aaaaaaaaaaaa.*bbbbbbbbbbbb' && ok "main, stale pin: FAIL, names both hashes" || bad "main: $rc $out"
out=$(run env CFGPIN_EFFCFG="$(eff bbbbbbbbbbbb)" CFGPIN_BRANCH=agent/x CFGPIN_CHANGED=$'docs/a.md\ntools/x.sh'); rc=$?; [ $rc = 0 ] && echo "$out" | grep -q 'WARN: cfgpin' && ok "branch not touching config: WARN, exit 0" || bad "warn: $rc $out"
out=$(run env CFGPIN_EFFCFG="$(eff bbbbbbbbbbbb)" CFGPIN_BRANCH=agent/x CFGPIN_CHANGED=$'internal/knobs/k.go'); rc=$?; [ $rc = 1 ] && echo "$out" | grep -q 'changes code or data' && ok "branch touching internal/: FAIL" || bad "touch: $rc $out"
out=$(run env CFGPIN_EFFCFG="echo not json" CFGPIN_BRANCH=main); rc=$?; [ $rc = 1 ] && echo "$out" | grep -q 'printed no hash' && ok "effcfg output without a hash: FAIL" || bad "nohash: $rc $out"
echo '{"schema":1}' > "$T/n.json"; out=$(CFGPIN_GATES=$T/n.json CFGPIN_EFFCFG="$(eff x)" "$C" 2>&1); [ $? = 0 ] && echo "$out" | grep -q 'no config_hash' && ok "no pin in the file: nothing to compare" || bad "nopin: $out"
[ "$fails" = 0 ] && echo "all ok" || { echo "$fails failed"; exit 1; }
