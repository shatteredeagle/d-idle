---
id: TASK-75142
title: 'keytick: key, click and move take effect at a defined tick under lockstep'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-19T18:12:00Z'
labels:
  - bot
  - bug
  - lane-bot
milestone: m-14
dependencies: []
priority: high
ordinal: 69069000
card: "keytick"
branch: agent/keytick
lane: next
verified: offline
result: "Bot-side fix merged (be4e6336a9): d2dinput.Controller steps one tick after a key, click, rclick, hover or text under lockstep. Box 2 met by later records: stretch 3 (TASK-75169) delayed pair identical through all game boundaries, only the known run-end race differed, later fixed by runendfreeze. Closed by backlog cleanup 2026-12-20. Verified headless on the worker host, not in the live game."
evidence: "merge be4e6336a9; docs/probes/sr-p5-t6-stretch2.md (delayed run no longer diverges at tick 9757) and sr-p5-t6-stretch3.md (A vs C with D2DCTL_DELAY_MS=8 identical for 381,962 records to the run-end race)"
owns:
  - "internal/d2dinput/"
  - "cmd/d2bot/d2dwire.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From sr-p5-t6-stretch section 3 (V): the delayed run diverges at record 62692 (game 1, tick 9757): after 'key i' the state reply shows inventory=1 pad_field=0 panel_tab=3 in the slow run and inventory=0 pad_field=1 panel_tab=-1 in the plain one, so the key is consumed on wall time, not at a step (S; the fork's key path not read, U). The bot call site is cmd/d2bot/d2dwire.go:409 (portal: key i, then reads); any key followed by a read is exposed. Evidence: docs/probes/sr-p5-t6-stretch.md. Full text: docs/research/devctl-exit-cards-2026-12-19.md (position in docs/research/devctl-exit-plan-2026-12-19.md section 5.1). Records tagged V, S or U.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 either the fork applies input before it answers or the bot always steps 1 before it reads a state that depends on the key (decision between the two is made in the card; a fork change is a separate fork card)
- [x] #2 st-style pair (seed 23, 60,000 ticks, autoloot on) with D2DCTL_DELAY_MS=8 on one run compares identical to a plain run; check inventory= in the state text right after 'key i'
- [x] #3 result says verified headless on the worker host, not live game
<!-- AC:END -->
