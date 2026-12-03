---
id: TASK-1538
title: 'bossstage: boss encounter rows as data, staging portal before the pull and a boss chicken line'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-03T04:32:00Z'
labels:
  - bot
  - feature
dependencies: []
priority: medium
ordinal: 709000
card: "bossstage"
no_milestone: "follow-up of the fableboss review G1 G2 G10"
branch: agent/bossstage
lane: next
owns:
  - "internal/boss/encounter.go"
  - "internal/boss/encounters.json"
  - "internal/boss/encounter_test.go"
  - "internal/boss/run.go"
  - "internal/boss/script.go"
  - "internal/boss/types.go"
  - "cmd/d2bot/boss.go"
  - "internal/combat/bossrow_test.go"
  - "docs/boss-staging.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 encounters.json row for Andariel (staging, portal before pull, retreat line, boss chicken line) loaded by boss name, no boss or class literal in Go
- [ ] #2 runner opens a portal at staging before the pull, retreats through it under the retreat line, leave-game only as last resort; capped trips
- [ ] #3 offline sim for Paladin and Sorceress shaped heroes passes; Duriel and Mephisto stubs carry the user's staging text
- [ ] #4 vet, go test -short of internal/boss internal/combat cmd/d2bot, tools/ci/check.sh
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
