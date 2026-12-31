---
id: TASK-76151
title: 'ckptrows: PG scenario rows for checkpoint retreat at low life and return after death'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-29T15:47:00Z'
labels:
  - bot
  - probe
  - lane-bot
milestone: m-21
dependencies: []
priority: medium
ordinal: 69511000
card: "ckptrows"
serves: "evidence"
branch: agent/lab-cards-1229
lane: next
verified: U
controls: TODO
owns:
  - "tools/provingground/scenarios/evidence.json"
  - "backlog/tasks/task-990 - ckptlive-Checkpoint-portals-live-drill-portal-cast-retreat-at-low-life-retur.md"
exclusive: []
result: 'not started: card only'
partial: true
partial_reason: "card only; the rows are written by a lane-bot worker"
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TASK-990 (ckptlive) cannot run its retreat and return half; evid.checkpoint-cast and evid.checkpoint-idle cover only the cast and the idle reason (green on Pala/11 and Sorc/11, 2026-12-29, CHEATED setup, Unverified). Add two rows to tools/provingground/scenarios/evidence.json: (1) hero with a set checkpoint portal drops to low life and retreats through it (asserting the checkpoint retreat log line from internal/bot/checkpoint.go), (2) after a death the hero returns through the checkpoint. Assert only lines the code emits; mark U what is unverified. Path class is commons (no session), so the card rides in lane-bot because internal/bot/checkpoint.go is bot-lane; owner of the path is the coordinator's call. Done when: both rows run GREEN or honestly RED on Pala/11 and Sorc/11 via tools/provingground/run.sh -id <row>.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Row evid.checkpoint-retreat exists and runs on Pala/11 and Sorc/11
- [ ] #2 Row evid.checkpoint-return exists and runs on Pala/11 and Sorc/11
<!-- AC:END -->
