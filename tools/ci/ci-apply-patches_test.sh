#!/usr/bin/env bash
# Shell test for ci-apply-patches.sh: a temp repo built from `git archive origin/main`, a fake gh on PATH, no network.
set -euo pipefail
HERE=$(cd "$(dirname "$0")" && pwd); ROOT=$(cd "$HERE/../.." && pwd)
T=$(mktemp -d); trap 'rm -rf "$T"' EXIT
fail() { echo "FAIL: $*"; exit 1; }
SCRIPT=$ROOT/tools/ci/ci-apply-patches.sh
export GIT_AUTHOR_NAME=t GIT_AUTHOR_EMAIL=t@t GIT_COMMITTER_NAME=t GIT_COMMITTER_EMAIL=t@t

# fixture "origin": main = the committed tree of origin/main (or HEAD when there is no origin/main), only what the script reads
REF=origin/main; git -C "$ROOT" rev-parse -q --verify "$REF" >/dev/null || REF=HEAD
mkfix() { # mkfix DIR
  rm -rf "$1"; mkdir -p "$1"; git -C "$ROOT" archive "$REF" .github docs/process tools | tar -x -C "$1"
  git -C "$1" init -q -b main; git -C "$1" add -A; git -C "$1" commit -q -m base
}
# fake gh: logs its arguments; clone/merge act on the fixture, everything else prints canned values
mkdir -p "$T/bin"; cat > "$T/bin/gh" <<'GH'
#!/usr/bin/env bash
echo "gh $*" >> "$FAKE_GH_LOG"
case "$1 $2" in
  "repo view") echo "owner/name" ;;
  "repo clone") git clone -q "$FAKE_ORIGIN" "$4" ;;
  "pr merge") git -C "$FAKE_ORIGIN" merge -q --ff-only ci-rollout-2026-12-27 ;;
  "run list") echo 4242 ;;
  "run view") printf 'test\tsuccess\t120\n' ;;
esac
exit 0
GH
chmod +x "$T/bin/gh"; export PATH="$T/bin:$PATH" FAKE_GH_LOG="$T/gh.log"; : > "$FAKE_GH_LOG"

# 1. a tool missing on main: refused, nothing changed
mkfix "$T/f1"; rm -f "$T/f1/tools/ci/leakscope.sh"; git -C "$T/f1" add -A; git -C "$T/f1" commit -q -m rm
if out=$(bash "$SCRIPT" --check-only --from "$T/f1" --only leakimpl-checks-workflow 2>&1); then fail "missing tool accepted: $out"; fi
echo "$out" | grep -q 'needs tools/ci/leakscope.sh' || fail "no clear message: $out"

# 2. a patch missing on main: refused
mkfix "$T/f2"; if out=$(bash "$SCRIPT" --check-only --from "$T/f2" --only no-such-workflow 2>&1); then fail "missing patch accepted"; fi
echo "$out" | grep -q 'not on origin/main' || fail "no clear message: $out"

# 3. patches that are on main apply in a temp clone; then, once applied, they are skipped
mkfix "$T/f3"; AVAIL=""
for p in leakimpl-nightly-workflow leakimpl-checks-workflow; do [ -f "$T/f3/docs/process/$p.patch" ] && AVAIL="$AVAIL,$p"; done
AVAIL=${AVAIL#,}
if [ -z "$AVAIL" ]; then echo "SKIP 3/4: no leakimpl patch on this ref"; else
  out=$(bash "$SCRIPT" --check-only --from "$T/f3" --only "$AVAIL" 2>&1) || fail "apply refused: $out"
  echo "$out" | grep -q 'plan ok' || fail "no plan line: $out"
  for p in ${AVAIL//,/ }; do git -C "$T/f3" apply "docs/process/$p.patch" 2>/dev/null || git -C "$T/f3" apply "$T/f3/docs/process/$p.patch"; done
  git -C "$T/f3" add -A; git -C "$T/f3" commit -q -m applied
  out=$(bash "$SCRIPT" --check-only --from "$T/f3" --only "$AVAIL" 2>&1) || fail "second run failed: $out"
  echo "$out" | grep -q 'already applied' || fail "applied patch not skipped: $out"
  echo "$out" | grep -q 'nothing to do' || fail "no nothing-to-do: $out"

  # 4. full flow with the fake gh: PR, merge, watch, per-job times, nightly dispatch
  mkfix "$T/f4"; export FAKE_ORIGIN="$T/f4"
  out=$(cd "$T" && CIROLLOUT_SLEEP=0 bash "$SCRIPT" --yes --only "$AVAIL" 2>&1) || fail "full flow failed: $out"
  echo "$out" | grep -q 'merged commit' || fail "no merge: $out"
  grep -q 'workflow run ci-nightly.yml --repo owner/name' "$FAKE_GH_LOG" || fail "no nightly dispatch"
  grep -q 'pr create --repo owner/name' "$FAKE_GH_LOG" || fail "no PR"
  git -C "$T/f4" diff --quiet HEAD~1 -- .github && fail "main has no workflow change"
fi
echo "ci-apply-patches_test: ok"
