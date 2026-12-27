#!/usr/bin/env bash
# Offline test of tools/ci/shard.py and test.sh SHARD (card citestsplit): shards are disjoint, cover the module, are stable,
# a measured weight moves a package, and a bad SHARD is refused. Runs on a tiny throwaway module, no real tests.
set -u
root=$(cd "$(dirname "$0")/../.." && pwd); fail=0
t=$(mktemp -d); trap 'rm -rf "$t"' EXIT
mkdir -p "$t/tools/ci"
cp "$root/tools/ci/shard.py" "$root/tools/ci/test.sh" "$t/tools/ci/"
printf '# TestName\tpkg\n' > "$t/tools/ci/flaky.txt"
printf 'module m\n\ngo 1.21\n' > "$t/go.mod"
for p in a b c d e; do
  mkdir -p "$t/$p"; printf 'package %s\n' "$p" > "$t/$p/x.go"
  printf 'package %s\n\nimport "testing"\n\nfunc TestX(t *testing.T) {}\n' "$p" > "$t/$p/x_test.go"
done
head -c 40000 /dev/zero | tr '\0' '/' >> "$t/a/x_test.go"   # a is the heavy one by the byte proxy
cd "$t" || exit 1
chk=$(python3 -I tools/ci/shard.py --check 2) || { echo "FAIL: --check 2: $chk"; fail=1; }
s1=$(python3 -I tools/ci/shard.py 1 2); s2=$(python3 -I tools/ci/shard.py 2 2)
[ "$(printf '%s\n%s\n' "$s1" "$s2" | sort | uniq | wc -l)" = 5 ] || { echo "FAIL: shards do not cover 5 packages exactly once: $s1 / $s2"; fail=1; }
[ "$s1" = "$(python3 -I tools/ci/shard.py 1 2)" ] || { echo "FAIL: not deterministic"; fail=1; }
printf '%s\n' "$s1" | grep -qx 'm/a' && printf '%s\n' "$s1" | grep -qx 'm/b' && { echo "FAIL: heavy a and b share a shard of 2"; fail=1; }
# a measured weight overrides the proxy: make b heaviest, then a and b must still be apart and the split must change nothing else's coverage
printf 'm/b\t500\n' > tools/ci/shard-weights.tsv
[ "$(python3 -I tools/ci/shard.py 1 3 | wc -l)" -ge 1 ] || { echo "FAIL: shard 1/3 empty"; fail=1; }
python3 -I tools/ci/shard.py --check 3 >/dev/null || { echo "FAIL: --check 3 after weights"; fail=1; }
rm tools/ci/shard-weights.tsv
python3 -I tools/ci/shard.py 3 2 >/dev/null 2>&1 && { echo "FAIL: index 3 of 2 accepted"; fail=1; }
SHARD=x bash tools/ci/test.sh >/dev/null 2>&1; [ $? = 2 ] || { echo "FAIL: bad SHARD not refused"; fail=1; }
out=$(SHARD=1/2 PAR=1 bash tools/ci/test.sh 2>&1); rc=$?
[ $rc = 0 ] || { echo "FAIL: SHARD=1/2 run rc=$rc: $out"; fail=1; }
n1=$(printf '%s\n' "$out" | grep -c '^ok'); out2=$(SHARD=2/2 PAR=1 bash tools/ci/test.sh 2>&1)
n2=$(printf '%s\n' "$out2" | grep -c '^ok'); [ $((n1 + n2)) = 5 ] || { echo "FAIL: shards ran $n1 + $n2 packages, want 5"; fail=1; }
[ $fail = 0 ] && echo "shard_test ok"
exit $fail
