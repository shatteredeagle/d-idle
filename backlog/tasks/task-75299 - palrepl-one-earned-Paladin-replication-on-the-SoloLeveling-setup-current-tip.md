---
id: TASK-75299
title: 'palrepl: one earned Paladin replication on the SoloLeveling setup, current tip'
status: Verify
assignee:
  - live-agent
created_date: '2026-12-21T18:09:00Z'
labels:
  - ops
  - probe
  - lane-lab
dependencies: []
priority: high
ordinal: 69172000
card: "palrepl"
no_milestone: "SoloLeveling alignment (owner decisions 2026-12-21)"
branch: agent/palrepl2
lane: parked
lane_note: "owner 2026-12-26 (popup): outcome not measured: reopen when a recipe night or door bench measures its metric (live_check) within the ten-card outcome cap"
verified: offline
result: "merged, not verified live: open box needs a live or lab run (Live check (lane-lab): 5 registered seeds, one pinned tip, earned label (docs/process/run-labels.md); line `wr); closed by board-drift-1229d after a git check of the merge. Earlier result: Seeds replaced offline: the first five (6146 6147 6160 6161 6162) were run 2026-12-18 and are spent; the row now carries five never-run seeds 6393-6397, registered in data/seeds/heldout.d/palrepl.json before any run. Not verified live: the lane-lab 5-seed run on one pinned tip is still open (AC2)."
partial: true
partial_reason: 'AC1 offline done; AC2 live box is lane-lab'
live_check: "lane-lab: 5 registered seeds, one pinned tip, earned label (docs/process/run-labels.md); line `writes after start: 0`."
controls: TODO
evidence: "merge 3eee5676ab on origin/main changed files under the card owns (git diff --name-only 3eee5676ab^1 3eee5676ab); drift.py code D before; board-drift-1229d"
board_note: "merged despite Deferred; status corrected by board-drift-1229d (git check of the merge)"
owns:
  - "tools/provingground/scenarios/palrepl.json"
  - "tools/provingground/scenarios/tiers.json"
  - "tools/provingground/golden/setup-banked.tsv"
  - "data/seeds/heldout.d/palrepl.json"
  - "internal/scenario/palrepl_test.go"
  - "docs/probes/palrepl-2026-12-21.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Source: docs/probes/sololeveling-synthesis-2026-12-21.md rank 7 (the replication arm the synthesis names); row ids below are from the seven audit docs `docs/probes/sololeveling-rowbyrow-<class>-2026-12-21.md`. Tags: V read in the audit, S secondary, U unverified; nothing here ran.

SoloLeveling vs ours: Two earned kills ran `sololeveling_paladin_start` with `leveler.gearScore` 1 and `quests.andarielGateLevel` 0 (6140, 6141; decisions.md 2026-12-17, evidence `docs/probes/earned-andariel-f6140-2026-12-18.md`). The fresh default `paladin-normal30-v2` has `gearScore` 0 and gate knob 11 (PAL A1, A2, 9). Owner decision D4 asks for ONE earned replication on the current tip before the default changes.

Metric: at least 5 further registered seeds, no scenario knobs beyond the three above, `writes after start: 0`; at least 2 of the 5 earned kills (card palsldefault reads this).

Owner decision D4: docs/decisions.md line of 2026-12-21 (owner popup, card sldec).

Lever freeze (R3 5.5, owner 2026-12-20): no new knob; data rows and code changes only; one behaviour change per arm group; no default flip without a reading on the new panel.

Review line: 2027-01-04 (14 days after filing): read the metric; if it did not move, revert the row or fold it into a constant.

Seeds are registered before the first run (docs/process/run-labels.md); an unregistered seed makes the run Unverified.

Done when: the change merged with its test, metric read on the next arm group; the card is filed only, work not started.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The change is made as described in the description (data row or code, no new knob) and its test passes
- [ ] #2 Live check (lane-lab): 5 registered seeds, one pinned tip, earned label (docs/process/run-labels.md); line `writes after start: 0`.
<!-- AC:END -->
