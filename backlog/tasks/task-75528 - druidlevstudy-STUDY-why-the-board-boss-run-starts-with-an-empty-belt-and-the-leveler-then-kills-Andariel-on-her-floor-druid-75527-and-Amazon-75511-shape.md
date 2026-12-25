---
id: TASK-75528
title: >-
  druidlevstudy: STUDY, why the board boss run starts with an empty belt and the
  leveler then kills Andariel on her floor (druid 75527 and Amazon 75511 shape)
status: Done
assignee:
  - credit-runner
created_date: '2026-12-23T09:56:00Z'
updated_date: '2026-12-23T10:26:00Z'
labels:
  - docs
  - research
  - lane-bot
dependencies: []
priority: medium
ordinal: 69290000
card: "druidlevstudy"
no_milestone: "study first for lab card 75527 druidlev (agent/druidleveler 321ca5b9c2) and 75511 amazonboss"
branch: "agent/board-1223c"
lane: next
verify: live
verified: offline
result: "doc only; not verified live. Cause: the pull starts with 3 potions that the 75 percent drink line spends in 44 s; no staging portal (one scroll) so no staged retreat; the leveler kill comes from BackToField taking a stale standing portal after a walk home (landed on Andariel floor), not from the quest step."
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
evidence: "streamed zstdcat|grep of the Druid 6283 bot log (415619 lines) and code reads, file:line in the doc; tools/preflight-local.sh last line in the report; verified offline 2026-12-25 (verifysprint): docs-only study; docs/probes/druidlev-cause-2026-12-23.md present, merge 902b101ea7"
live_check: "n/a: doc only; fix cards follow once the cause is V"
started: 2026-12-23
owns:
  - "docs/probes/druidlev-cause-2026-12-23.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Coordinator order 2026-12-23. Same shape as Amazon 6210 (docs/probes/amazonboss-cause-2026-12-23.md): one 44 s board boss run retreats with belt hp=0 and 15 hostiles; then the quest step 'Go to Catacombs level 4 (Level up to 18)' sends the leveler onto Andariel's floor and it kills her path=leveler (VOID; keep the judge official.go:366). Lab card TASK-75527 druidlev on agent/druidleveler 321ca5b9c2 has the log paths. Findings first, no fix until V.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 doc names why a board boss run starts and retreats with an empty belt (is the act gate / board readiness ignoring potions: file:line of the supply check, or of the missing one), V/U tagged with log counts
- [x] #2 doc says whether a failed board retreat should block the leveler from the boss floor for N minutes, which code path sends the leveler to Go to Catacombs level 4 (Level up to 18) and what it would take; ranked fixes with the owning lane; no code edited
- [x] #3 Live check: n/a: doc only; fix cards follow once the cause is V (live check)
<!-- AC:END -->
