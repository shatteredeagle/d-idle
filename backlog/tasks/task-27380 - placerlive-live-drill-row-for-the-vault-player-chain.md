---
id: TASK-27380
title: 'placerlive: live drill row for the vault player chain (displaced piece, stowed charm, Tidy 0 moves)'
status: Verify
controls: "n/a: no new measured run; status set from the card and git (board-close sweep 2026-12-17)"
verified: offline
assignee:
  - live-agent
created_date: '2026-12-10T14:00:00Z'
updated_date: '2026-12-10T14:00:00Z'
labels:
  - bot
  - drill
  - lane-lab
milestone: m-16
dependencies: []
priority: low
card: "placerlive"
branch: agent/placerlive
lane: next
live_check: "night window: tools/provingground command in docs/probes/placer-live-2026-12-10.md for row vault.placer-player-chain; success = GREEN, writes after start 0"
owns:
  - "tools/provingground/scenarios/vaultplacer.json"
  - "tools/provingground/golden/setup-banked.tsv"
  - "tools/provingground/scenarios/tiers.json"
  - "docs/probes/placer-live-2026-12-10.md"
  - "docs/probes/test-characters.md"
exclusive: []
contracts: []
result: "Proving Ground row vault.placer-player-chain (Carry, Equip that displaces a cap, Stow of a charm, then a Tidy preview) declared and validated offline (d2scenario validate, setup-golden); NOT run live, status pending; night-window command in docs/probes/placer-live-2026-12-10.md"
evidence: "merged to main, merge commit 9975bd080 (board-close sweep 2026-12-17: status from the card and git, no new run)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S

Card 2 of docs/research/vault-placer-scope-2026-12-10.md. Offline prep only: the row, its golden, the run checklist.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Row declared in tools/provingground/scenarios/vaultplacer.json; `d2scenario validate` and `setup-golden` clean
- [x] #2 Night-window command and capacity needs written in docs/probes/placer-live-2026-12-10.md; test characters recorded
- [ ] #3 Row run live GREEN with writes after start 0 (night window, not done here; live check only)
<!-- AC:END -->

Backlog cleanup 2026-12-20 (bclean-verify5): stays Verify, lane next. Live check: night window: tools/provingground command in docs/probes/placer-live-2026-12-10.md for row vault.placer-player-chain; success = GREEN, writes after start 0
