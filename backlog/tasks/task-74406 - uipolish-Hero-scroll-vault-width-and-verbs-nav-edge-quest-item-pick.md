---
id: TASK-74406
title: 'uipolish2: Hero scroll, vault width and verbs, nav edge, quest item pick'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-13T22:44:00Z'
updated_date: '2026-12-15T21:27:00Z'
labels:
  - watch
  - feature
  - lane-ui
dependencies: []
priority: medium
ordinal: 68747000
card: uipolish2
no_milestone: "UI polish follow-up"
branch: agent/uipolish
lane: next
verified: offline
evidence: "flutter tests hero_scroll_test, vault tests; didle-release dry run 12, GitHub run 49707544490 (success: ui-linux, ui-mac, ffmpeg-mac, mac, build; docs/releases/0.1.10.md) ; earlier: flutter tests hero_scroll_test, vault tests; didle-release dry run 12, GitHub run 49707544490 (success: ui-linux, ui-mac, ffmpeg-mac, mac, build; docs/releases/0.1.10.md) ; earlier: merged via queue #3212 (commit 761d429, 2026-12-13); not verified live"
owns:
  - "ui/lib/panels/hero_section.dart"
  - "ui/lib/panels/vault.dart"
  - "ui/lib/panels/vault_actions.dart"
  - "ui/lib/panels/quests.dart"
  - "ui/lib/panels/shell.dart"
  - "ui/lib/app.dart"
  - "ui/lib/theme/tokens.dart"
  - "ui/assets/tokens.json"
  - "ui/test/hero_scroll_test.dart"
  - "ui/test/quests_choice_test.dart"
  - "ui/test/vault_actions_test.dart"
  - "ui/test/goldens/macos/shell_collapsed_1280.png"
  - "ui/test/goldens/macos/shell_expanded_1280.png"
  - "ui/test/goldens/macos/shell_focus_ring.png"
  - "ui/test/goldens/macos/shell_narrow_1000.png"
  - "ui/test/goldens/macos/shell_wide_1600.png"
result: "Hero scrolls as one view; vault grid width from tokens; nav edge sharpened; ring slot, Wear set, pin, discard and quest item pick added. Mac flutter check green (354 tests); NOT verified in a real window (no shot taken). | Cleanup 2026-12-20 (bclean-verify7): UI behaviour proven by widget/golden tests (hero_scroll_test, vault tests) and the ui-linux strict-goldens job green in didle-release dry run 12, GitHub run 49707544490 (success: ui-linux, ui-mac, ffmpeg-mac, mac, build; docs/releases/0.1.10.md); a real-window look is dismissed by ADR 0031 (synthetic proof); fixture-window run 2026-12-13 in docs/probes/ui-window-run-2026-12-13.md | Cleanup 2026-12-20 (bclean-verify7): UI behaviour proven by widget/golden tests (hero_scroll_test, vault tests) and the ui-linux strict-goldens job green in didle-release dry run 12, GitHub run 49707544490 (success: ui-linux, ui-mac, ffmpeg-mac, mac, build; docs/releases/0.1.10.md); a real-window look is dismissed by ADR 0031 (synthetic proof); fixture-window run 2026-12-13 in docs/probes/ui-window-run-2026-12-13.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: owner-run gaps (docs/probes/ui-window-run-2026-12-13.md) and unbuilt vault/quest verbs. Done when: the criteria hold and the Mac check is green.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Hero is one scroll view (merc bar inside), Codex reachable at small heights
- [x] #2 Vault tab grid uses the width (cell size range from tokens size.vaultCell*)
- [x] #3 Nav selection: crisp 2 px edge plus weaker glow, no BackdropFilter
- [x] #4 Vault: ring slot, Wear set, pin/unpin, discard with confirm, server words
- [x] #5 Quests: item pick card (choose, skip, cancel, nonce)
- [x] #6 Widget tests with a fake ActionApi; Mac check green
<!-- AC:END -->
