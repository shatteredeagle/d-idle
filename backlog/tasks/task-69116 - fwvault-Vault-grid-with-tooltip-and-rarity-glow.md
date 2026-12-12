---
id: TASK-69116
title: 'fwvault: Vault grid with tooltip and rarity glow'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-12T00:22:00Z'
labels:
  - watch
  - feature
dependencies:
  - TASK-69111
  - TASK-69112
priority: medium
ordinal: 68710000
card: "fwvault"
no_milestone: "owner decided Flutter 2026-12-10; native app UI week one, parallel to release work"
branch: agent/fwvault
lane: next
verified: U
owns:
  - "ui/lib/panels/vault.dart"
  - "ui/lib/effects/glow.dart"
  - "ui/assets/shaders/"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Week-one card 8 of 10. Mac work only through tools/labmac.sh on the lab Mac mini (load about 1.0 on 2026-12-11); GUI isolation: never on the owner's desktop, the worker host or the owner's Neo; capture only your own window. Plan: docs/research/flutter-app-week-one-plan-2026-12-11.md.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 2000 virtualised cells; scroll bench on the lab Mac: 0 frames over 16.7 ms, p95 build plus raster under 8 ms
- [ ] #2 tooltip after 400 ms hover; glow is a FragmentProgram on the hovered or rare cell only, uses the effects budget and falls back to a plain border
- [ ] #3 tooltip text from fixture (tipView API card comes later); screenshot compared to bake-flutter-vault.png, number recorded; idle and unfocused gates pass with the tooltip up
<!-- AC:END -->
