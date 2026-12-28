---
id: TASK-76046
title: 'uigoldmac2: macOS goldens for the native player cards after the Linux image fix; Mac gate'
status: Done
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
result: "Added 9 macOS goldens (away_playcap_parked, builds_by_hand, loadout_edit, onboarding_welcome, playcap_parked_60, playcap_running_60, unlock_chip, vault_bulk_armed, vault_bulk_bar) and refreshed 4 (live_data, live_disconnected, live_unlocks_1280, live_unlocks_800) on the lab Mac via ui/tools/mac.sh. UI_GATES_MAC=1 tools/ci/ui-gates.sh exit 0 (last line: 00:20 +629 ~1: All tests passed!); ui/tools/gates.sh last line RESULT: PASS (all CPU and RSS gates). Fixture data only, not verified live."
evidence: "flutter test --update-goldens on the lab Mac; UI_GATES_MAC=1 tools/ci/ui-gates.sh; ui/tools/gates.sh"
updated_date: '2026-12-28 03:37'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Linux goldens of the six player-facing cards are green in CI; macOS goldens were never made for them (a missing macOS file skips the check). Regenerate on the lab Mac via ui/tools/mac.sh (docs/ui-build.md), previous run: uigoldmac 7da10a9f87. Mac console locked or Screen Recording missing: stop and report.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 macOS goldens exist and pass for every golden test that has a Linux golden (playcap, unlock_chip, live_unlocks, vault_bulk, builds_by_hand, onboarding_welcome, away_playcap, loadout_edit, live_data), regenerated on the lab Mac
- [x] #2 UI_GATES_MAC=1 tools/ci/ui-gates.sh PASS and ui/tools/gates.sh RESULT PASS on the lab Mac, last lines in the card result
<!-- AC:END -->
