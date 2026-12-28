---
id: TASK-76087
title: 'etherlive: live Ether credit-path drill on a non-measured sandbox hero (lab)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-28T20:00:00Z'
labels:
  - bot
  - drill
  - lane-lab
dependencies: []
priority: medium
ordinal: 69488000
card: "etherlive"
serves: "evidence"
no_milestone: "owner HOLD on Ether prices 2026-12-28 until the live check is done; follows etherincome TASK-76083"
branch: agent/etherlive
lane: next
verify: live
verified: U
result: "not started: card only"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "ether.jsonl and GET /api/ether from a non-measured sandbox hero match the replay rules in docs/probes/ether-income-estimate-2026-12-28.md section 8"
started: 2026-12-28
controls: TODO
owns:
  - "docs/probes/ether-live-drill-2026-12-28.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Section 8 of docs/probes/ether-income-estimate-2026-12-28.md as a lab drill. Owner HOLD 2026-12-28: Ether prices stay placeholder until this runs. Needs lab time on a hidden instance, so lane-lab schedules it. Writes no data/vault/ether.json. Done when the doc holds the real numbers so prices can be set as hours-to-afford.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Non-measured sandbox run (no D2BOT_RUN, wallet on) on a fresh hero and fresh account dir, hidden instance, muted; Den of Evil handed in, 25 kills, one new area entered
- [ ] #2 ether.jsonl holds first/<hero>/monster and first/<hero>/area, quest/den_of_evil/clear_den/normal (2), kills/<day>/1 per 25 kills; wallet balance equals the sum; GET /api/ether earned per source matches the replay
- [ ] #3 Measured Ether per game hour per source written to docs/probes/ether-live-drill-2026-12-28.md (V with paths), plus a verdict on unknown 4 and the stated gaps (milestone clvl10 and boss rows if reached)
- [ ] #4 Live check: ether.jsonl and GET /api/ether from a non-measured sandbox hero match the replay rules in docs/probes/ether-income-estimate-2026-12-28.md section 8 (live check)
<!-- AC:END -->
