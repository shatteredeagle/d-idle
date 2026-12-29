#!/usr/bin/env bash
# Tests of tools/worktreegc.sh on a synthetic repo: report only, never deletes.
set -eu
here=$(cd "$(dirname "$0")" && pwd)
fail() { echo "FAIL: $*" >&2; exit 1; }
t=$(mktemp -d); sleeper=""
trap '[ -z "$sleeper" ] || kill "$sleeper" 2>/dev/null; rm -rf "$t"' EXIT
em="t""@""x"; g() { git -c user.name=T -c user.email=$em "$@"; }
g init -q --bare "$t/origin.git" -b main
g clone -q "$t/origin.git" "$t/repo" 2>/dev/null
cd "$t/repo"; g checkout -q -b main 2>/dev/null || true
echo 1 > f; g add f; g commit -qm init; g push -q origin main
for b in merged dirty busy lane-ui-x; do g worktree add -q "$t/wt/$b" -b "agent/$b"; done
g worktree add -q "$t/wt/unmerged" -b agent/unmerged
(cd "$t/wt/unmerged" && echo 2 > g && g add g && g commit -qm u)
echo x > "$t/wt/dirty/untracked"
mkdir -p "$t/wt/busy/sub"; (cd "$t/wt/busy/sub" && exec sleep 300) & sleeper=$!
sleep 0.3
before=$(git -C "$t/repo" worktree list --porcelain; ls "$t/wt")
out=$("$here/worktreegc.sh" --repo "$t/repo")
after=$(git -C "$t/repo" worktree list --porcelain; ls "$t/wt")
[ "$before" = "$after" ] || fail "worktrees changed"
[ -e "$t/wt/merged" ] && [ -e "$t/wt/dirty/untracked" ] || fail "something deleted"
echo "$out" | grep -E "candidate .*agent/merged" > /dev/null || fail "merged worktree not a candidate: $out"
echo "$out" | grep -E "keep +dirty .*agent/dirty" > /dev/null || fail "dirty not kept"
echo "$out" | grep -E "keep +unmerged.*agent/unmerged" > /dev/null || fail "unmerged not kept"
echo "$out" | grep -E "keep +busy \(pid $sleeper\).*agent/busy" > /dev/null || fail "busy not kept: $out"
echo "$out" | grep -E "protected .*lane-ui-x" > /dev/null || fail "lane worktree not protected"
echo "$out" | grep -E "keep +main checkout" > /dev/null || fail "main checkout not kept"
cmds=$(echo "$out" | grep '^git -C .* worktree remove ')
[ "$(echo "$cmds" | wc -l)" = 1 ] || fail "want exactly one remove command: $cmds"
echo "$cmds" | grep -q "wt/merged" || fail "remove command is for the wrong worktree"
for bad in dirty unmerged busy lane-ui-x; do echo "$cmds" | grep -q "wt/$bad" && fail "$bad in the commands"; done
# the report matches git worktree list
[ "$(echo "$out" | grep -c "$t")" -ge "$(git -C "$t/repo" worktree list | wc -l)" ] || fail "report misses worktrees"
# a merged worktree whose HEAD is detached at a merged commit is a candidate too
g -C "$t/repo" worktree add -q --detach "$t/wt/det"
"$here/worktreegc.sh" --repo "$t/repo" | grep -E "candidate .*detached" > /dev/null || fail "detached merged not a candidate"
# --min-idle-days keeps a fresh commit
"$here/worktreegc.sh" --repo "$t/repo" --min-idle-days 5 | grep -E "keep +recent.*agent/merged" > /dev/null || fail "min-idle-days ignored"
# no delete path in the script: the words only appear in printed text or comments
if grep -nE '(^|[;&|(]|\s)(rm|rmdir|mv|unlink)\s' "$here/worktreegc.sh" | grep -v '^\S*:\s*#' | grep -v 'rm -f "\$snap'; then fail "delete verb in script"; fi
grep -n 'worktree remove\|worktree prune' "$here/worktreegc.sh" | grep -vE 'printf|echo|^[0-9]+:#' && fail "remove/prune outside printed text"
echo "worktreegc_test: ok"
