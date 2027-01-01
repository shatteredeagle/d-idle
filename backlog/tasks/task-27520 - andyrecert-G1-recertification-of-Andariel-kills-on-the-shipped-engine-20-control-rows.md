---
id: TASK-27520
title: "andyrecert: G1 recertification of Andariel kills on the shipped engine, 20 control runs"
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-10T14:30:00Z'
updated_date: '2026-12-10T15:48:00Z'
labels:
  - ops
  - feature
  - lane-lab
dependencies: []
priority: high
ordinal: 27520000
card: "andyrecert"
branch: agent/andyrecert
no_milestone: "weekly review 2026-12-09 action A-2, release gate G1"
lane: parked
lane_note: "owner 2026-12-26 (popup): outcome not measured: reopen when a recipe night or door bench measures its metric (live_check) within the ten-card outcome cap"
result: "Rows level.fresh-andariel-b-recert and -sorc-b-recert (seeds 6100-6119, spares 6120-6123 and 6130-6133, registered), tiers, golden +2 rows, drain script, judge script printing kills x of 10 per class and a GATE G1 line file, runbook. validate and setup-golden clean; judge tested on synthetic results. No run made. Board pass 2026-12-17: moved Done to Verify, merged with the live check still open: live the 20 runs (live check, docs/live-checks.md)."
ship: on
evidence: weekly review 2026-12-09 actions A-2 and A-4; all phase 2 Andariel evidence is on engine d7e6d7769, the shipped line is didle-line-20261209 (e882f88bd)
verified: offline
live_check: "G1: the 20 control rows (10 Paladin, 10 Sorceress) through tools/provingground/andyrecert.sh; judge prints 'kills x of 10' per class and the GATE G1 line; one earned Paladin kill so far (docs/probes/earned-andariel-f6140-2026-12-18.md)"
owns:
  - "tools/provingground/scenarios/levelfresh.json"
  - "tools/provingground/scenarios/tiers.json"
  - "tools/provingground/golden/setup-banked.tsv"
  - "tools/provingground/andyrecert.sh"
  - "tools/provingground/andyrecert.py"
  - "tools/provingground/andyrecert_test.py"
  - "data/seeds/heldout.d/andyrecert.json"
  - "docs/probes/andyrecert-runbook.md"
exclusive: []
contracts: []
board_note: "agent/andyrecert card merged to origin/main (3aa84dde41, files in owns changed) despite status Deferred; closed by board-drift 2026-12-29 from git, not a live check"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: release gate G1 needs 8 Andariel kills of 10 per class on the shipping engine. Done when: the 20 runs are defined, registered and drainable, and one script says MET or PARTIAL. Data only; no run was made.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 two control rows, 10 seeds each plus spares, registered before any run; tiers and golden updated; validate and setup-golden clean
- [x] #2 drain script (3 slots, window-aware, engine pin check) and runbook
- [x] #3 judge script prints kills x of 10 per class with Earned counts and writes the GATE G1 line file; offline test passes
- [ ] #4 live: the 20 runs (live check, docs/live-checks.md)
<!-- AC:END -->

Backlog cleanup 2026-12-20 (bclean-verify5): stays Verify, lane now. Live check: G1: the 20 control rows (10 Paladin, 10 Sorceress) through tools/provingground/andyrecert.sh; judge prints 'kills x of 10' per class and the GATE G1 line; one earned Paladin kill so far (docs/probes/earned-andariel-f6140-2026-12-18.md)
