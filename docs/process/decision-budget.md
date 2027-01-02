# Decision budget: the failing ratchet

> status: current. Owner decisions 2027-01-03 (docs/decisions.md, Q2 knob gate); spec: systemic decision-tree review 2027-01-02 section 5.2 and question 2 (kept on the coordinator's machine, not linked). Card dtbudget-gate (TASK-76349) on top of dtbudget-count (TASK-76347, the counters). Tags: V = run or read in this branch, U = not checked.

## What runs

- Counters and baseline: `tools/ci/decisionbudget.py`, baseline `tools/ci/decision-budget.json` (K knob rows, D data leaves, S decision sites plus literals, L dark/by_design rows plus default-pinned arm overrides; the rules are stored in the JSON).
- Gate: `tools/ci/check.sh --hygiene-only` runs `decisionbudget.py --strict` (so `tools/preflight-local.sh` and the merge queue run it) and `knobbudget.py` (no `--report` mode left; its evidence-row half is unchanged). Any gated number above the baseline, or a baseline file that raises a number against the merge base, exits 1.
- Credit: `tools/sharedgen/sharedgen.py regen` (run at merge, like `docs/knobs.md`) calls `decisionbudget.py --credit`: the baseline is rewritten down to the merged tree and never up. Nothing in the ops repo changes.

## The six rules

| Rule | Enforced by | State |
|---|---|---|
| 1 ratchet, no report mode | `decisionbudget.py --strict` in check.sh; per counter, per D group, per S site, per literal package | enforced (V: unit tests, synthetic trees) |
| 2 credit by baseline rewrite at merge, not banked, not transferable | `--credit` in sharedgen regen; a branch cannot lower the ceiling for another branch, and a branch that raises a number in the baseline file fails against the merge base | enforced |
| 3 an addition removes at least two from the same decision, not dead stock | knob rows: `knobbudget.py` (group = text before the first dot, a proxy for the decision; dead stock = `tools/ci/decision-deadstock.txt`, one key per line, absent = empty); D, S, L: the per-name ratchet (an addition in a group must be paid by a removal in that group or the group number rises) | knob half and the per-group half enforced; the 2:1 ratio for D, S, L and "same decision" beyond the group name are procedural (U), the architecture owner checks at review; the dead-stock file is not generated yet (the review's inventory is not in the repo) |
| 4 one site per named threshold; P-golden table, one winning layer per cell | S ratchet keeps each named site count from rising (reaching 1 is a deletion card) | the P-golden table does not exist: procedural |
| 5 no third state for dark and by_design: a date, then enabled or deleted | the L counter caps the rows; `tools/darklaunch` keeps the review dates | extension as an outcome is not machine-checked: procedural |
| 6 exemptions only as a line in the guarded block of docs/decisions.md naming card and counter | `decisionbudget.py --strict`; `ownscheck.py` | enforced, see below |

## Rule 6 and the decappend hole

An exemption is one line inside the `## Current truth` block of `docs/decisions.md`:

`- BUDGET-EXEMPT: card=<card key> counter=<K|D|S|L or a full name such as D.boss> <reason, who>`

`decisionbudget.py` reads the lines only inside that block and waives a finding whose name equals the counter or starts with `counter.` for a card of the branch being checked (its name after `agent/` or a card with that `branch:`). The block can change only with `allow-adr: true`, which the coordinator sets only when a brief names the file. Hole closed: the 2027-01-01 append exception of `ownscheck.py` (new lines in `docs/decisions.md` without `allow-adr`) now also refuses any inserted line that contains `BUDGET-EXEMPT`, wherever it lands (V: `test_decisions_budget_exempt_line_appended_fails` fails on the parent commit's `ownscheck.py` and passes after).

## The 2026-12-26 outcome cap

The cap ("ten-card outcome cap", `lane_note` of parked cards) is a coordinator rule; no script in this repo enforces it (V: grep of `tools/`, `docs/process/`, `docs/knobs.md`, `tools/ci/knobbudget.py`). The exemption test that the cap check names is `python3 -I tools/ci/decisionbudget.py --outcome-cap [--branch agent/x]`: exit 0 (EXEMPT) when the branch lowers at least one counter against its merge base, raises none, and its card carries a `verify_by` proof of kind `oracle:`, `scenario:` or `drill:` (differential, or scenario goldens; the mapping to "golden or differential" is U). Such a deletion or merge card does not count against the cap; everything else counts.

## Freeze rule 2

Rule 2 of the 2026-12-20 lever freeze (one measured-failure exemption per card) had no code path (V: grep of `tools/ci/`, `tools/backlog/`); it was used once in five weeks. Under the gate the only exemption is the guarded line above. The text of rule 2 in docs/decisions.md and `docs/process/{fast-lane,threshold-governance,dark-launch}.md` still describes it and the report-only knob count; their change is for the owner or a card that names them (proposed line in the card result).

## Adding a knob now

A synthetic-tree test (`SyntheticBranch` in `tools/ci/test_knobbudget.py`) shows a branch that adds one knob fails `knobbudget.py`, and `test_decisionbudget.py` shows K above baseline fails `--strict`. Both are in `tools/ci/check.sh`, so the branch fails `tools/preflight-local.sh`.
