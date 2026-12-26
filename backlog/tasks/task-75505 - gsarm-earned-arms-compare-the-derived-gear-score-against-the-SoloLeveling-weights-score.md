---
id: TASK-75505
title: >-
  gsarm: earned arms compare the derived gear score against the
  SoloLeveling-weights score
status: Deferred
assignee:
  - credit-runner
created_date: '2026-12-23T05:51:00Z'
updated_date: '2026-12-23T16:00:00Z'
labels:
  - bot
  - feature
  - lane-lab
milestone: m-14
dependencies: []
priority: medium
ordinal: 69281000
card: "gsarm"
branch: agent/gsarm
partial: true
partial_reason: "rows only; the earned arm runs and the agreement/swap report (AC2) are lane-lab work; stays open"
result: 'merged, not verified live; rows level.fresh-andariel-sorc-b-gs2 (seeds 6112-6116) and level.fresh-andariel-amazon-b-gs2 (seeds 6214-6217) added; arms run by lane-lab'
evidence: 'go run ./cmd/d2scenario validate (438 scenarios ok); go test -p 1 ./internal/scenario/ ./cmd/d2scenario/; setup-golden -write'
lane: parked
lane_note: "owner 2026-12-26 (popup): outcome not measured: reopen when a recipe night or door bench measures its metric (live_check) within the ten-card outcome cap"
verify: live
verified: U
owns:
  - "tools/provingground/scenarios/levelfresh.json"
  - "tools/provingground/scenarios/amazonassassin.json"
  - "tools/provingground/scenarios/tiers.json"
  - "tools/provingground/golden/setup-banked.tsv"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
OWNER DECISION 2026-12-23 (popup): derived gear scores must MATCH SoloLeveling first (target ~90% agreement per shipped sololeveling_* build on a fixed item-pair corpus), and may diverge only where earned runs show ours does better. Why: agreement on a corpus is only a proxy (the reference has bugs, study section 1); the real check is a third arm next to level.fresh-andariel-a and -b, same seeds, derived score on, zero writes after the start, for two classes at least. Regression means: agreement falls with no filed reason; the arm is worse than arm B on the G1 reading, deaths or game minutes to the same level beyond the seed spread; more equip swaps per hour than arm B; a build that errors where arm B scored (study section 4). levelfresh.json is a commons path: the lab label carries the work, as in slbuildsrows. Size S.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Derived-score arm rows exist for two classes with the seeds of the existing arms
- [ ] #2 An earned run per row reports writes after start: 0, agreement and swap counts, or the result says not verified live
<!-- AC:END -->
