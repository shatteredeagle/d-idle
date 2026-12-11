set -u
go test -c -o /tmp/dv.test ./cmd/d2dview || exit 1
cd cmd/d2dview
run() {
  ok=0; skip=0; fail=0
  for i in $(seq 20); do
    o=$(/tmp/dv.test -test.run '^(TestPacingEndToEnd|TestStrictSteps)$' -test.v 2>&1); rc=$?
    if echo "$o" | grep -q -- '--- SKIP'; then skip=$((skip+1)); elif [ $rc = 0 ] && echo "$o" | grep -q 'strict cadence check ran'; then ok=$((ok+1)); else fail=$((fail+1)); echo "$o" | grep -E 'FAIL|pacing_test' | head -3; fi
  done
  echo "$1 strict-ran=$ok skipped=$skip fail=$fail"
}
run idle
cd - >/dev/null
for i in $(seq 16); do tools/agentrun.sh flakes2 --ttl 400 -- sh -c 'while :; do :; done' >/dev/null 2>&1 & done
sleep 2; cd cmd/d2dview
run loaded
cd - >/dev/null; tools/agentreap.sh flakes2 >/dev/null
