---
id: TASK-1525
title: 'gearsetup: fixed gear tiers as pre.gear_tier and the SETUP-EQUIPPED label'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-03T03:56:00Z'
updated_date: '2026-12-03T05:11:00Z'
labels:
  - bot
  - feature
  - merged-not-verified
  - lane-bot
milestone: m-6
dependencies: []
priority: medium
ordinal: 696000
card: "gearsetup"
branch: agent/gearsetup
allow-adr: true
ship: on
owns:
  - "data/gearTiers/"
  - "internal/scenario/"
  - "docs/cheats.md"
  - "docs/adr/0033-setup-equipped.md"
exclusive: []
contracts: []
result: "pre.gear_tier, data/gearTiers (Paladin and Sorceress T10/T18/T24/T30, base codes of the research doc, uniques/runewords/rings left out), SETUP-EQUIPPED ledger tag, setup-equipped save provenance; offline tests only (go test -short ./internal/scenario ./cmd/d2scenario), NOT verified live: the worn seed for quality 7 and the gear read at runstart need a lab run. [bclean-verify2 2026-12-20] Verified live: fixed gear tiers as pre.gear_tier ran live: the held-out Andariel rows used SETUP-EQUIPPED T18 kits (Paladin and Sorceress) on the lab d2d, 0 writes after start."
evidence: "docs/probes/andariel-heldout-paladin-2026-12-03.md, docs/probes/andariel-heldout-sorceress-2026-12-03.md"
verified: "live"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: build tests need a fixed kit that is honestly labelled (user decision 2026-12-02). Done when: a row with pre.gear_tier ledgers SETUP-EQUIPPED with zero writes after start.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 data/gearTiers paladin and sorceress T10 T18 T24 T30, V codes only
- [x] #2 pre.gear_tier in BuildSetup, items outside the table refused
- [x] #3 SETUP-EQUIPPED ledger tag, writes after start 0, any other pre write CHEATED
- [x] #4 setup-equipped save provenance, never in the earned chain
- [x] #5 docs/cheats.md and ADR 0033
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Tests run and named in result: (the exact commands)
- [x] #2 Checks clean: backlog check.py, contracts check, leakcheck, ownscheck (tools/ci/check.sh)
- [x] #3 Docs of the area updated (or: no doc change needed, say why)
- [x] #4 result: line filled
- [x] #5 evidence: line names the log line, scenario or drill
- [x] #6 Live-check status stated: verified live (how), or verify: live set
<!-- DOD:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
