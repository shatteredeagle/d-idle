---
id: TASK-1535
title: 'gearsetup2: SETUP-EQUIPPED honesty (accepted-write count, tier vs level, worn read, gear-save provenance)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-03T04:26:00Z'
labels:
  - bot
  - bug
dependencies: []
priority: medium
ordinal: 708000
card: "gearsetup2"
no_milestone: "follow-up of gearsetup, same milestone family"
branch: agent/gearsetup2
lane: next
allow-adr: true
ship: on
owns:
  - "cmd/d2scenario/"
  - "internal/scenario/"
  - "data/gearTiers/"
  - "docs/cheats.md"
  - "docs/adr/0033-setup-equipped.md"
  - "docs/process/test-heroes.md"
  - "tools/hero-kit/"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: the 2026-12-03 Fable review (docs/reviews/solid-methodology-review-2026-12-03.md, branch agent/fablerev2) found the SETUP-EQUIPPED promise unmeasured: the write count was refusals only, the tier was not tied to the hero level, the worn set never read back, and a gear save could be declared lab-played. Done when: F1, F2, F4, F5 are fixed with tests and ADR 0033 / docs/cheats.md say what the code does. Findings F3, F6 to F9 are follow-ups, not in this card.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 writes after start counts accepted mutating commands (journal) on town starts; gear-tier rows with write needs are not SETUP-EQUIPPED/EARNED
- [ ] #2 GearTier.Clvl enforced; staged from_save + gear_tier allowed from an EARNED save at or above the tier level
- [ ] #3 worn set read at runstart and at end, compared with the tier, recorded in the result and ledger
- [ ] #4 a save that went through a gear verb can never be declared lab-played/EARNED; case bug fixed
- [ ] #5 ADR 0033 and docs/cheats.md true to the new behaviour; checks clean
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 Tests run and named in result: (the exact commands)
- [ ] #2 Checks clean: backlog check.py, contracts check, leakcheck, ownscheck (tools/ci/check.sh)
- [ ] #3 Docs of the area updated (or: no doc change needed, say why)
- [ ] #4 result: line filled
- [ ] #5 evidence: line names the log line, scenario or drill
- [ ] #6 Live-check status stated: verified live (how), or verify: live set
<!-- DOD:END -->
