---
id: TASK-68700
title: >-
  cleanupfix: ladderRig.Wait joins every loop; funwire, hallwire, proposewire
  and currency rig clean up in order
status: Done
assignee:
  - credit-runner
created_date: '2026-12-11T23:30:00Z'
updated_date: '2026-12-15T21:10:00Z'
labels:
  - bot
  - chore
  - lane-bot
dependencies: []
priority: medium
ordinal: 68700000
card: "cleanupfix"
no_milestone: "CI flake fix"
branch: agent/cleanupfix
lane: next
verified: offline
evidence: "merged via queue #3005 (commit 8f172f1, 2026-12-11); not verified live. Closed 2026-12-20 (backlog cleanup verify6): test-only flake or race fix; its red-before/green-after test (named in result) is the proof, no game involved"
result: "ladderRig.Wait now joins the session recorder, Pacts and ETHER loops; funwire, hallwire, proposewire and the currency rig create dirs first and stop plus Wait after. TestRigWaitJoinsEtherLoop fails without the join. Pacts and session loops joined by the same pattern, no own proof (2 s tick). Not verified live. Closed Done 2026-12-20 (verify6): verified offline, needs no further live check."
owns:
  - "cmd/d2bot/"
  - "backlog/tasks/task-67605 - orderproof-regression-test-that-the-rig-cleanup-joins-the-feed-loop.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the cleanup-order audit (2026-12-11) HIGH rows 1-5. Done when: the session recorder, Pacts and ETHER loops are in ladderRig.Wait and the four test sites stop the rig before their dirs go.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 ladderRig.Wait joins runSession, startPacts and startEther loops
- [x] #2 funwire, hallwire, proposewire tests and startCurrencyRig register the stop after their dirs and call Wait
- [x] #3 TestRigWaitJoinsEtherLoop fails without the join and passes with it
<!-- AC:END -->
