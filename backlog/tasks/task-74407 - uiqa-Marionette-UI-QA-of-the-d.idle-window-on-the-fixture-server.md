---
id: TASK-74407
title: 'uiqa: Marionette UI QA of the d.idle window on the fixture server'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-13T22:50:00Z'
updated_date: '2026-12-13T22:50:00Z'
labels:
  - docs
  - probe
  - lane-lab
dependencies: []
priority: medium
ordinal: 68747000
card: "uiqa"
no_milestone: "one-off QA probe"
branch: agent/uiqa
lane: next
verified: U
controls: "n/a: no new measured run; status set from the card and git (board-close sweep 2026-12-17)"
owns:
  - "docs/probes/ui-qa-marionette-2026-12-13.md"
exclusive: []
contracts: []
result: "Marionette QA on the lab Mac fixture run (not a live bot): 27 pass, 13 fail (1 P1), 9 untested; doc docs/probes/ui-qa-marionette-2026-12-13.md. Not verified against a real bot."
evidence: "merged to main, merge commit 44d1b01a5 (board-close sweep 2026-12-17: status from the card and git, no new run)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Drive every shell section and action under Marionette, record pass/fail
- [x] #2 Findings ranked P1/P2/P3 with file:line suspects
<!-- AC:END -->
