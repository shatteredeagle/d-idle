---
id: TASK-1360
title: 'fix14c: review 14 M2 no-duplicate equip repair'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-30T13:53:00Z'
updated_date: '2026-11-30T14:49:00Z'
labels:
  - bot
  - bug
milestone: m-20
dependencies: []
priority: medium
ordinal: 643000
result: "Review 14 M2 no-duplicate part shipped (decision A, 2026-11-30): a lost-reply direct equip is not filed while the old item bytes are still on the hero (filing would double it); the order stays open. Test TestFix14cOldItemStillOnHero, two classes, fakes; nothing verified live. HELD on purpose: the M2 give-up rule (openLooksMax, end after 5 passes) and all of M3 (saleWaitMax, end after 8 passes), because the original game never silently destroys an item; a timeout policy needs a separate decision. Known: open orders written before the fix with New == empty stay open and are not ended silently. Dupe/loss analysis is the comment in internal/vaultkeep/fix14c_test.go. Nothing build-specific; no knob."
evidence: "TestFix14cOldItemStillOnHero (internal/vaultkeep)"
card: "fix14c"
branch: agent/fix14c
lane: next
owns:
  - "internal/vaultkeep/"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S

Why: filing the pre-call copy while the old item is still on the hero doubles it. Done when: the order stays open then.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 M2: a lost-reply equip is not filed while the old item is still on the hero (two classes)
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Tests run and named in result: (the exact commands)
- [x] #2 Checks clean: backlog check.py, contracts check, leakcheck, ownscheck (tools/ci/check.sh)
- [x] #3 Docs of the area updated (or: no doc change needed, say why)
- [x] #4 result: line filled
- [x] #5 evidence: line names the log line, scenario or drill
- [x] #6 Live-check status stated: verified live (how), or verify: live set
<!-- DOD:END -->
