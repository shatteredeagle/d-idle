---
id: TASK-76193
title: 'bulkidscen: bulk identify town scenario row'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-30T14:49:00Z'
labels:
  - bot
  - drill
  - lane-bot
dependencies: []
priority: medium
ordinal: 69533000
card: "bulkidscen"
serves: "evidence"
no_milestone: "scenario data row, lab runs it later"
branch: agent/bulkidscen
lane: next
verify: live
verified: offline
result: "merged, not verified live: one Proving Ground row bulkid.cain-trip (Cain trip, policy 1) as data, with tiers entry and golden lines; scroll path and Ether payer rows left for after its first run"
live_check: "run bulkid.cain-trip on a lab slot unmeasured: grep 'bulkid trip' in the bot log shows identified>=1 and no 'bulkid scrolls' with bought>=1"
started: 2026-12-30
controls: TODO
owns:
  - "tools/provingground/scenarios/bulkid.json"
  - "tools/provingground/scenarios/tiers.json"
  - "tools/provingground/golden/"
exclusive: []
contracts: []
evidence: go run ./cmd/d2scenario validate; setup-golden -write; go test -p 1 -short -count=1 ./cmd/d2scenario ./internal/scenario; tools/preflight-local.sh
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 row bulkid.cain-trip added (Cain trip, policy 1) with tiers entry and golden line
- [x] #2 scenario validate, runner tests and preflight clean
- [ ] #3 Live check: run bulkid.cain-trip on a lab slot unmeasured: grep 'bulkid trip' in the bot log shows identified>=1 and no 'bulkid scrolls' with bought>=1 (live check)
<!-- AC:END -->
