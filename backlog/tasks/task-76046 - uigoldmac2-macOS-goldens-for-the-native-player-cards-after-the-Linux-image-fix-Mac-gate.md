---
id: TASK-76046
title: 'uigoldmac2: macOS goldens for the native player cards after the Linux image fix; Mac gate'
status: To Do
assignee:
  - credit-runner
created_date: '2026-12-28T02:56:00Z'
labels:
  - docs
  - chore
  - lane-ui
dependencies: []
priority: medium
ordinal: 69464000
card: "uigoldmac2"
serves: "infra"
no_milestone: "follow-up of the six native cards merged 2026-12-27/28"
branch: agent/uigoldmac2
lane: next
verified: U
owns:
  - "ui/test/goldens/macos"
  - "docs/ui-build.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Linux goldens of the six player-facing cards are green in CI; macOS goldens were never made for them (a missing macOS file skips the check). Regenerate on the lab Mac via ui/tools/mac.sh (docs/ui-build.md), previous run: uigoldmac 7da10a9f87. Mac console locked or Screen Recording missing: stop and report.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 macOS goldens exist and pass for every golden test that has a Linux golden (playcap, unlock_chip, live_unlocks, vault_bulk, builds_by_hand, onboarding_welcome, away_playcap, loadout_edit, live_data), regenerated on the lab Mac
- [ ] #2 UI_GATES_MAC=1 tools/ci/ui-gates.sh PASS and ui/tools/gates.sh RESULT PASS on the lab Mac, last lines in the card result
<!-- AC:END -->
