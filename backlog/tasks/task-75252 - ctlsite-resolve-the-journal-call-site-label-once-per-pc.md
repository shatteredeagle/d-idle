---
id: TASK-75252
title: 'ctlsite: resolve the journal call-site label once per pc'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-21T01:41:00Z'
labels:
  - bot
  - chore
  - lane-core
dependencies: []
priority: low
ordinal: 69143000
card: "ctlsite"
no_milestone: "architecture review R3 plan, day-1 card (owner approved 2026-12-20)"
branch: agent/ctlsite
lane: next
partial: true
partial_reason: "card filed, work not started (board batch only adds the card)"
verified: U
result: "merged, not verified live. Label symbolised once per pc (cache); site() 2555 -> ~430 ns/op (go test -bench, same box). CPU profile share not measured. Touches site() only; agent/jnllean edits other hunks of journal.go, merges cleanly in either order (V: git diff hunk check)."
evidence: "go test -p 1 ./internal/d2dctl ok (also D2DCTL_JOURNAL_CHAIN=1); GOOS=windows go vet ok; TestSiteCachedOncePerPC"
owns:
  - "internal/d2dctl/journal.go"
  - "internal/d2dctl/journal_site_internal_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
R3 section 5.1 card 16, optional, last priority, Sonnet, size S. R3 names lane bot but journal.go is in lane core per tools/lanes/lanes.tsv, so the card carries lane-core. result: planned, not done.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The call-site label is resolved once per program counter (cache), or only when a journal is written
- [ ] #2 CPU profile: runtime.Callers under 2 percent (11.6 percent today)
<!-- AC:END -->
