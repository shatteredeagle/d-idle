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

`python3 -I tools/backlog/hygiene.py` reports and exits 0. `--check` exits 1 when any count is above the baseline (a metric missing from the baseline counts as 0), and `tools/ci/check.sh` runs it, so existing debt fails nothing but a card that adds debt does. Counts only fall: `--write-baseline` rewrites the file and is run by the coordinator (it is on the `bhygiene` card's owns, and later edits go through a coordinator card) after a cleanup merges, never to excuse a new finding. A red hygiene step means: fix the card that made a count rise.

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
