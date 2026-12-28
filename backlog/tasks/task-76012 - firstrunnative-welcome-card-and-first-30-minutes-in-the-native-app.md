---
id: TASK-76012
title: 'firstrunnative: welcome card and first 30 minutes in the native app'
status: Done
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
result: "Welcome card on the Live page from /api/onboarding showWelcome, dismiss posts dismiss_welcome (per hero on the bot). Widget tests and Linux golden pass; Mac goldens not run. Verified live: no. API gap: no shape golden for /api/onboarding."
evidence: "flutter test test/onboarding_test.dart test/onboarding_golden_test.dart; flutter analyze clean"
owns:
  - "ui/lib/panels/onboarding.dart"
  - "ui/lib/state/onboarding_model.dart"
  - "ui/lib/panels/live.dart"
  - "ui/lib/app.dart"
  - "ui/test/onboarding_test.dart"
  - "ui/test/onboarding_golden_test.dart"
  - "ui/test/fixtures/onboarding/"
  - "ui/test/goldens/linux/onboarding_welcome.png"
exclusive: []
contracts: []
updated_date: '2026-12-28 01:33'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
A first-run welcome card that states the stance in ADR 0036 (the hero fights and survives on its own; the choices are yours until you earn the automation that makes them) and points at the first choices. ux-review D8 says the stance is invisible today. Copy comes from the ADR sentence. Player outcome: the choices-are-yours stance is stated in the first five minutes. MERGE AFTER THE 0.1.11 CUT (touches the window or data inputs of the release). Source: coordinator audit and ready-queue draft 2026-12-27 (player-facing work was about 3% of open cards).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 ui/lib/panels/onboarding.dart shows the welcome card once per account and can be dismissed; tests and goldens
<!-- AC:END -->
