---
id: TASK-76008
title: 'capresume: Resume and parked: waiting for you on the Away card'
status: Done
assignee:
  - live-agent
created_date: '2026-12-27T21:01:00Z'
labels:
  - watch
  - feature
  - lane-ui
dependencies: []
priority: high
ordinal: 69450000
card: "capresume"
no_milestone: "owner order 2026-12-27 player-facing ready queue"
branch: agent/capresume
lane: next
verified: U
result: "merged-ready, verified live no: Away card shows the parked card and Resume (reuses PlayCapModel/PlayCapCard, cap from GET /api/playcap minutes); widget tests with 30 min and 10 h caps, Linux golden; Mac goldens not run"
evidence: "flutter test test/away_playcap_test.dart test/uipanels_test.dart test/playcap_test.dart; flutter analyze clean"
owns:
  - "ui/lib/panels/away.dart"
  - "ui/lib/panels/playcap_card.dart"
  - "ui/lib/app.dart"
  - "ui/test/away_playcap_test.dart"
  - "ui/test/goldens/linux/away_playcap_parked.png"
  - "docs/ui-playcap.md"
exclusive: []
contracts: []
updated_date: '2026-12-28 02:21'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Show why the hero stopped (idle cap reached) and a one-tap Resume on the native Away card, reading the existing glance row playcap:parked and POST /api/playcap/resume. Builds on TASK-75999 (uiplaycap, Live page); must not duplicate it. Player outcome: back from the desk you see why the hero stopped and resume in one tap. MERGE AFTER THE 0.1.11 CUT (touches the window or data inputs of the release). Source: coordinator audit and ready-queue draft 2026-12-27 (player-facing work was about 3% of open cards).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 ui/lib/panels/away.dart shows the parked state and a Resume action; goldens and widget tests cover it; cap value read from data
<!-- AC:END -->
