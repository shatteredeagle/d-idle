---
id: TASK-1620
title: >-
  whyreview: review of the lit-up flowchart idea and the bot troubleshooting
  tools
status: Done
assignee:
  - credit-runner
created_date: '2026-12-04T13:55:00Z'
updated_date: '2026-12-04T14:25:00Z'
labels:
  - docs
  - research
dependencies: []
priority: medium
ordinal: 733000
card: "whyreview"
no_milestone: "one-off review asked by the owner"
branch: agent/whyreview
lane: next
verified: offline
evidence: docs/research/bot-troubleshooting-tools-2026-12-04.md
result: "Docs only, offline (no run). Verdict: do not build the flowchart; of 30 defects of 2026-12-02..04 none was found by watching, 10 are held-back questions a why view would show, 8 need a per-run profile, 6 a dump or replay, 6 came from tools. Recommended order: decision journal (log the ring, refusals, board transitions), why report and CLI over a run, absence watchdog, then the live panel from the same reducer. Five open questions for the owner. Nothing build-specific."
owns:
  - "docs/research/bot-troubleshooting-tools-2026-12-04.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner asked 2026-12-04 for an independent review of a visualizer of the bot's logic as a troubleshooting tool. Done when the review doc is committed. Consumer: the coordinator's follow-up card for the decision journal, if the owner agrees.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Incident table of this week's defects with the signal that exposed each
- [x] #2 Ranked evaluation of the why panel and the alternatives
- [x] #3 MVP spec and open questions for the owner
<!-- AC:END -->
