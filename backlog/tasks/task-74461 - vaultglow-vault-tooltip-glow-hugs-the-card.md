---
id: TASK-74461
title: 'vaultglow: vault tooltip glow hugs the card'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-14T18:03:00Z'
updated_date: '2026-12-15T22:36:00Z'
labels:
  - watch
  - bug
  - lane-ui
dependencies: []
priority: medium
ordinal: 68764000
card: "vaultglow"
no_milestone: "small UI bug fix"
branch: agent/vaultglow
lane: next
verified: offline
evidence: "flutter tests ui/test/vault_tip_glow_test.dart; didle-release dry run 12, GitHub run 49707544490 (success: ui-linux, ui-mac, ffmpeg-mac, mac, build; docs/releases/0.1.10.md) ; earlier: flutter tests ui/test/vault_tip_glow_test.dart; didle-release dry run 12, GitHub run 49707544490 (success: ui-linux, ui-mac, ffmpeg-mac, mac, build; docs/releases/0.1.10.md) ; earlier: merged via queue #3279 (commit 6f5f2e3, 2026-12-15); not verified live"
owns:
  - "ui/lib/panels/vault.dart"
  - "ui/test/vault_tip_glow_test.dart"
exclusive: []
contracts: []
result: "Fixed: the tooltip glow Stack took the tight 270 px slot; VaultTipCard now shrink-wraps (Align widthFactor 1). Widget test passes; not verified visually or live. | Cleanup 2026-12-20 (bclean-verify7): UI behaviour proven by widget/golden tests (ui/test/vault_tip_glow_test.dart) and the ui-linux strict-goldens job green in didle-release dry run 12, GitHub run 49707544490 (success: ui-linux, ui-mac, ffmpeg-mac, mac, build; docs/releases/0.1.10.md); a real-window look is dismissed by ADR 0031 (synthetic proof); fixture-window run 2026-12-13 in docs/probes/ui-window-run-2026-12-13.md | Cleanup 2026-12-20 (bclean-verify7): UI behaviour proven by widget/golden tests (ui/test/vault_tip_glow_test.dart) and the ui-linux strict-goldens job green in didle-release dry run 12, GitHub run 49707544490 (success: ui-linux, ui-mac, ffmpeg-mac, mac, build; docs/releases/0.1.10.md); a real-window look is dismissed by ADR 0031 (synthetic proof); fixture-window run 2026-12-13 in docs/probes/ui-window-run-2026-12-13.md"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 glow box equals card size (widget test)
<!-- AC:END -->
