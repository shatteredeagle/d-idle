---
id: TASK-75195
title: 'palmercprayer: Act 2 merc hire Prayer at 10000 gold versus our Defiance (SoloLeveling), as data'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-20T23:01:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
milestone: m-15
dependencies:
  - TASK-75182
priority: medium
ordinal: 69109000
card: "palmercprayer"
branch: agent/board-1220h
lane: next
ship: on
evidence: "go test -count=1 -p 1 ./internal/merc ./internal/d2; live: 'merc hire' line with aura Prayer in Act 2"
verified: U
partial: true
partial_reason: "card filed, work not started (board batch only adds the card)"
result: "not started: card only"
owns:
  - "internal/d2/classtraits.json"
  - "internal/merc/auraplan.go"
  - "internal/merc/policy_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Source: docs/probes/paladin-act2-build-gates-2026-12-20.md section 3 (V: SoloLeveling hires the Act 2 merc with the Prayer aura at up to 10000 gold; our classtraits mercAura for Paladin Normal is Defiance, auraplan.go already names Prayer as the Normal temporary at 10000). Reconcile into one data row per class family; the Prayer row must be what the town hire code reads (TASK-2231 mercwire). Read docs/probes/ for card act2merc (TASK-75182) before starting: it audits what the bot does without a merc; do not duplicate it.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Unit: HirePolicy for Paladin Normal returns Prayer with TempGold 10000 from data; Defiance stays the Nightmare and Hell value
- [ ] #2 Two-build test: the same read for the Sorceress returns her own row
- [ ] #3 LIVE (U): a lab hire in Lut Gholein logs the aura chosen
<!-- AC:END -->
