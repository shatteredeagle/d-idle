#!/bin/bash
# Offline test of status_doc.sh and status_commit.sh on a fixture ledger (a real d2scenario built from this tree).
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd); repo=$(cd "$here/../.." && pwd)
t=$(mktemp -d); trap 'rm -rf "$t"' EXIT
fail() { echo "FAIL: $*" >&2; exit 1; }
(cd "$repo" && go build -o "$t/d2scenario" ./cmd/d2scenario)
line() { # scenario class seed setup verdict started
	printf '{"v":1,"run":"j%s/%s/%s/%s","scenario":"%s","class":"%s","seed":%s,"stability":"candidate","verdict":"%s","setup":"%s","bot_commit":"a","d2d_sha256":"b","host":"builder","virtual_min":1,"wall_s":1,"event":"nightly","branch":"main","started":"%s"}\n' "$6" "$1" "$2" "$3" "$1" "$2" "$3" "$5" "$4" "$6"
}
{ line a.cheated Paladin 11 IMPOSSIBLE GREEN 2027-01-02T01:00:00Z
  line a.cheated Paladin 11 IMPOSSIBLE RED 2027-01-02T02:00:00Z
  line a.mixed Paladin 11 IMPOSSIBLE GREEN 2027-01-02T01:00:00Z
  line a.mixed Paladin 11 SETUP GREEN 2027-01-02T02:00:00Z; } >"$t/ledger.jsonl"
# a throwaway repo with copies of the two scripts and the tiers file (the scripts find the repo from their own path)
r="$t/repo"; mkdir -p "$r/tools/provingground/scenarios" "$r/docs/process"
cp "$here/status_doc.sh" "$here/status_commit.sh" "$r/tools/provingground/"
cp "$here/scenarios/tiers.json" "$r/tools/provingground/scenarios/"
git -C "$r" init -q; git -C "$r" -c user.name=t -c user.email=t@t commit -q --allow-empty -m init
export D2SCENARIO="$t/d2scenario"
cd "$r"
tools/provingground/status_commit.sh "$t/ledger.jsonl" >"$t/out1" || fail "first run: $(cat "$t/out1")"
grep -q 'committed' "$t/out1" || fail "first run made no commit: $(cat "$t/out1")"
doc=docs/process/proving-ground-status.md
grep -q 'Newest run in this view: 2027-01-02' "$doc" || fail "newest date missing"
grep -q 'Mechanics-only rows: 1 of 2' "$doc" || fail "mechanics-only count"
! grep -q 'cheated-only' "$doc" || fail "old cheated-only flag still on the page"
grep '^| a.cheated ' "$doc" | grep -q '| IMPOSSIBLE | impossible | unknown |' || fail "setup class / integrity of the impossible row"
grep '^| a.mixed ' "$doc" | grep -q '| SETUP | generated | unknown |' || fail "setup class of the generated row"
git log -1 --format=%s | grep -q 'newest ledger run 2027-01-02' || fail "commit message"
tools/provingground/status_commit.sh "$t/ledger.jsonl" >"$t/out2"
grep -q 'unchanged' "$t/out2" || fail "second run must not commit: $(cat "$t/out2")"
[ "$(git rev-list --count HEAD)" = 2 ] || fail "commit count"
echo "status_doc_test: ok"
