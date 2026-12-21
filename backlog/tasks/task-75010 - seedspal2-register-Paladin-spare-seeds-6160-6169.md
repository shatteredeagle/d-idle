---
id: TASK-75010
title: 'seedspal2: register Paladin spare seeds 6160-6169'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-18T01:12:00Z'
updated_date: '2026-12-18T01:34:00Z'
labels:
  - bot
  - chore
  - lane-lab
dependencies: []
priority: high
ordinal: 68991000
card: "seedspal2"
no_milestone: "owner order SL alignment 2026-12-17"
branch: agent/seeds-pal2
lane: now
verified: "offline"
owns:
  - "data/seeds/heldout.d/andyrecert.json"
  - "internal/scenario/runlabel_spare_test.go"
exclusive: []
contracts: []
result: "Paladin spare seeds 6160-6169 added to andyrecert_g1.spare_seeds and andyrecert_g1_spares.seeds (identical lists); label test asserts all registered, 6170 not. Not verified live. | Closed Done offline 2026-12-20 (bclean-verify8): lab/fork/seed record: output is the named probe doc, fork commit or registered seed list; nothing to verify live"
evidence: "go test -p 1  ./internal/scenario -run RunLabel|SeedListed|Spare ok; go vet and GOOS=windows go vet ok | closing basis: lab/fork/seed record: output is the named probe doc, fork commit or registered seed list; nothing to verify live; tests/commits as listed above, not re-run in the cleanup"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Replication of the first earned Paladin Andariel kill.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 seeds 6160-6169 registered both ways; label test passes
<!-- AC:END -->
