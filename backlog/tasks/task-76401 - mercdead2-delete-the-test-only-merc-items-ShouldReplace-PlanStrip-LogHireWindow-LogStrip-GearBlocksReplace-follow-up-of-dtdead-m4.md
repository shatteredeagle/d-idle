---
id: TASK-76401
title: 'mercdead2: delete the test-only merc items ShouldReplace, PlanStrip, LogHireWindow, LogStrip, GearBlocksReplace (follow-up of dtdead-m4)'
status: Proposed
assignee:
  - credit-runner
created_date: '2027-01-02T03:11:00Z'
labels:
  - bot
  - chore
  - lane-hero
dependencies: []
priority: low
ordinal: 69606000
card: "mercdead2"
serves: "evidence"
no_milestone: "follow-up of dtdead-m4 (worker report)"
branch: agent/mercdead2
lane: next
epic: epic-decisiontree
verified: U
owns:
  - "internal/merc"
  - "cmd/d2bot/mercwire.go"
  - "docs/merc.md"
  - "docs/mercdead2.md"
exclusive: []
contracts: []
result: "Not started: card only. Follow-up of dtdead-m4 (agent/deadm4, merged): the merc items ShouldReplace, PlanStrip, LogHireWindow, LogStrip and GearBlocksReplace are test-only or nearly so according to the dtdead-m4 worker; GearBlocksReplace has a live rehire reader at mercwire.go:913 and may stay. Each is to be re-verified by grep before any deletion. Not verified live."
evidence: "card only; no code changed; source: the dtdead-m4 worker report, not re-checked by me"
partial: true
partial_reason: "not started: the card only gives the follow-up an id; the five items still have to be re-verified dead by grep and deleted"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Follow-up named by the dtdead-m4 worker (agent/deadm4, merged): these merc items are test-only or nearly so; GearBlocksReplace has a live rehire reader at mercwire.go:913, so it may stay. Created after deadm4 merged, as the coordinator asked.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 each of merc.ShouldReplace, PlanStrip, LogHireWindow, LogStrip, GearBlocksReplace re-verified dead by grep (the rehire reader GearBlocksReplace at mercwire.go:913 is live: verify first) and deleted with its tests, darklaunch rows, budget entries and docs in the same change; K/D/L before and after; strict ratchet ok
<!-- AC:END -->
