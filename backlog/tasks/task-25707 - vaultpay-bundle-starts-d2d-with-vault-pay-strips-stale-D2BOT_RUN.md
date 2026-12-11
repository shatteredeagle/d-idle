---
id: TASK-25707
title: 'bundlepay: bundle starts d2d with --vault-pay, strips stale D2BOT_RUN'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-09T01:56:00Z'
updated_date: '2026-12-10T13:37:00Z'
labels:
  - bot
  - feature
milestone: m-15
dependencies: []
priority: medium
ordinal: 25606000
card: bundlepay
branch: agent/bundlepay
lane: next
verified: U
result: "The packaged app starts d2d with --item-verbs --vault-verbs --vault-pay (never --lab-verbs, --lockstep in realtime, --no-save, --respec-verb). The 2026-12-01 'never --vault-pay' decision is reversed by the user rule of 2026-12-08 (on by default). The launcher warns once and strips D2BOT_RUN and D2D_MEASURED_RUN from the child environment. Unit tests only, not verified live."
evidence: "closed by cardclose 2026-12-10 from docs/research/proposed-cards-triage-2026-12-10.md: every acceptance box ticked or cited merge hash is an ancestor of origin/main (git merge-base --is-ancestor)"
owns:
  - "cmd/didlebundle"
  - "docs/standalone-bundle.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: user rule 2026-12-08, engine flags on by default (step 1 of 3). Done when: the bundle passes --vault-pay and a stale measured-run marker cannot reach d2d.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 D2DArgs includes --vault-pay; tests pin it and the absence of lab flags
- [x] #2 stale D2BOT_RUN warned and stripped
<!-- AC:END -->
