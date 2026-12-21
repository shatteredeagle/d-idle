# Backlog hygiene

> status: current (owner 2026-12-20: "finish the full backlog cleanup and KEEP IT THAT WAY"). Tool: `tools/backlog/hygiene.py`; ratchet file: `tools/backlog/hygiene-baseline.json`; gate: `tools/ci/check.sh`.

## What "clean" means

The backlog is clean when every metric of `python3 -I tools/backlog/hygiene.py` is zero, or non-zero with a baselined count and a reason written in this file (section "Accepted debt"). "Open" below means any status except Done. Each metric prints its count and the first 10 ids.

| metric | what it counts | the rule it encodes |
|---|---|---|
| `no_lane_label` | open cards without a `lane-*` label | every card has exactly one code lane (docs/backlog-howto.md, "Code lanes") |
| `lane_mismatch` | open cards whose lane label is not the lane of their `owns:` paths | the label follows `tools/lanes/check.py --lane-of`; a job across lanes is one card per lane |
| `verify_old_unchecked` | Verify cards older than 21 days with no `live_check:` or `controls:` | Verify is a short waiting room, not a graveyard: it names the live check that will close it |
| `verify_all_ticked` | Verify cards with every acceptance box ticked | merged and fully ticked means Done |
| `done_unticked` | Done cards with unticked boxes and no `partial: true` | a card closes ticked, or says it is partial and why |
| `stale_proposed` | Proposed or To Do cards with no commit on the card file for 60 days | work it, defer it with a note, or close it |
| `dead_dependency` | open cards depending on a Done, missing or Deferred card | a dead chain root: remove the dependency, restore the root, or defer the chain |
| `in_progress_idle` | In Progress cards with no unmerged agent branch (or open merge-queue entry), or no commit for 7 days | In Progress means someone is working on it now |
| `waiting_no_question` | `lane: waiting-owner` cards without `lane_note` | the note IS the question for the owner |
| `parked_no_note` | Deferred or `lane: parked` cards without `lane_note` | parked on purpose, and the note says why |
| `duplicate_titles` | open cards sharing a title | one job, one card |
| `empty_owns` | open cards with empty `owns:` | a card with no files cannot be checked or merged |
| `scheme` | open cards with no `lane:` key, or Deferred cards not on `lane: parked` | planning-lane gaps `check.py` does not fail |

## The ratchet

> status: changed 2026-12-21 (process review R1 #2, card prochyg). The blocking gate is a delta, not the committed baseline.

`python3 -I tools/backlog/hygiene.py` reports and exits 0. The two checks:

- `--check [--vs origin/main]` is the BLOCKING gate (`tools/ci/check.sh`, so CI `checks`, `tools/preflight-local.sh`, the add-time preflight and the worker). It computes every metric for this tree and, with the same code in the same environment, for the `--vs` ref (exported with `git archive`), and exits 1 when any metric is worse. A branch is judged on what it adds: main drifting (a bot commit, the clock, an old baseline) never fails a branch, and a branch that does not touch the backlog cannot fail. When the tree is the base ref there is nothing to compare and it passes; when the ref does not exist it warns and falls back to the committed baseline.
- `--check-baseline` compares with `tools/backlog/hygiene-baseline.json` and is the WARN-ONLY reference: the workflow `.github/workflows/hygiene-baseline.yml` (push to main, daily, manual) runs it. The merge queue judges only the `ci` workflow, so a red `hygiene-baseline` is reported as "other workflow red" and never holds a merge. A red run means the board decayed: the coordinator sends the cards to their lanes, and re-ratchets (`--write-baseline`, still working, coordinator only, after a cleanup merges) so the reference follows the real board.

Clock metrics (`verify_old_unchecked`, `stale_proposed`, `in_progress_idle`) read the wall clock, the local merge-queue file and local branch refs, which a CI clone lacks. In the delta they are enforced only on the worker host (queue file present, or `HYGIENE_CLOCK=1`) and are report-only (`INFO` lines) elsewhere (`HYGIENE_CLOCK=0` forces report-only). The worker host sets nothing: it has the queue file.

Safety argument: the ratchet protects board tidiness, not the build, tests or leaks, so a breach never makes the next merge unsafe. The failure class "a branch adds a violation" is still caught by the delta, on the merged tree the worker judges, and blamed on the right branch (tests: `tools/backlog/test_hygiene.py` class `DeltaGate`, one case per blocking metric, plus the clock metrics on and off the worker host). The class "main drifts" is caught by the warn-only workflow. Red hygiene means: fix the card your branch made worse.

## Check scope (card prochyg, R1 #4b)

`tools/ci/check.sh` asks `tools/ci/checkscope.py` for `full` or `light`. `light` skips only the checker self-tests and the env matrix of `tools/ci/test_generators_env.py` (57 s; its lint half still runs); it applies only when the diff touches none of `tools/`, `data/seeds/`, `ui/tools/`, `.github/`, `lanes/`, `go.mod`, `backlog/config.yml`. Everything else is `full`: main (HEAD is the base, or `GITHUB_REF` is main), an empty or unreadable diff, a missing base, `FULL_CHECKS=1`. Residual risk: a card or data change that exposes an environment dependence in a generator; the lint half and main CI cover it. Test: `python3 -I tools/ci/test_checkscope.py` (sample diffs for docs, cards, a generator, seeds, and a real git repo).

## How lanes keep their cards clean

- A card is closed by the lane that owned it, in the same branch or the next one: tick the boxes, fill `result:`, `evidence:`, `verified:`. Leaving it Verify with all boxes ticked is a finding.
- A Verify card carries `live_check:` (the command, drill or scenario that closes it) or `controls:` (docs/process/variable-control.md). No Verify card without one.
- No card without a `lane-*` label; the label matches the lane of `owns:`.
- A dependency on a Done, Deferred or missing card is removed in the same edit that closes or defers its root.
- Park with `lane: parked` plus `lane_note`; ask the owner with `lane: waiting-owner` plus a `lane_note` that is the question.

## Coordinator routine

Per tick: `python3 -I tools/backlog/hygiene.py`; when a count rose against the last tick, find the card (`--json` lists ids) and send it to its lane. Weekly: run the report, ratchet the baseline down (`--write-baseline` on a `backlog/`-only branch with the tool unchanged), and report the counts to the owner. See the "Backlog hygiene" section of docs/process/coordinator-runbook.md.

## Accepted debt

None yet. The first baseline (2026-12-20) is the debt of that day: the cleanup cards bring each count to zero, and a count that stays above zero gets a line here with its reason.
