---
id: TASK-74866
title: 'sorcdodge: evid.missile-dodge Sorceress/11 RED, Paladin/11 GREEN (mechanics-only, Unverified)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-17T14:42:00Z'
labels:
  - bot
  - bug
  - lane-hero
dependencies: []
priority: medium
ordinal: 68957000
card: "sorcdodge"
no_milestone: "missile dodge evidence"
branch: agent/sorcdodge
partial: true
partial_reason: "investigation card, no code change in this branch"
lane: next
verified: offline
result: "OBSOLETE: superseded by commit 02a81f0191 (missiledodgehero, card 76080), which deleted the combat.missileDodge knob and the sidestep code; the evid.missile-dodge row no longer applies. Not verified live. Earlier result: Cause named, no play change: Sorceress/11 only ever had class 7 = spike1 (Blood Moor Quill Rat spike, S: id-to-name from docs/probes/darklaunch-ready-combat-2026-12-03.md lines, not re-read offline) in flight; kind comes from MissileKindByName(name) in internal/d2/missiles.go (firewall|hydra|chaos|lightning substrings), spike1 matches none so it is MissileOther by design and the rule logs seen-other-kind. The kind table is not missing class 7 (MissileByID resolves it, unknown id also gives Other). The Gloam bolts the scenario spawns were not listed in that run (killed or not cast: U). Paladin class 320 is a dangerous-kind row (seen-far), which row U (no tables offline). Fix would touch tools/provingground/scenarios/evidence.json (lab/ship owner: spawn a monster whose missile is in the table and wait for a cast, or count seen-other-kind spike1 as not a dodge case) and, only if spike1 should dodge, MissileKindByName in internal/d2/missiles.go (core) plus a kind row; patch is in the report. Pin test internal/combat/dodge_pin_test.go. Not verified live."
evidence: "merged on origin/main; offline tests named in the result; no live run (board-drift-1229c)"
owns:
  - "internal/combat/dodge.go"
  - "internal/combat/dodge_pin_test.go"
exclusive: []
contracts: []
lane_note: "bclean-todo1 2026-12-20: kept To Do; fresh lab finding of 2026-12-17 with a concrete ask (investigate before any play change)."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Lab prep run 2026-12-17 09:23 on labprep@4d4e0ca5b (run record labprep/provingground-out/20261217-092319/, written by lane-lab), Unverified, setup CHEATED. evid.missile-dodge Pala/11 GREEN; Sorc/11 RED: assertion needs a 'combat evidence' line with rule=missileDodge and outcome sidestep|held|no-room, got 0 lines. The matcher is fine (the Paladin run matches). The Sorc bot.log has only rule missileDodge outcome seen-other-kind class 7 (missiles 1; internal/combat/dodge.go:148 noteMissilesUnmet: the missile's kind is MissileOther, so the rule never sees a dangerous one) plus threatDodge kill-shooter; the Paladin log shows seen-far nearest 43 class 320 and passes. Whether the Sorc fixture spawns a monster whose missile class is not in the dangerous kinds, or the kind table lacks class 7, is U. Ask: investigate first; no play change before a pin. Confirms combat.missileDodge stays dark in dlgradbot. Done when the cause is named.
<!-- SECTION:DESCRIPTION:END -->
