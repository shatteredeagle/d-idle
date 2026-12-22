---
id: TASK-75470
title: 'vaulttips: Pins and Ether tooltips, 12 px vault item names'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-22T23:26:00Z'
labels:
  - watch
  - feature
  - lane-ui
milestone: m-19
dependencies: []
priority: low
ordinal: 69253000
card: "vaulttips"
branch: agent/board-1222b
result: 'blocked, no code change: the native vault has no Pins or Ether label to attach a tooltip to (V3 described the old web page), and cell names already use t.type(small) = 12 px (tokens.json); not verified live'
partial: true
partial_reason: "card only, work not started; stays open after the board batch merges"
lane: next
verified: U
evidence: 'grep -in pins|ether ui/lib: no label; ui/lib/panels/vault.dart _NoArt base = t.type(small); ui/assets tokens type.small = 12; data/models.dart parses capacity.count/capacity only, not pins/pinLimit or upgrade'
owns:
  - "ui/lib/panels/vault.dart"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: ux-review-2026-12-03 V3 (Pins and Ether unexplained) and V1 (names too small). Size S. HOT FILE: ui/lib/panels/vault.dart has one integrator per day (AGENTS.md); at most one open branch owns it, so queue after any other vault.dart branch. Note: vault.dart:978 is the rarity-mark Text (fontSize 10), not the cell name; the cell name is the NoArt label at base t.type('small') (~:1283), so confirm the right size source before editing. The existing item tooltip is _tooltip at :882; Pins/Ether have none. Done when: both tooltips exist and names render at 12 px.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Pins and Ether labels show an explanatory tooltip in player words
- [ ] #2 Vault cell item names render at 12 px (confirm the cell name widget, not the rarity mark at :978); no overflow at the smallest cell size
- [ ] #3 Widget test and goldens updated; tools/ci/ui-gates.sh passes
<!-- AC:END -->
