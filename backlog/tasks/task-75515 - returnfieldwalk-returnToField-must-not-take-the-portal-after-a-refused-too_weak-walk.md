---
id: TASK-75515
title: >-
  returnfieldwalk: returnToField must not take the portal after a refused
  too_weak walk
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-23T06:46:00Z'
updated_date: '2026-12-23T08:31:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
dependencies: []
priority: medium
ordinal: 69283000
card: "returnfieldwalk"
no_milestone: "from docs/probes/amazonboss-cause-2026-12-23.md ranked fix 1"
branch: agent/returnfieldwalk
lane: next
verify: live
verified: U
result: "merged, not verified live: returnToField returns a too_weak walk refusal as the trip result instead of taking the portal; other walk failures keep the portal; effcfg hash unchanged (f107771bd2a4)"
evidence: "go test -p 1 ./internal/bot ok; TestReturnToFieldTooWeakWalkDoesNotPortal, TestReturnToFieldOtherWalkFailureStillPortals (Sorceress, Paladin); effcfg --app --check ok"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "an earned Amazon 6210 rerun: no 'back to field: walk failed, taking the portal' into a boss room after a too_weak refusal; Andariel killed only by a board run or the run fails"
started: 2026-12-23
owns:
  - "internal/bot/tripreturn.go"
  - "internal/bot/tripreturn_walk_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Cause V in docs/probes/amazonboss-cause-2026-12-23.md (branch agent/amazonbossstudy 3b9ef50ec5): after ten emergency trips returnToField (internal/bot/tripreturn.go:46) took the portal anyway when the walk was refused as too_weak, landing the hero in Andariel's room with no board run, so the kill was logged path=leveler and the row went VOID. Held for later (study notes only, NO code here until the Barbarian/Druid/Amazon earned runs show the interplay after this fix): 3 widen the hand-over margin between the staged retreat line and potionEmergencyPct; 5 reconsider OwnExit (broke.go:320) before Power in attempt.Classify (attempt.go:89); 6 the act gate lets a hero start 4-10 levels under the recommended 11. Keep the VOID judge (official.go:366).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 returnToField does not fall back to the town portal when the walk was refused as too_weak (return the refusal as the trip result); other walk failures keep today's portal fallback; test on two classes
- [x] #2 effcfg --app --check reported: moves config_hash or not (code only: expected no)
- [ ] #3 Live check: an earned Amazon 6210 rerun: no 'back to field: walk failed, taking the portal' into a boss room after a too_weak refusal; Andariel killed only by a board run or the run fails (live check)
<!-- AC:END -->
