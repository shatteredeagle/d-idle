---
id: TASK-19904
title: 'reachtest: offline check that every build table reaches the road life floors'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-08T15:18:00Z'
updated_date: '2026-12-10T13:36:00Z'
labels:
  - bot
  - model-check
milestone: m-21
dependencies: []
priority: medium
ordinal: 18203000
card: "reachtest"
branch: agent/reachtest
lane: next
verified: U
result: "internal/reach (class life/mana/stat model per clvl, held-point rule, admission road and act2 slice life floors, OK/FAIL/UNKNOWN per table), cmd/reachcheck, pre-fix Sorceress fixture fails, known_flags.txt lists the 131 floors main tables cannot reach from class base plus stat rows (item bonuses ignored; melee underground_passage 180 at clvl 7 is unreachable for every melee table). Class gains are S (public tables), Sorceress row V (sorc-b probe). Offline only, not verified live."
controls: "free: status-only close of a card whose work merged earlier; nothing measured here"
evidence: "closed by cardclose 2026-12-10 from docs/research/proposed-cards-triage-2026-12-10.md: every acceptance box ticked or cited merge hash is an ancestor of origin/main (git merge-base --is-ancestor)"
owns:
  - "internal/reach"
  - "cmd/reachcheck"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 internal/reach computes life, mana and stats per clvl for every build table and checks the declared life floors
- [x] #2 pre-fix Sorceress table fixture FAILS, main passes against known_flags.txt
- [x] #3 go run ./cmd/reachcheck prints first-met vs wanted clvl per table
<!-- AC:END -->
