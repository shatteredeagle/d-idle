#!/usr/bin/env bash
# Offline test of rerun-cancelled.sh with a fake gh: only a cancelled run that had jobs and has no newer success is re-run.
set -u
root=$(cd "$(dirname "$0")/../.." && pwd); fail=0
t=$(mktemp -d); trap 'rm -rf "$t"' EXIT
cat > "$t/gh" <<'FAKE'
#!/usr/bin/env bash
case "$1 $2" in
  "run list") cat <<'J'
[{"databaseId":6,"conclusion":"cancelled","createdAt":"2026-12-27T06:00:00Z","headSha":"f"},
 {"databaseId":5,"conclusion":"cancelled","createdAt":"2026-12-27T05:00:00Z","headSha":"e"},
 {"databaseId":4,"conclusion":"success","createdAt":"2026-12-27T04:00:00Z","headSha":"d"},
 {"databaseId":3,"conclusion":"cancelled","createdAt":"2026-12-27T03:00:00Z","headSha":"c"},
 {"databaseId":2,"conclusion":"cancelled","createdAt":"2026-12-27T02:00:00Z","headSha":"b"},
 {"databaseId":1,"conclusion":"failure","createdAt":"2026-12-27T01:00:00Z","headSha":"a"}]
J
  ;;
  "run view") case "$3" in 5) echo 3 ;; 3) echo 3 ;; 6) echo 0 ;; esac ;;
  "run rerun") echo "$3" >> "$FAKE_LOG" ;;
esac
FAKE
chmod +x "$t/gh"
out=$(GH="$t/gh" FAKE_LOG="$t/log" bash "$root/tools/ci/rerun-cancelled.sh"); rc=$?
[ $rc = 0 ] || { echo "FAIL: rc $rc"; fail=1; }
printf '%s\n' "$out" | grep -q 'run 5: .*would re-run' || { echo "FAIL: run 5 not a candidate: $out"; fail=1; }
printf '%s\n' "$out" | grep -q 'run 3' && { echo "FAIL: run 3 is covered by the newer success 4: $out"; fail=1; }
printf '%s\n' "$out" | grep -q 'run 6: cancelled with no jobs' || { echo "FAIL: jobless run 6 not left alone"; fail=1; }
printf '%s\n' "$out" | grep -q '^rerun-cancelled: 1 candidate' || { echo "FAIL: candidate count: $out"; fail=1; }
[ -e "$t/log" ] && { echo "FAIL: dry run called rerun"; fail=1; }
GH="$t/gh" FAKE_LOG="$t/log" bash "$root/tools/ci/rerun-cancelled.sh" --apply >/dev/null
[ "$(cat "$t/log" 2>/dev/null)" = 5 ] || { echo "FAIL: --apply reran: $(cat "$t/log" 2>/dev/null)"; fail=1; }
bash "$root/tools/ci/rerun-cancelled.sh" --bogus >/dev/null 2>&1; [ $? = 2 ] || { echo "FAIL: bad flag exit"; fail=1; }
[ $fail = 0 ] && echo "rerun-cancelled_test: ok"; exit $fail
