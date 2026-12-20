---
id: TASK-75142
title: 'keytick: key, click and move take effect at a defined tick under lockstep'
status: Proposed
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
verified: U
partial: true
partial_reason: "AC 2: the delayed pair agrees past tick 9757 to the first game end (record 81373) but a known socket-path artifact in the game-end digest stops d2ddet there; whole-run identity not shown"
result: "Bot-side fix: d2dinput.Controller steps one tick after a successful key, click, rclick, hover or text when the clock is lockstep (a Pacer, or the bot's LateClock with Lockstep()), so the input is applied at a tick boundary before the next read. Verified HEADLESS on the worker host (P5 d2d build, seed 23, 60,000 ticks, autoloot on, run B with D2DCTL_DELAY_MS=8), not live game: the plain-vs-delayed divergence at record 62692 (game 1 tick 9757, state after key i) is gone, the pair now agrees to record 81373 (52 equal checkpoints, tick 13020, the first game end). The remaining diff there is the known per-run socket path artifact in the failed state digest (sr-p5-t6-stretch section 5), so full-run identity (AC #2) is NOT shown. Fork-side cause not read (S); no fork card needed for this. Only key, click, hover and text are covered; other verbs unchecked (U)."
evidence: "go test -p 1 ./internal/d2dinput ./internal/d2denv; pair.sh kt d2bot.kt 23 60000 40m 2 with AUTOLOOT=on DELAY_RUN=B DELAY_MS=8, d2ddet compare; first try (Pacer-only check, before LateClock) still diverged at 62692, commit 8a4ddae56 then the LateClock fix."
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
- [ ] #2 st-style pair (seed 23, 60,000 ticks, autoloot on) with D2DCTL_DELAY_MS=8 on one run compares identical to a plain run; check inventory= in the state text right after 'key i'
- [x] #3 result says verified headless on the worker host, not live game
<!-- AC:END -->
