---
id: TASK-75240
title: 'shrinemode: an object whose mode is unknown (-1) is a candidate for shrineStep'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-21T00:04:00Z'
updated_date: '2026-12-21T08:33:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
milestone: m-14
dependencies: []
priority: medium
ordinal: 69133000
card: "shrinemode"
branch: agent/shrinemode
lane: next
ship: on
evidence: "go vet ./internal/bot; go test -count=1 -p 1 ./internal/bot on the worker host (TestShrinePick, TestShrinePickUnknownClass); tools/preflight-local.sh"
verified: U
result: "merged, not verified live. shrinePick now skips only objects with mode > 0 (opened objects read 2, docs/act2.md V); 0 and the snapshot's -1 stay candidates and the per-id shrineTries limit still stops loops. Other negative or odd snapshot values are U and would be taken as candidates."
owns:
  - "internal/bot/shrinestep.go"
  - "internal/bot/shrinestep_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
shrinePick skipped every object with Mode != 0, but all 1513 logged 'shrine seen' lines read mode -1, so no shrine was ever used. Skip only Mode > 0 (opened objects read 2, docs/act2.md); 0 and -1 stay candidates; the per-id try limit stops loops. Owns the existing shrinestep_test.go instead of shrine_test.go.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Unit (Sorceress, Paladin): mode -1 shrine/well that a rule wants is picked, mode >0 skipped, tries limit holds, unknown class errors naming it
- [x] #2 go vet + go test internal/bot, tools/preflight-local.sh clean, GOOS=windows vet
- [ ] #3 LIVE (lane-lab): 'shrine used' > 0 per game on an arm with shrines in reach, no stuck loop, deaths per 100 game minutes not above RN6178-6181 group
<!-- AC:END -->
