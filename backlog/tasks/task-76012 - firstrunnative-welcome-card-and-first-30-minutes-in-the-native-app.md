---
id: TASK-76012
title: 'firstrunnative: welcome card and first 30 minutes in the native app'
status: Proposed
assignee:
  - live-agent
created_date: '2026-12-27T21:03:00Z'
labels:
  - watch
  - feature
  - lane-ui
dependencies: []
priority: high
ordinal: 69454000
card: "firstrunnative"
no_milestone: "owner order 2026-12-27 player-facing ready queue"
branch: agent/firstrunnative
lane: next
verified: U
owns:
  - "ui/lib/panels/onboarding.dart"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
A first-run welcome card that states the stance in ADR 0036 (the hero fights and survives on its own; the choices are yours until you earn the automation that makes them) and points at the first choices. ux-review D8 says the stance is invisible today. Copy comes from the ADR sentence. Player outcome: the choices-are-yours stance is stated in the first five minutes. MERGE AFTER THE 0.1.11 CUT (touches the window or data inputs of the release). Source: coordinator audit and ready-queue draft 2026-12-27 (player-facing work was about 3% of open cards).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 ui/lib/panels/onboarding.dart shows the welcome card once per account and can be dismissed; tests and goldens
<!-- AC:END -->
