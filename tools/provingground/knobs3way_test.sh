#!/bin/bash
# Offline test of knobs3way.sh diff and check with a fake effcfg and tiny fixtures (card cfg3way).
set -u
here=$(cd "$(dirname "$0")" && pwd); k=$here/knobs3way.sh
t=$(mktemp -d); trap 'rm -rf "$t"' EXIT
mkdir "$t/sc"
cat > "$t/sc/a.json" <<'J'
{"scenarios":[{"id":"row.one","trigger":{"knobs":{"combat.x":1}}}]}
J
cat > "$t/eff" <<'J'
#!/bin/sh
case "$*" in
--app) echo '{"knobs":{"a.k":{"value":1},"b.k":{"value":0},"combat.x":{"value":0}}}' ;;
--lab) echo '{"knobs":{"a.k":{"value":0},"b.k":{"value":0},"combat.x":{"value":0}}}' ;;
*) echo '{"knobs":{"a.k":{"value":0},"b.k":{"value":5},"combat.x":{"value":1}}}' ;;
esac
J
chmod +x "$t/eff"; export KNOBS3WAY_EFFCFG="$t/eff"
fail=0
t1() { # name want-rc want-text cmd...
  n=$1 rc=$2 txt=$3; shift 3; out=$("$@" 2>&1); got=$?
  if [ $got -ne "$rc" ] || ! printf '%s' "$out" | grep -qF -- "$txt"; then echo "FAIL $n (rc $got): $out"; fail=1; else echo "ok   $n"; fi
}
cat > "$t/ok.txt" <<'J'
dropped old.k
allow b.k
arm good row.one combat.x=1,b.k=5
arm legacy - old.k=3 declared=old.k legacy=1
J
cat > "$t/bad.txt" <<'J'
dropped old.k
arm undeclared row.one combat.x=1,zzz.k=2
arm newdropped - old.k=3 declared=old.k
J
t1 check-ok 0 "0 violation" "$k" check --arms "$t/ok.txt" --scenarios "$t/sc"
t1 check-undeclared 1 "knob zzz.k is not in row row.one" "$k" check --arms "$t/bad.txt" --scenarios "$t/sc"
t1 check-dropped 1 "old.k is dropped from new arms" "$k" check --arms "$t/bad.txt" --scenarios "$t/sc"
t1 check-badline 1 "cannot parse" "$k" check --arms <(echo "arm onlyname") --scenarios "$t/sc"
t1 diff-three-way 0 "a.k" "$k" diff good --arms "$t/ok.txt" --scenarios "$t/sc"
t1 diff-counts 0 "3 knob(s) differ" "$k" diff good --arms "$t/ok.txt" --scenarios "$t/sc"
t1 diff-fails-undeclared 1 "FAIL: knobs3way" "$k" diff --knobs "q.k=1" --arms "$t/ok.txt" --scenarios "$t/sc"
t1 missing-row 1 "row nope not found" "$k" check --arms <(echo "arm r nope a.k=1 declared=a.k") --scenarios "$t/sc"
exit $fail
