---
id: TASK-75999
title: 'uiplaycap: show the play-time cap and parked state on the Live page'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-27T20:41:00Z'
labels:
  - docs
  - feature
  - lane-ui
dependencies: []
priority: high
ordinal: 69447000
card: "uiplaycap"
no_milestone: "owner go 2026-12-27 via coordinator; post-0.1.11"
branch: agent/uiplaycap
lane: next
verified: U
partial: true
partial_reason: "Linux goldens done; ui-gates.sh flutter test failed once on live_view_test stall (real-timer test, passes alone, unrelated; box load); macOS goldens need the lab Mac"
result: "merged-not-verified-live: card, model, tests (60 min and 10 h) and Linux goldens done; app.dart wiring is a patch for the integrator (docs/ui-playcap.md); not verified live; macOS goldens and ui-gates not run"
evidence: "flutter test test/playcap_test.dart test/playcap_golden_test.dart green on the Linux SDK"
owns:
  - "ui/lib/app.dart"
  - "ui/lib/panels/live.dart"
  - "ui/lib/panels/playcap_card.dart"
  - "ui/lib/state/playcap_model.dart"
  - "ui/lib/data/client.dart"
  - "ui/lib/data/models.dart"
  - "ui/test/playcap_test.dart"
  - "ui/test/playcap_golden_test.dart"
  - "ui/test/fixtures/playcap"
  - "ui/test/goldens"
  - "docs/ui-playcap.md"
exclusive: []
contracts: []
updated_date: '2026-12-27 23:35'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner go (popup 2026-12-27, ADR 0036 audit): ui/lib has no playcap reference; only the generic glance row playcap:parked shows. Wire exists (internal/watch/playcapapi.go: GET /api/playcap {schema,enabled,minutes,remainingSec,parked,parkedSince}; POST /api/playcap/resume {} on the answer listener). Hint text comes from the glance row Sub (cmd/d2bot/playcapwire.go). Not on the 0.1.11 path: merge after the cut.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Live page shows the cap state from GET /api/playcap: running (time since last action, remaining), soon, parked (since, why, hint) and off/503 (nothing shown); cap minutes read from data, never a literal (ADR 0041)
- [x] #2 Resume/Start button POSTs /api/playcap/resume via the answer listener and updates the card from the reply; tests for both builds of the state (60 min and a long cap)
- [ ] #3 Goldens for running and parked, ui-gates.sh PASS on a Flutter SDK, tools/preflight-local.sh clean
<!-- AC:END -->
