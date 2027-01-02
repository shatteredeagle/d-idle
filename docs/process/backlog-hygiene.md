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

> Amended 2027-01-01 (owner, docs/decisions.md section 2027-01-01): the delta gate becomes WARN-ONLY in the merge queue; it no longer blocks a merge. The delta gate is WARN-ONLY (code: TASK-76288; `HYGIENE_STRICT=1` or `--strict` restores the block). The description below is what strict mode blocks on. The `hygiene-baseline` workflow stays warn-only.

> status: changed 2026-12-21 (process review R1 #2, card prochyg). The gate is a delta, not the committed baseline; WARN-ONLY since 2027-01-01 (see the Amended note above; `HYGIENE_STRICT=1` restores the block).

`python3 -I tools/backlog/hygiene.py` reports and exits 0. The two checks:

- WARN-ONLY since 2027-01-01 (owner decision; 18 of 71 queue failures were this gate): a worse metric prints the `WORSE` lines and a `WARN backlog hygiene` line and exits 0, so the queue is not held. `HYGIENE_STRICT=1` (env) or `--strict` restores exit 1 and the `backlog hygiene FAILED` line. The description below is what the strict mode blocks on.
- `--check [--vs origin/main]` is the delta gate (`tools/ci/check.sh`, so CI `checks`, `tools/preflight-local.sh`, the add-time preflight and the worker). It computes every metric for this tree and, with the same code in the same environment, for the `--vs` ref exits 1 only with `--strict`; by default it prints WARN and exits 0 (a warning, not a hold). The base is the merge-base of HEAD and the ref (the commit the branch forked from, exported with `git archive`), not the ref's current tip: in the merge gate HEAD already contains main, so it is the tip there; in the add-time preflight, `preflight-local.sh` and a main CI run that races a newer main, cards that main changed after the fork are not charged to the branch. A branch is judged on what it adds, and one that does not touch the backlog cannot fail. When HEAD is the base there is nothing to compare and it passes; when the ref does not exist it warns and falls back to the committed baseline.
- `--check-baseline` compares with `tools/backlog/hygiene-baseline.json` and is the WARN-ONLY reference: the workflow `.github/workflows/hygiene-baseline.yml` (push to main, daily, manual) runs it. The merge queue judges only the `ci` workflow, so a red `hygiene-baseline` is only logged by mergeq as "WARN other workflow red" and never holds a merge (no needs-you line is written by code; the coordinator sees it in `mergeq list`). Clock metrics are report-only there too (a CI clone has no queue file). A red run means the board decayed: the coordinator sends the cards to their lanes, and re-ratchets (`--write-baseline`, still working, coordinator only, after a cleanup merges) so the reference follows the real board.

Clock metrics (`verify_old_unchecked`, `stale_proposed`, `in_progress_idle`) read the wall clock, the local merge-queue file and local branch refs, which a CI clone lacks. In the delta they are enforced only on the worker host (`HYGIENE_CLOCK=1`, or the default queue file present) and are report-only (`INFO` lines) elsewhere (`HYGIENE_CLOCK=0` forces report-only). The worker must export `HYGIENE_CLOCK=1` explicitly (its settings file), because a non-default `MERGEQ_HOME` hides the queue file; `preflight-local.sh` on a small box is report-only for them.

Known drift path: the auto-Done status sync commits to main without `check.sh` and is not covered by the delta; follow-up in the ops repo is to run `HYGIENE_CLOCK=0 python3 -I tools/backlog/hygiene.py --check --vs origin/main` before that push.

(The delta gate is a warning, not a hold, since 2027-01-01.) Safety argument: the ratchet protects board tidiness, not the build, tests or leaks, so a breach never makes the next merge unsafe. The failure class "a branch adds a violation" is still caught by the delta, on the merged tree the worker judges, and blamed on the right branch (tests: `tools/backlog/test_hygiene.py` class `DeltaGate`, one case per blocking metric, plus the clock metrics on and off the worker host). The class "main drifts" is caught by the warn-only workflow. Red hygiene means: fix the card your branch made worse.

## Check scope (card prochyg, R1 #4b)

`tools/ci/check.sh` asks `tools/ci/checkscope.py` for `full` or `light`. `light` skips only the checker self-tests and the env matrix of `tools/ci/test_generators_env.py` (57 s; its lint half still runs); it applies only when the diff touches none of `tools/`, `data/seeds/`, `data/heroes/`, `data/darklaunch*`, `internal/plandata/`, `ui/tools/`, `.github/`, `lanes/`, `go.mod`, `backlog/config.yml`, `docs/knobs.md` (the real data the self-tests read). Everything else is `full`: main (HEAD is the base, or `GITHUB_REF` is main), an empty or unreadable diff, a missing base, `FULL_CHECKS=1`. Accepted residual risk: a card or docs change that exposes an environment dependence in a generator surfaces only on main CI (the matrix runs on the whole repo); the lint half runs on every branch. Test: `python3 -I tools/ci/test_checkscope.py` (sample diffs for docs, cards, a generator, seeds, and a real git repo).

## How lanes keep their cards clean

- A card is closed by the lane that owned it, in the same branch or the next one: tick the boxes, fill `result:`, `evidence:`, `verified:`. Leaving it Verify with all boxes ticked is a finding.
- A Verify card carries `live_check:` (the command, drill or scenario that closes it) or `controls:` (docs/process/variable-control.md). No Verify card without one. A `verify_by` tag with `proof:` satisfies this rule (docs/decisions.md section 2027-01-01, Verify protocol); `live_check:` or `controls:` is still required for cards without `verify_by` until enforcement stage 3.
- No card without a `lane-*` label; the label matches the lane of `owns:`.
- A dependency on a Done, Deferred or missing card is removed in the same edit that closes or defers its root.
- Park with `lane: parked` plus `lane_note`; ask the owner with `lane: waiting-owner` plus a `lane_note` that is the question.

## Coordinator routine

Per tick: `python3 -I tools/backlog/hygiene.py`; when a count rose against the last tick, find the card (`--json` lists ids) and send it to its lane. Weekly: run the report, ratchet the baseline down (`--write-baseline` on a `backlog/`-only branch with the tool unchanged), and report the counts to the owner. See the "Backlog hygiene" section of docs/process/coordinator-runbook.md.

## Accepted debt

None yet. The first baseline (2026-12-20) is the debt of that day: the cleanup cards bring each count to zero, and a count that stays above zero gets a line here with its reason.
