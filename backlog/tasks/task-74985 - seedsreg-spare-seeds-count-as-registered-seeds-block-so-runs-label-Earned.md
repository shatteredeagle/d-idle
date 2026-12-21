---
id: TASK-74985
title: 'seedsreg: spare seeds count as registered (seeds block) so runs label Earned'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-17T21:12:00Z'
updated_date: '2026-12-17T21:37:00Z'
labels:
  - bot
  - bot-fix
  - lane-lab
dependencies: []
priority: high
ordinal: 68983000
card: "seedsreg"
no_milestone: "owner priority SL-aligned earned runs"
branch: agent/seeds-reg
lane: now
verified: "offline"
owns:
  - "data/seeds/heldout.d/andyrecert.json"
  - "internal/scenario/runlabel_spare_test.go"
exclusive: []
contracts: []
result: "Spare seeds registered as a second block andyrecert_g1_spares.seeds (SeedRegistered reads keys named seeds); the drain reads andyrecert_g1 only, unchanged. Test proves 6120-6155 spares registered. Not verified live. | Closed Done offline 2026-12-20 (bclean-verify8): lab/fork/seed record: output is the named probe doc, fork commit or registered seed list; nothing to verify live"
evidence: "go test ./internal/scenario -run SeedListed; andyrecert.py report unchanged | closing basis: lab/fork/seed record: output is the named probe doc, fork commit or registered seed list; nothing to verify live; tests/commits as listed above, not re-run in the cleanup"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Arm X runs were labelled Unverified only because seed_registered was false (key spare_seeds vs seeds).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 spare seeds 6120-6123, 6130-6133, 6140-6147, 6150-6155 pass seedListed; the drain still picks spares
<!-- AC:END -->
