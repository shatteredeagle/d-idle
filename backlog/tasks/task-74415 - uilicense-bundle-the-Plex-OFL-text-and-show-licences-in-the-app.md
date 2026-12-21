---
id: TASK-74415
title: 'uilicense: bundle the Plex OFL text and show licences in the app'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-13T23:41:00Z'
updated_date: '2026-12-15T22:29:00Z'
labels:
  - watch
  - feature
  - lane-ui
dependencies: []
priority: medium
ordinal: 68751000
card: "uilicense"
no_milestone: "RC blocker, OFL compliance"
branch: agent/uilicense
lane: next
verified: offline
evidence: "flutter tests ui/test/licenses_test.dart; didle-release dry run 12, GitHub run 49707544490 (success: ui-linux, ui-mac, ffmpeg-mac, mac, build; docs/releases/0.1.10.md) ; earlier: flutter tests ui/test/licenses_test.dart; didle-release dry run 12, GitHub run 49707544490 (success: ui-linux, ui-mac, ffmpeg-mac, mac, build; docs/releases/0.1.10.md) ; earlier: merged via queue #3220 (commit 48dcb36, 2026-12-13); not verified live"
owns:
  - "ui/pubspec.yaml"
  - "ui/lib/main.dart"
  - "ui/lib/app.dart"
  - "ui/lib/panels/licenses.dart"
  - "ui/test/licenses_test.dart"
exclusive: []
result: "Plex OFL asset declared, registered as IBM Plex Sans, Licences button in the About line opens an in-app view (no Material, so no showLicensePage). mac.sh check passes, release bundle holds the identical asset and NOTICES.Z. Not verified in a real window. | Cleanup 2026-12-20 (bclean-verify7): UI behaviour proven by widget/golden tests (ui/test/licenses_test.dart) and the ui-linux strict-goldens job green in didle-release dry run 12, GitHub run 49707544490 (success: ui-linux, ui-mac, ffmpeg-mac, mac, build; docs/releases/0.1.10.md); a real-window look is dismissed by ADR 0031 (synthetic proof); fixture-window run 2026-12-13 in docs/probes/ui-window-run-2026-12-13.md | Cleanup 2026-12-20 (bclean-verify7): UI behaviour proven by widget/golden tests (ui/test/licenses_test.dart) and the ui-linux strict-goldens job green in didle-release dry run 12, GitHub run 49707544490 (success: ui-linux, ui-mac, ffmpeg-mac, mac, build; docs/releases/0.1.10.md); a real-window look is dismissed by ADR 0031 (synthetic proof); fixture-window run 2026-12-13 in docs/probes/ui-window-run-2026-12-13.md"
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 OFL text is a declared asset and registered with LicenseRegistry as IBM Plex Sans
- [x] #2 AboutLine has a Licences button that opens an in-app licences view
- [x] #3 Test: registry holds the Plex OFL entry with the Reserved Font Name clause
- [x] #4 mac.sh check passes; release bundle contains the licence asset
<!-- AC:END -->
