---
id: TASK-75137
title: 'dxhashfirsta: the journal requires the engine hash when the engine has it'
status: In Progress
assignee:
  - credit-runner
created_date: '2026-12-19T18:11:00Z'
updated_date: '2026-12-31T16:45:00Z'
labels:
  - bot
  - chore
  - lane-core
milestone: m-8
dependencies: []
priority: medium
ordinal: 69064000
card: "dxhashfirsta"
branch: agent/dxhashfirsta
lane: next
verified: U
owns:
  - "internal/d2dctl/journal.go"
  - "internal/d2dctl/journal_test.go"
  - "internal/d2dctl/item_verbs.go"
  - "internal/d2dctl/client.go"
  - "backlog/tasks/task-75138 - dxhashfirstb-d2ddet-compare-reports-hash-versus-dump-digest-and-exits-3-on-a-skipped-hash.md"
exclusive: []
contracts: []
result: "Journal writes 'C <tick> skipped:hash' (and takes no checkpoint) when the hash verb errs and an earlier Caps call listed read.hash; without it today's optional verb. Caps caches its list on the client (no extra wire command, lockstep replays unchanged). UNVERIFIED: the capability name read.hash (no fork build asked). d2ddet half (exit 3, two columns) is lab-lane, not done. Merged, not verified live."
evidence: "go vet + go test -p 1 -count=1 ./internal/d2dctl ok (TestJournalHashRequiredWhenCapListed covers both); tools/preflight-local.sh"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Plan item 17 (first half; split by lane, the coordinator may merge), 3 h with its twin. Depends on dxlabcut (and the journalloud card, which owns the same journal.go: sequence them). Off-switch: the optionalVerb entry. Full text: docs/research/devctl-exit-cards-2026-12-19.md (position in docs/research/devctl-exit-plan-2026-12-19.md section 5.1). Records tagged V, S or U.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 when caps lists the hash capability at journal open, a missing or err reply to hash writes a 'C <tick> skipped:hash' record (not a silent drop)
- [x] #2 without the capability the behaviour is today's (optional verb); test for both
<!-- AC:END -->
