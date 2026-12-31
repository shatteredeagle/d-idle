---
id: TASK-75535
title: >-
  gsmanadata: STUDY, where natural mana regen per second and mana potion restore
  amounts live in the game data, and can they be added as data files
status: Done
assignee:
  - credit-runner
created_date: '2026-12-23T11:01:00Z'
updated_date: '2026-12-23T13:10:00Z'
labels:
  - docs
  - research
  - lane-bot
dependencies: []
priority: medium
ordinal: 69293000
card: "gsmanadata"
no_milestone: "data gap of the gswire study (ManaModel)"
branch: agent/gsderivecards
lane: next
verify: live
verified: offline
result: "study doc committed (docs/probes/gsmanadata-study-2026-12-23.md); doc only, no code or data; not verified live (n/a)"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "n/a: doc only"
evidence: "doc read against file:line citations in the doc; no commands run (doc only); verified offline 2026-12-25 (verifysprint): docs-only study; docs/probes/gsmanadata-study-2026-12-23.md present, merge 2fd2f44725"
started: 2026-12-23
owns:
  - "docs/probes/gsmanadata-study-2026-12-23.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Source: docs/probes/gswire-study-2026-12-23.md (agent/gswire 6eaf228868, V file:line in the doc). Coordinator order 2026-12-23: the bot lead cuts the card, the coordinator briefs the worker; gswire (TASK-75533) implementation waits for gscombine and amazonrebuybot on main. Owner decision 2026-12-23: derived gear scores must MATCH SoloLeveling first, diverge only where earned runs show ours does better. ManaModel (internal/gearscore/derive_mana.go) needs mana regen per second and potion restore amounts: no data on main. Read-only study; do not add data in this card.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 doc says where natural mana regeneration per second (by energy, level, class) and mana potion restore amounts (minor/light/regular/greater/super, flat plus percent, per potion tick) live: the game tables (mpq data: ItemStatCost, Misc/potion rows, Skills), the prior art checkout (read-only), the fork data, with file and line; V or U, NO guessing
- [x] #2 doc says whether they can be added as data files in the repo (which file, which package, hashed or not) or are unavailable (then the adapter errors naming the table); no code or data edited
- [x] #3 Live check: n/a: doc only (live check)
<!-- AC:END -->
