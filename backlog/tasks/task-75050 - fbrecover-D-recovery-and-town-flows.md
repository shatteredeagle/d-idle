---
id: TASK-75050
title: 'fbrecover: D: recovery and town flows'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-18T14:42:00Z'
updated_date: '2026-12-18T15:30:00Z'
labels:
  - docs
  - research
  - lane-ops
milestone: m-24
dependencies: []
priority: high
ordinal: 69014000
card: "fbrecover"
branch: agent/fbrecover
lane: now
verified: offline
result: "Closed 2026-12-20 (cleanup TASK-75229): review report only; on main (its findings became corpsebook 75063, guardexitloop 75064, deathholdfarm 75067). Original result: merged, not verified live; review only. Top findings: the fresh-game town corpse pickup returned the gear 192 of 192 times in GK 6150 to 6152 and was booked as failed every time (wall-clock settle wait under lockstep, success test needs found); the field corpse run worked 0 of 142; the goal manager's death hold idles a level goal for 40 percent of the game minutes; a guard exit loop with no portal (314 failed exits); no reset after a second death (7). Five cards proposed as text."
evidence: "docs/probes/fable-review-fbrecover-2026-12-18.md; grep and awk counts on the three GK bot logs of the 2026-12-18 night cache, markers named in section 3; code read with file:line in section 4; tools/preflight-local.sh; cleanup 2026-12-20: docs/probes/fable-review-fbrecover-2026-12-18.md present on origin/main (checked 2026-12-20); merge c9c9443173 (agent/fbrecover)"
owns:
  - "docs/probes/fable-review-fbrecover-2026-12-18.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner go 2026-12-18 (Fable read-only review, one of five parallel agents A-E). Corpse retrieval (58 failed, 19 worked in one 4000-minute run), restock loop stall (213k), farm reset and re-entry, chores in town: coherent flow or a pile of special cases; where they loop or give up wrongly. Output: the report in the owned doc with file:line references, V/U tags, a ranked list, and proposed cards as text only (filed by nobody).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 report with ranked findings, file:line references and proposed cards
<!-- AC:END -->
