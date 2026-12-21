---
id: TASK-74378
title: 'uiart: vault item art, hero badge, identified default'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-13T18:52:00Z'
updated_date: '2026-12-15T21:25:00Z'
labels:
  - watch
  - feature
  - lane-ui
dependencies: []
priority: medium
ordinal: 68740000
card: "uiart"
no_milestone: "UI release candidate art track"
branch: agent/uiart
lane: next
verified: offline
evidence: "merged via queue #3180 (commit 819ff79, 2026-12-13); not verified live. Closed 2026-12-20 (backlog cleanup verify6): Flutter widget/golden tests on the lab Mac against fixture or fake data; real-bot UI checks are kept on the open UI rows (74347, 74379, 74380, 74382, 74383, 74385)"
owns:
  - "ui/lib/panels/vault.dart"
  - "ui/lib/panels/hero_panel.dart"
  - "ui/lib/art"
  - "ui/test/art_test.dart"
exclusive: []
contracts: []
result: "Vault cells draw game art from /watch/art (cached, glyph fallback); hero badge drops placeholder wording; identified default unified. Tests green on the lab Mac; not verified against a live bot with art. Closed Done 2026-12-20 (verify6): verified offline, needs no further live check."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Track ART of the first UI release candidate.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Vault cells load item art from /watch/art with cache and glyph fallback
- [x] #2 Hero badge no longer says placeholder (bot serves no class art)
- [x] #3 vault.dart identified default matches models.dart
- [x] #4 Flutter tests green on the lab Mac
<!-- AC:END -->
