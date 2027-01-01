---
id: TASK-75466
title: 'crowdtripdec: bot.crowdTripBreakMin becomes a constant or the crowdtrip card is reverted by 2027-01-03'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-22T23:13:00Z'
labels:
  - docs
  - chore
  - lane-bot
dependencies: []
priority: medium
ordinal: 69251000
card: "crowdtripdec"
no_milestone: "owner freeze exemption of 2026-12-20; trigcheck TASK-75360 (weekly tick 2026-12-28)"
branch: agent/crowdtripdec
lane: next
due: 2027-01-03
verified: U
owns:
  - "docs/probes/postponed-triggers-2026-12-22.md"
  - "internal/bot/crowdbreak.go"
  - "internal/bot/crowdtrip_test.go"
  - "internal/env/tuning_bot.go"
  - "docs/knobs.md"
  - "release/gates.json"
exclusive: []
contracts: []
evidence: "go test -count=1 -p 1 ./tools/knobdump ./internal/env; go test -run Crowd ./internal/bot; tools/prequeue.sh"
result: "DECISION: constant, not revert. bot.crowdTripBreakMin is now the const crowdTripBreakMin = 10 in internal/bot/crowdbreak.go (same default, same code path; knob, tuning field, docs/knobs.md row deleted; the 0=off test case dropped; no data/darklaunch file or scenario arm referenced it, V grep). Basis: the 2026-12-24 arm data the brief names is NOT in the probes docs (12-22 and 12-25 hold no crowdtrip arm reading, V grep); what exists is the original evidence (arms stood 6500 and 7800 virtual s among 11 to 14 hostiles until a pack unit killed the hero, V card 75242) and no harm reading, and the knob was never tuned away from 10 (V grep: no data or scenario sets it). Honesty: no arm shows harm (V), no arm shows benefit after the merge (U). Files: release/gates.json (config_hash pin bump), internal/bot/crowdbreak.go, crowdtrip_test.go, internal/env/tuning_bot.go, docs/knobs.md. Tests: go test -count=1 -p 1 ./tools/knobdump ./internal/env, -run Crowd ./internal/bot. Not verified live."
updated_date: '2027-01-01 04:26'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From docs/probes/postponed-triggers-2026-12-22.md (card trigcheck): the one knob the freeze exempted merged 2026-12-20 (git ef7de74410), so the 14-day removal date is 2027-01-03, not 2027-01-05. Decide at the 2026-12-28 weekly tick: make it a constant, or revert crowdtrip. Owner lane: bot.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 By 2027-01-03 bot.crowdTripBreakMin is a constant in code (the knob deleted) or the crowdtrip change (merge ef7de74410, 2026-12-20) is reverted; decision recorded on this card
<!-- AC:END -->
