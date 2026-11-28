#!/usr/bin/env bash
# Offline test of tools/preflight-local.sh in a scratch repo with stub checks and a fake `go` (card mergefix, TASK-1148).
set -u
src=$(cd "$(dirname "$0")/../../.." && pwd)/tools/preflight-local.sh
t=$(mktemp -d); trap 'rm -rf "$t"' EXIT
pass=0 failn=0
check() { if [ "$2" = "$3" ]; then pass=$((pass + 1)); else echo "FAIL: $1: want exit $2, got $3"; echo "$4" | sed 's/^/    /'; failn=$((failn + 1)); fi; }
G="git -c user.name=t -c user.email=t@t"

git init -q --bare -b main "$t/o.git"
git clone -q "$t/o.git" "$t/r" 2>/dev/null
cd "$t/r" || exit 1
git checkout -q -b main
mkdir -p tools/ci tools/backlog tools/contracts backlog/tasks "$t/bin"
cp "$src" tools/preflight-local.sh
printf '#!/bin/sh\necho "hygiene ok"\n' >tools/ci/check.sh
printf 'print("backlog check: 0 finding(s)")\n' >tools/backlog/check.py
printf 'print("contracts ok")\n' >tools/contracts/check.py
chmod +x tools/ci/check.sh tools/preflight-local.sh
printf 'shared line\n' >code.go.txt
printf -- '---\nid: TASK-1\n---\nbody\n' >"backlog/tasks/task-1 - a card.md"
$G add -A && $G commit -qm base && git push -q origin main
printf '#!/bin/sh\n[ "$1 $2" = "run ./cmd/leakcheck" ] && { [ -f LEAK ] && { echo "1 hits"; exit 1; }; echo "leakcheck ok"; exit 0; }\nexit 0\n' >"$t/bin/go"
chmod +x "$t/bin/go"
export PATH="$t/bin:$PATH"

git checkout -q -b agent/x
printf 'mine\n' >new.txt && $G add -A && $G commit -qm mine
out=$(tools/preflight-local.sh 2>&1); check "clean branch passes" 0 $? "$out"

printf 'dirty\n' >>code.go.txt
out=$(tools/preflight-local.sh 2>&1); check "dirty tree fails" 1 $? "$out"
git checkout -q -- code.go.txt

touch LEAK; git add LEAK; $G commit -qm leak
out=$(tools/preflight-local.sh 2>&1); check "leakcheck hit fails" 1 $? "$out"
git rm -q LEAK; $G commit -qm unleak

# main and the branch change the same line: a code conflict fails, a card conflict alone is left to the queue
git checkout -q main
printf 'theirs\n' >code.go.txt; printf -- '---\nid: TASK-1\n---\nbody theirs\n' >"backlog/tasks/task-1 - a card.md"
$G commit -qam theirs && git push -q origin main
git checkout -q agent/x
printf -- '---\nid: TASK-1\n---\nbody mine\n' >"backlog/tasks/task-1 - a card.md"; $G commit -qam "card only"
out=$(tools/preflight-local.sh 2>&1); check "card-only conflict is left to the queue" 0 $? "$out"
echo "$out" | grep -q "info  conflict in backlog/tasks/task-1 - a card.md" || { echo "FAIL: card conflict not named"; failn=$((failn + 1)); }
printf 'mine changed\n' >code.go.txt; $G commit -qam "code"
out=$(tools/preflight-local.sh 2>&1); check "code conflict fails" 1 $? "$out"
echo "$out" | grep -q "cannot resolve: code.go.txt" || { echo "FAIL: code conflict not named"; echo "$out"; failn=$((failn + 1)); }

echo "preflight_local_test: $pass passed, $failn failed"
[ "$failn" = 0 ]
