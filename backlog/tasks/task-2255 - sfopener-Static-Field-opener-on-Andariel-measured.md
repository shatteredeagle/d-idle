---
id: TASK-2255
title: 'sfopener: Static Field opener on Andariel, measured'
status: To Do
assignee:
  - credit-runner
created_date: '2026-12-05T20:30:00Z'
updated_date: '2026-12-05T20:30:00Z'
labels:
  - docs
  - research
  - lane-bot
dependencies: []
priority: medium
ordinal: 2255000
card: "sfopener"
no_milestone: "proposed by priorartround2, coordinator picks the milestone"
lane: later
verified: U
owns:
  - "docs/research/sfopener-2026-12.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: Koolo 2023 (8 casts in Normal at 3 to 5 tiles after one Blizzard) and 2026 (until 40 percent life, within 4 tiles, step back to fixed tiles when closer than 10). Our table: Normal floor 0 (decomp-queue.md:59), so each cast takes 25 percent of current life. Done when: the measurement below is run and written up.

Rule to test: Sorceress opens with one ranged skill, then Static Field inside 4 tiles for up to N casts with a fixed retreat tile, then the main skill. Replaces the 'no opener' pin only if the drill wins.

No-regression check: Arena cells clvl 15 to 18, three seeds each, writes after start 0: win rate, kill seconds, life at the end; with the opener may never lose a cell the no-opener table wins. Keep `TestAndarielScriptHasNoStaticFieldOpener` until the result is in.

Source: docs/research/priorart/reading-round2-2026-12-05.md. Consumer: the plan data and combat profile owner (coordinator picks the card when the result is in).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 The rule is tried in the lab or arena with the no-regression check, writes after start 0, kit recorded
- [ ] #2 Result and a proposal for the plan data or profile, not made in this card
<!-- AC:END -->
