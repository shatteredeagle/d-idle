---
id: TASK-75328
title: 'causefields-portal: note the town intent on a fight-loop portal cast'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-21T20:16:00Z'
labels:
  - bot
  - bot-fix
  - lane-hero
dependencies: []
priority: medium
ordinal: 69197000
card: "causefields-portal"
no_milestone: "board follow-up cards of the process wave 2026-12-21; no initiative of its own"
branch: agent/board-1221j
lane: next
ship: on
evidence: town-entry cause line shows emitter=fight for a portal cast from the fight loop, not emitter=none
verify: live
verified: U
result: "not started: card only"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "in the next soak, every town-entry line after a fight-loop portal cast carries emitter=fight and the entry count still equals the cause-line count"
owns:
  - "internal/combat/portal.go"
  - "internal/combat/portalverb.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
A portal cast from the fight loop is not seen at town arrival, so the town-entry line (internal/bot/townentry.go, merged) cannot attribute emitter=fight and falls back to none. Measured failure of the log, not of play. Behaviour-neutral: N card: commands identical. The consumer lives in lane-bot (townentry.go, not edited here); this card only adds the note on the combat side; verify exact files with lane-of before editing. Metric: share of fight-portal town entries with emitter=none (target 0). Review at 14 days.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Combat's portal cast notes the town intent (emitter=fight) so internal/bot/townentry.go can attribute it; commands identical (behaviour-neutral, log only)
- [ ] #2 Test: a fight-loop portal cast followed by town arrival yields emitter=fight; the pair compare (tools/d2ddet/pair.sh --compare) is identical
- [ ] #3 Live check: in the next soak, every town-entry line after a fight-loop portal cast carries emitter=fight and the entry count still equals the cause-line count (live check)
<!-- AC:END -->
