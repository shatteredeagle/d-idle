---
id: TASK-75893
title: 'labdesign: lab redesign, measured diagnosis, unit of evidence and staged plan'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-26T14:24:00Z'
labels:
  - docs
  - research
  - lane-lab
dependencies: []
priority: high
ordinal: 69406000
card: "labdesign"
no_milestone: "owner-requested design review of the lab on 2026-12-26; a one-off research doc, not part of a release initiative"
branch: agent/labdesign
lane: next
verified: U
owns:
  - "docs/research/lab-redesign-2026-12-26.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
WHY: the owner asked on 2026-12-26 for more thought on making the lab better: it blocks work and gives poor results for the time and effort spent (long arms end RED at the cap, a night needs many merges, the worker host is shared). This card owns one research doc that measures where the lab's time goes from stored arms, the merge queue records and git history, ranks the causes, and proposes a redesign and a staged plan. Docs only: no game, no arm, no existing file changed. Consumer: the coordinator (cuts the stage 0 and stage 1 cards of section D; card segrows TASK-75892 is the first consumer) and the owner (the five questions of section F). Done when the doc is on the branch with sections A to F and the preflight is clean.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 docs/research/lab-redesign-2026-12-26.md holds sections A to F: measured diagnosis with every number tagged V or U and its source, ranked root causes with what would falsify each, the redesign, a staged plan with cards, a cost and benefit table and 5 owner questions
- [ ] #2 tools/preflight-local.sh is clean on the branch tip; nothing but the doc and this card changed
<!-- AC:END -->
