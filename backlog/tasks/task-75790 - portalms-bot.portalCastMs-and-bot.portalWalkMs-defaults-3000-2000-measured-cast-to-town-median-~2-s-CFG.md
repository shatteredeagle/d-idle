---
id: TASK-75790
title: >-
  portalms: bot.portalCastMs and bot.portalWalkMs defaults 3000 -> 2000
  (measured cast to town median ~2 s) (CFG)
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-25T16:25:00Z'
updated_date: '2026-12-25T18:37:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
dependencies: []
priority: high
ordinal: 69381000
card: "portalms"
no_milestone: "owner decision 2026-12-25 (popup), fabletrack #3 threatobs"
branch: agent/portalms
lane: next
verified: U
result: "merged, not verified live: bot.portalCastMs and bot.portalWalkMs defaults 3000 -> 2000 each (owner decision 2026-12-25, popup): the cast guard exposure is 4 s, was 6 s. Basis: lane-lab read of 101 logs (cast to town median ~2 s) and docs/research/threatobs-refusals-2026-12-25.md (the town-portal p90 of 5.6 to 18 s is a different measure). Knob is class-agnostic; the guard decision is tested for Sorceress and Paladin (TestPortalGuardTwoBuilds, one pin moved 120 -> 100 life). CFG: effcfg --app hash 2f84cfaac2d4 -> 81932c53f3f6, gates.json re-pinned. Lab proof later: paired arm, refusals per virtual hour and deaths (lane-lab)."
evidence: "worker host, real data: go test -count=1 -p 1 ./internal/combat ./internal/env ./internal/resource ./cmd/d2bot ./tools/knobdump ok; go run ./cmd/effcfg --app before 2f84cfaac2d4 after 81932c53f3f6; tools/preflight-local.sh clean"
owns:
  - "internal/env/tuning_bot.go"
  - "internal/env/portalms_test.go"
  - "docs/knobs.md"
  - "release/gates.json"
  - "internal/combat/castguard_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 bot.portalCastMs and bot.portalWalkMs default 2000 each; docs/knobs.md regenerated; gates.json config_hash re-pinned from effcfg --app; test pins the defaults and the 4 s guard exposure
<!-- AC:END -->
