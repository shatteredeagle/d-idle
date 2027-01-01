#!/usr/bin/env bash
# Repo gate: hygiene, Proving Ground smoke (when its paths changed), gofmt, vet. Run from anywhere; exits non-zero on any failure.
# Usage: tools/ci/check.sh [--hygiene-only | --go-only]
#   --hygiene-only  everything above gofmt and vet (the CI `checks` job).
#   --go-only       only gofmt and go vet ./... (the CI `test` job; `checks` already ran the hygiene body, card cifast H2).
set -u
cd "$(git -C "$(dirname "$0")" rev-parse --show-toplevel)"
fail=0
bad() { echo "FAIL: $*"; fail=1; }
go_gate() {
  # --- gofmt ---
  local out
  out=$(gofmt -l $(git ls-files -co --exclude-standard '*.go') 2>&1)
  [ -n "$out" ] && bad "gofmt differs:"$'\n'"$out"
  # --- vet ---
  # PKGS (go list style, space separated) narrows vet to the scope of tools/ci/ciscope.py; unset means the whole repo.
  # Build-tag-only packages (tools/rigs/*, //go:build rigs) are dropped from a scoped list: go vet on one fails with 'build constraints exclude all Go files'.
  local pk=${PKGS:-./...}
  if [ "$pk" != "./..." ]; then
    pk=$(python3 -I tools/ci/ciscope.py --filter $pk) || { echo "FAIL: ciscope --filter"; bad "go vet"; return; }
    [ -n "$pk" ] || { echo "scoped vet: no package with Go files under the default tags"; return; }
  fi
  go vet $pk || bad "go vet"
}
if [ "${1:-}" = "--go-only" ]; then
  go_gate
  [ $fail = 0 ] && echo "go gate ok"
  exit $fail
fi
skipped=0
skip() { echo "SKIPPED: $* (go is not on PATH)"; skipped=$((skipped + 1)); }
summary() { [ "$skipped" = 0 ] || echo "$skipped check(s) SKIPPED: go is not on PATH, the result is partial"; }

# Scope (R1 #4b, tools/ci/checkscope.py): `light` skips only the checker self-tests and the generators env matrix, when the diff touches
# none of tools/, data/seeds, ui/tools, .github, lanes. Unsure or main means `full`. FULL_CHECKS=1 forces full.
scope=$(python3 -I tools/ci/checkscope.py 2>/dev/null); [ "$scope" = light ] || scope=full
echo "check scope: $scope"
selftest() { [ "$scope" = full ] || return 0; python3 -I "$1" >/dev/null 2>&1 || bad "$1"; }
python3 -I tools/ci/test_checkscope.py >/dev/null 2>&1 || bad "tools/ci/test_checkscope.py"
python3 -I tools/ci/test_ciscope.py >/dev/null 2>&1 || bad "tools/ci/test_ciscope.py"

# Files to inspect: tracked plus untracked-not-ignored (so it works before commit).
files() { git ls-files -co --exclude-standard -z; }

# A shared-state check (cardstate, docs hygiene, knob budget, counts) that fails may fail because main is already wrong, not this branch.
# On failure only, rerun it in a throwaway detached worktree of origin/main and say which it is (card alsomain). ALSOMAIN_DIR (tests) names
# an existing tree instead of creating one; ALSOMAIN_REF overrides the ref. No rerun when the check passes.
main_tree=""
main_cleanup() { [ -n "$main_tree" ] && [ -z "${ALSOMAIN_DIR:-}" ] && { git worktree remove --force "$main_tree" >/dev/null 2>&1; rm -rf "$main_tree"; }; main_tree=""; }
trap main_cleanup EXIT
shared() {
  local name=$1; shift
  "$@" && return 0
  fail=1
  if [ -z "$main_tree" ]; then
    if [ -n "${ALSOMAIN_DIR:-}" ]; then main_tree=$ALSOMAIN_DIR
    else
      main_tree=$(mktemp -d) && git worktree add --detach -q "$main_tree" "${ALSOMAIN_REF:-origin/main}" >/dev/null 2>&1 || { echo "$name: could not check out main, cannot say whether it also fails there"; main_tree=""; return 1; }
    fi
  fi
  if (cd "$main_tree" && "$@") >/dev/null 2>&1; then echo "$name: only on this branch (passes on main)"; else echo "$name: also fails on main"; fi
  return 1
}

