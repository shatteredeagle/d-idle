---
id: TASK-75101
title: >-
  andyretry: why the Sorceress retries Andariel every few game minutes without
  getting her below 50%
status: Done
assignee:
  - credit-runner
created_date: '2026-12-19T00:30:00Z'
updated_date: '2026-12-19T03:38:00Z'
labels:
  - bot
  - research
  - lane-bot
milestone: m-22
dependencies: []
priority: high
ordinal: 69031000
card: "andyretry"
branch: agent/andyretry
lane: next
verified: offline
owns:
  - "docs/probes/andariel-retry-2026-12-18.md"
exclusive: []
contracts: []
result: "Closed 2026-12-20 (cleanup TASK-75229): read-only analysis doc on main; its recommendation (gate the retry loop) is carried by the separate retry cards retrycaplab 75149 and bosstry 75158. Original result: docs/probes/andariel-retry-2026-12-18.md: the retry loop is the scenario stand-in player re-tapping Start (taps bypass the act gate, time re-arm every 3600 s) plus three portal trips per start; 0 kills in 86 visits (22 at clvl 18); recommendation: gate the re-tap on a state change (card text in the doc). Docs only, not verified live."
evidence: "read-only greps of the lab run dir: grep boss run / boss decision / act gate / minute / taps.log per arm; zstd -dc stream of the two control rows; no tests (docs only); cleanup 2026-12-20: docs/probes/andariel-retry-2026-12-18.md present on origin/main (checked 2026-12-20); merge e96166797c (agent/andyretry)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From lane-lab's guard-mode status 2026-12-18 19:30 (night-2026-12-18-L arms, seed 6187 on guardone tree c42b5231b): GB6187 has 48 Andariel attempts (best life 56%), GC6187 58 (best 50%), GA6187 14 (best 86%); merc alive 28-34%; the heroes keep re-trying every few game minutes without getting her below about 50%: a retry loop with no gain, not a cast-guard effect (the three guard modes behave alike there). Contrast: the control rows 3007 (2 boss runs: retreat then kill) and 3006 (10 attempts then kill, worst attempt left her at 5%) did get through. Read-only analysis from the lab run logs (night-2026-12-18-L, zstd-compressed .zst logs: zstd -dc streaming; never extract whole files): for 6187 in each arm, per attempt: clvl, life/mana potions in belt, merc alive or not, kit state ('boss kit'), stage/retreat lines ('combat staged: retreat line crossed'), time between attempts, what the hero did in between (restock? leveling? straight back), and compare with the 3006 and 3007 kills (what differed: clvl, merc, potions). Recommend: a gate on retrying (level up or restock or merc revive first), or a rule change; propose cards as text. Docs only.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 per-attempt table for 6187 in the three arms, comparison with the 3006/3007 kills, recommendation
<!-- AC:END -->
