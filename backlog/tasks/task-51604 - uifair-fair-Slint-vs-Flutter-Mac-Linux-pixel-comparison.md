---
id: TASK-51604
title: 'uifair: fair Slint vs Flutter Mac/Linux pixel comparison'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-11T02:15:00Z'
updated_date: '2026-12-15T20:49:00Z'
labels:
  - docs
  - research
  - lane-ui
dependencies: []
priority: medium
ordinal: 50302000
card: "uifair"
no_milestone: "prep for the owner's pending native toolkit choice (2026-12-10)"
branch: agent/uifair
lane: next
verified: offline
evidence: "docs/research/ui-fair-pixel-compare-2026-12-10.md"
owns:
  - "docs/research/ui-fair-pixel-compare-2026-12-10.md"
  - "docs/research/data/ui-fair"
  - "experiments/uifair"
exclusive: []
contracts: []
result: "measured offscreen on both OSes, 30 pictures and metrics in docs/research/data/ui-fair; research record, nothing to run live."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Same-renderer-class Mac vs Linux renders of the bake-off fixture in both toolkits, with the bake-off metrics
- [x] #2 Text and gradient crop comparison, remaining differences by cause, owner steps for the real Retina and scroll re-run
<!-- AC:END -->

Backlog cleanup 2026-12-20 (bclean-verify5): Verify to Done (offline). measured offscreen on both OSes, 30 pictures and metrics in docs/research/data/ui-fair; research record, nothing to run live.