# --- hygiene: never ship Blizzard bytes or secrets (gotcha 67) ---
# One batched `stat -L` over all files (a stat per file was 33 s of a 20k-file tree, card cifast H3); -L and the skip of unreadable
# paths keep the old `[ -e ]` behaviour.
while IFS=' ' read -r sz f; do
  case "$f" in
    *.mpq|*.MPQ|*.d2s|*.D2S|*.key|*.KEY) bad "forbidden file type: $f" ;;
    *.dc6|*.DC6|*.dcc|*.DCC|*.dt1|*.DT1) bad "game art file: $f (the watch art is read from the user's install at runtime, docs/paperdoll-art-build.md)" ;;
    internal/watch/web/*.png|internal/watch/web/*/*.png|*/web/art/*|*/cache/art/*) bad "art image in the tree: $f (art is never committed or embedded, docs/paperdoll-art-build.md)" ;;
    data/global/excel/*.txt|*/data/global/excel/*.txt) bad "extracted game table: $f" ;;
  esac
  case "$f" in
    */testdata/*|testdata/*) continue ;;
  esac
  [ "$sz" -gt 1048576 ] && bad "file over 1 MB outside testdata: $f ($sz bytes)"
  case "$f" in
    docs/probes/*) [ "$sz" -gt 524288 ] && bad "probe result over 512 KB (cap it: d2drill -cap $f): $f ($sz bytes)" ;;
  esac
done < <(files | xargs -0 stat -L -c '%s %n' 2>/dev/null)

# --- merge-lines.txt of the cards this branch touches must parse (tools/merge_lines_check.py) ---
python3 tools/merge_lines_check.py --changed || fail=1

# --- docs/cards.md is generated and not committed (TASK-116); only check the generator runs ---
python3 -I tools/backlog/cards_md.py --check || fail=1

# --- drift report: moved out of the gate (card cifast H3: 85 s on a loaded box, warn only, never failed). Run it by hand or in the
# nightly: DRIFT=1 tools/ci/check.sh, or python3 -I tools/backlog/drift.py --summary. ---
[ "${DRIFT:-}" = 1 ] && { python3 -I tools/backlog/drift.py --summary || true; }

# --- card state of this branch's cards (result filled, boxes ticked or partial; tools/backlog/cardstate.py): WARN, CARDSTATE_STRICT=1 fails ---
shared cardstate python3 -I tools/backlog/cardstate.py
for t in test_cardstate test_new_task test_check test_drift test_board test_hygiene; do
  selftest tools/backlog/$t.py
done
# --- backlog hygiene delta (docs/process/backlog-hygiene.md): WARN-ONLY since 2027-01-01 (exit 0 with a WARN line; HYGIENE_STRICT=1 makes it fail) when a metric is worse than the same script computes for origin/main
# --- backlog hygiene ratchet (docs/process/backlog-hygiene.md): FAILS only when a metric is worse than the same script computes for origin/main
# (a delta in this environment, no committed baseline; the baseline comparison is the warn-only workflow hygiene-baseline.yml) ---
python3 -I tools/backlog/hygiene.py --check --vs origin/main || fail=1

# --- d2d shim register (docs/d2d-deviations.md): every d2d branch outside the adapters needs a row ---
python3 -I tools/shims/check.py || fail=1
selftest tools/shims/test_check.py

# --- dark-launch ledger: every [dark-launch] knob has a row, no open row past its review-by date (docs/process/dark-launch.md) ---
python3 -I tools/darklaunch/check.py || fail=1
selftest tools/darklaunch/test_check.py

# --- workflow lint (tools/ci/actionlint.sh): WARN only until clean on all workflows and CI has the binary; ACTIONLINT_STRICT=1 fails ---
bash tools/ci/actionlint.sh || fail=1

# --- runner labels: only job ui-mac of didle-release.yml may name labmac / self-hosted (public repo, fork PRs) ---
python3 -I tools/ci/runner_labels.py || fail=1
selftest tools/ci/test_runner_labels.py

# --- docs hygiene (docs/process/docs-hygiene.md): dead links and anchors, banner targets, stale generated blocks FAIL; overdue dark-launch rows and orphan docs WARN ---
shared docs_hygiene python3 -I tools/ci/docs_hygiene.py
selftest tools/ci/test_docs_hygiene.py
# generators byte-identical across git abbrev / TZ / locale / hash seed, and no env-dependent constructs in them (red main 2026-12-20)
# light scope: only the lint half (57 s of env matrix skipped, checkscope.py); the matrix runs on main and when tools/, data/seeds, ui/tools or a generator changes
if [ "$scope" = full ]; then gen_tests=""; else gen_tests="T.test_lint_clean T.test_lint_catches"; fi
# shellcheck disable=SC2086
python3 -I tools/ci/test_generators_env.py $gen_tests >/dev/null 2>&1 || bad "tools/ci/test_generators_env.py (a generated block depends on the environment)"

# --- lane manifest (tools/lanes/lanes.tsv): every tracked or changed file has one lane (FAIL); two code lanes in a branch and a card label that differs from its owns: lane (WARN) ---
python3 -I tools/lanes/check.py || fail=1
selftest tools/lanes/test_check.py

# --- areas manifest vs lane manifest (tools/areas/areas.tsv against tools/lanes/lanes.tsv; red main 2026-12 areavault-knobs): an area line may not put a path in another lane than lanes.tsv does; every bot package has an area. tools/ci/test_areascheck.sh proves a mismatch fails. ---
if command -v go >/dev/null 2>&1; then
  if ! out=$(go test -count=1 ./tools/areas -run 'TestManifestIsWellFormed|TestEveryBotPackageHasAnArea' 2>&1); then bad "areas manifest vs lanes.tsv (tools/areas):"$'\n'"$out"; fi
else skip "areas manifest vs lanes.tsv"
fi

# --- contracts: headers, requirements, knob citations (docs/process/contracts-after-openspec.md 3.8) ---
python3 -I tools/contracts/check.py || fail=1
selftest tools/contracts/test_check.py

# --- held-out seed register (data/seeds/heldout.json + heldout.d/*.json): a malformed register fails ---
python3 -I data/seeds/check.py || fail=1
selftest data/seeds/test_check.py

# --- config pin: release/gates.json config_hash must equal `go run ./cmd/effcfg --app` (FAIL on main, FAIL on a branch that changes code or data, WARN otherwise; tools/ci/cfgpin_check.sh) ---
nice -n 19 bash tools/ci/cfgpin_check.sh || fail=1
[ "$scope" = full ] && { bash tools/ci/test_cfgpin_check.sh >/dev/null 2>&1 || bad "tools/ci/test_cfgpin_check.sh"; }
python3 -I tools/ci/knobs3way_check.py || fail=1
python3 -I tools/ci/test_knobs3way_check.py >/dev/null 2>&1 || bad 'tools/ci/test_knobs3way_check.py'

# --- branch ownership: changed files inside the card's owns:, ADR/decisions/GLOSSARY only with allow-adr (tools/ci/ownscheck.py) ---
# Owns findings and the ADR guard both fail (the 2026-12-01 rollout window has ended; the flag below is a no-op). main and non-agent branches are skipped.
python3 -I tools/ci/ownscheck.py --warn-owns-until 2026-12-01 || fail=1
selftest tools/ci/test_ownscheck.py

# --- threshold governance (P10, docs/process/threshold-governance.md): evidence rows and the rule-3 knob additions both FAIL (owner 2027-01-03; no --report mode left) ---
shared knobbudget python3 -I tools/ci/knobbudget.py
selftest tools/ci/test_knobbudget.py
# --- decision budget (docs/process/decision-budget.md): K, D, S, L above tools/ci/decision-budget.json fail; credit is the baseline rewrite at merge (tools/sharedgen regen) ---
shared decisionbudget python3 -I tools/ci/decisionbudget.py --strict
selftest tools/ci/test_decisionbudget.py

# --- input layer I6: pointer call sites outside the adapters may fall, never rise (docs/design/input-i5-i7.md) ---
shared pointercount python3 -I tools/ci/pointercount.py
selftest tools/ci/test_pointercount.py

# --- combat engine: class and skill literals in internal/combat and internal/power may fall, never rise (card dlv-cleanup, DLVc) ---
shared literalcount python3 -I tools/ci/literalcount.py
selftest tools/ci/test_literalcount.py

# --- no decompiled game code or game data tables (docs/process/gamecode-guard.md) ---
tools/ci/gamecode_guard.sh || fail=1

# --- test heroes: templates valid; a card or ledger line naming a mechanics-only hero says so (docs/process/test-heroes.md) ---
python3 -I tools/hero-kit/herokit.py validate >/dev/null || { python3 -I tools/hero-kit/herokit.py validate; bad "tools/hero-kit validate"; }
python3 -I tools/hero-kit/herokit.py evidence-check >/dev/null || { python3 -I tools/hero-kit/herokit.py evidence-check; bad "tools/hero-kit evidence-check"; }
[ "$scope" = full ] && { python3 -I -m unittest discover -s tools/hero-kit >/dev/null 2>&1 || bad "tools/hero-kit unit tests"; }
python3 -I tools/buildcatalog/check.py --check-index >/dev/null || { python3 -I tools/buildcatalog/check.py --check-index; bad "tools/buildcatalog check"; }
[ "$scope" = full ] && { python3 -I -m unittest discover -s tools/buildcatalog >/dev/null 2>&1 || bad "tools/buildcatalog unit tests"; }

# --- watch UI panel contract: layered CSS, panel scope, no inline styles (tools/uilint, docs/ui-regression-plan.md) ---
go run ./tools/uilint >/dev/null 2>&1 || { go run ./tools/uilint; bad "tools/uilint (watch UI panel contract)"; }

# --- Proving Ground smoke (no game; review 2026-11-28 section 1.2): when the branch touches the runner, the scenario
# package, the Proving Ground tools or a scenario file, the prep half must still prepare and record four heroes on a
# fake d2d. PG_SMOKE=1 forces it; the marker line is required, not only the exit code. It sits above the --hygiene-only
# exit because the merge gate, the preflight and the light CI job stop there (review 12 D1: it ran in no automatic path).
# PG_BASE names the commit to diff against where the merge base is HEAD itself (a push to main: the head before the push). ---
pg_base=${PG_BASE:-$(git merge-base HEAD origin/main 2>/dev/null || git merge-base HEAD main 2>/dev/null || echo HEAD)}
git cat-file -e "$pg_base^{commit}" 2>/dev/null || pg_base=HEAD
pg_changed=$( { git diff --name-only "$pg_base" HEAD; git status --porcelain | cut -c4-; } 2>/dev/null |
  grep -E '^(cmd/d2scenario/|internal/scenario/|tools/provingground/|tools/ci/check\.sh$)' | head -1)
if [ -n "$pg_changed" ] || [ "${PG_SMOKE:-}" = 1 ]; then
  out=$(go run ./cmd/d2scenario smoke 2>&1)
  if echo "$out" | grep -Eq '^smoke: static [0-9]+ scenarios, prep 4, ledger 4, blocked 0$'; then
    echo "pg smoke ok: $(echo "$out" | grep -E '^smoke: static' | tail -1)"
  else
    bad "d2scenario smoke:"$'\n'"$out"
  fi
  bash tools/provingground/nightcheck_test.sh >/dev/null 2>&1 || bad "tools/provingground/nightcheck_test.sh"
  bash tools/provingground/pgenv_test.sh >/dev/null 2>&1 || bad "tools/provingground/pgenv_test.sh"
  bash tools/provingground/rowmetrics_test.sh >/dev/null 2>&1 || bad "tools/provingground/rowmetrics_test.sh"
fi

# --- build tables, combat profiles and the capability table agree (fable review 8; ratchet data/build-cap-ratchet.json) ---
# The first failure's output is kept and printed: a rerun that passes (one flaky run seen 2026-12-07) must not hide which table failed.
if ! out=$(go test -count=1 ./internal/plandata -run TestBuildTablesConsistent 2>&1); then bad "build data consistency (internal/plandata TestBuildTablesConsistent):"$'\n'"$out"; fi

# --- effective config (docs/process/effective-config.md): the app preset and the engine argv deliver every feature of
# release/features.json, and the lab default is the golden one. Offline, a few seconds; the failure names the feature and the knob. ---
if ! out=$(go run ./cmd/effcfg --app --check 2>&1 >/dev/null); then bad "effective config (release/features.json):"$'\n'"$out"; fi
if ! out=$(go test -count=1 ./internal/effcfg 2>&1); then bad "effective config tests (internal/effcfg):"$'\n'"$out"; fi

# --- Windows build gate (tools/ci/windows-check.sh; docs/process/red-main-prevention-2026-12-11.md): GOOS=windows vet and test compile of the Windows job's packages and the changed ones ---
if command -v go >/dev/null 2>&1; then
  if ! out=$(tools/ci/windows-check.sh 2>&1); then bad "windows-check (GOOS=windows vet / test compile):"$'\n'"$out"; fi
  selftest tools/ci/test_windows_check.py
else skip "windows-check (GOOS=windows vet / test compile)"
fi
# --- dated gates that trip in the next 72 h (WARN only, never a FAIL; tools/darklaunch/expiring.py) ---
python3 -I tools/darklaunch/expiring.py || true
selftest tools/darklaunch/test_expiring.py

# --- wire check (card uiwirecheck): every path of the client's recorded replies is promised by the server's shape goldens ---
selftest ui/tools/test_wirecheck.py
if ! out=$(python3 -I ui/tools/wirecheck.py 2>&1); then bad "ui/tools/wirecheck.py:"$'\n'"$out"; fi

[ "${1:-}" = "--hygiene-only" ] && { summary; [ $fail = 0 ] && echo "hygiene ok"; exit $fail; }

go_gate

# Opt-in (CROSSBUILD=1): windows+darwin vet/build of the shipped binaries; the full matrix is the ci.yml crossbuild job.
if [ "${CROSSBUILD:-}" = 1 ]; then tools/ci/crossbuild.sh --quick || fail=1; fi

summary
[ $fail = 0 ] && echo "check ok"
exit $fail
