---
id: TASK-1146
title: >-
  ledexec: retire three dark knobs, graduate paletteFeed and loot.vault, two
  rows by_design
status: Done
assignee:
  - credit-runner
created_date: '2026-11-28T14:19:00Z'
updated_date: '2026-11-28T16:05:00Z'
labels:
  - bot
  - chore
milestone: m-9
dependencies: []
priority: medium
ordinal: 542000
card: "ledexec"
lane: next
result: "Retired bot.mercReviveUnverified (legacy chore no longer revives), invdesk.verbs, invdesk.instant (ui.managementFast stands for both); graduated watch.paletteFeed (D2_PALETTE_FEED=0 turns off) and loot.vault (measured runs stay off); town.identifyTome and ladder.enabled by_design. Offline only, not verified live."
owns:
  - "cmd/d2bot"
  - "cmd/d2dview"
  - "data/darklaunch"
  - "docs/knobs.md"
  - "docs/vault.md"
  - "docs/video-feed.md"
  - "docs/friend-guide.md"
  - "docs/merc.md"
  - "docs/inventory-actions.md"
  - "docs/design/item-verbs.md"
  - "docs/probes/merc-revive-live-checklist.md"
  - "internal/bot"
  - "internal/env"
  - "internal/invdesk"
  - "internal/loot"
  - "internal/town"
  - "internal/watch/palfeed"
  - "tools/itemverbs"
  - "tools/knobdump"
  - "tools/provingground"
exclusive: []
contracts: []
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 bot.mercReviveUnverified, invdesk.verbs, invdesk.instant retired
- [x] #2 watch.paletteFeed and loot.vault graduated (default on)
- [x] #3 town.identifyTome and ladder.enabled by_design
<!-- AC:END -->
