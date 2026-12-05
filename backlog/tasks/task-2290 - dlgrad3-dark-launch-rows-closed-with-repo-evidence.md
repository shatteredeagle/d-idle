---
id: TASK-2290
title: 'dlgrad3: close dark-launch rows that the repo evidence supports, lower the cap'
status: In Progress
assignee:
  - live-agent
created_date: '2026-12-05T20:00:00Z'
updated_date: '2026-12-05T20:00:00Z'
labels:
  - bot
  - chore
dependencies: []
priority: high
ordinal: 760000
card: "dlgrad3"
no_milestone: "owner priority 2026-12-05"
branch: agent/dlgrad3
lane: now
verified: offline
evidence: "Ledger runtime state (loot.rulesEngine closed clean 2026-11-28, value 1 equals the code default); docs/probes/paladin-gate-confirm-2026-12-05.md and paladin-damage-experiment-2026-12-04.md (boss.retreat: shipped default is the encounter rows, knob 1 is the arena lever); docs/probes/gradwave-2026-11-29.md and darklaunch-ready-combat-2026-12-03.md (the other enabled rows are HOLD with named missing proof)."
result: "Dark coordinator rows 6 to 4: loot.rulesEngine synced to enabled (the closed-clean line report.py asked for), boss.retreat by_design (owner decision 2026-12-03, no behaviour change, [dark-launch] tag dropped from the knob text), merc.rehireRatio and bot.savePointInPlace review dates extended with a reason; cap 6 to 5. Not closed: antidoteNormal, respec.driver, the savePoint owner rows (no proof, owner gates); enabled rows arbiterControl, arbiterFamilies, checkpointEnable, standOK, missileDodge, stepExec, advisor stay (named missing proof in the probes above). No code default changed."
controls: "no behaviour change; rollback is a revert of the data files."
owns:
  - "data/darklaunch/loot.rulesEngine.json"
  - "data/darklaunch/boss.retreat.json"
  - "data/darklaunch/merc.rehireRatio.json"
  - "data/darklaunch/bot.savePointInPlace.json"
  - "data/darklaunch-cap.json"
  - "internal/env/tuning_boss.go"
  - "docs/knobs.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: owner priority 2026-12-05, the dark-launch cap blocks new branches. Done when: every row the repo evidence supports is closed and the cap follows the count.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 every row classified with evidence (report)
- [x] #2 cap lowered to the real count plus room for one row
<!-- AC:END -->
