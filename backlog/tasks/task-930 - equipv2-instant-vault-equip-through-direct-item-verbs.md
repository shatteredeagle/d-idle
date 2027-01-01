---
id: TASK-930
title: 'equipv2: instant vault equip through direct item verbs'
status: Verify
assignee:
  - credit-runner
created_date: '2026-11-25T05:03:00Z'
updated_date: '2026-11-25T05:27:00Z'
labels:
  - watch
  - feature
  - lane-bot
milestone: m-20
dependencies: []
priority: medium
ordinal: 432000
card: "equipv2"
evidence: "merge 3ec77eaa93 on origin/main changed files under the card owns (git diff --name-only 3ec77eaa93^1 3ec77eaa93); drift.py code D before; board-drift-1229d"
verified: offline
board_note: "merged despite Deferred; status corrected by board-drift-1229d (git check of the merge)"
owns:
  - "cmd/d2bot/vaultequip.go"
  - "cmd/d2bot/vaultkeep.go"
  - "cmd/d2scenario/run.go"
  - "docs/adr/0029-vault-gold-payment.md"
  - "docs/decisions.md"
  - "docs/vault.md"
  - "internal/d2dctl/"
  - "internal/env/tuning_loot.go"
  - "internal/invdesk/pinslot.go"
  - "internal/vaultkeep/"
  - "internal/watch/"
  - "tools/provingground/scenarios/vaultequipv2.json"
exclusive: []
contracts: []
allow-adr: true
result: "merged, not verified live: open box needs a live or lab run (Live check on the sandbox image (needs the devp29 image)); closed by board-drift-1229d after a git check of the merge. Earlier result: Built offline and Proving Ground GREEN on the devp29 binary (swap and 10-piece wearset, Paladin 11, builder lab). NOT verified live on the sandbox image (needs devp29); Sorceress 3 not run. closecards3 Remaining (live): #5 need the live game, a browser or a worker-host run; not verified here. Board pass 2026-12-17: moved Done to Verify, merged with the live check still open: Live check on the sandbox image (needs the devp29 image). Backlog cleanup 2026-12-20 (bclean-verify1): stays Verify, the only open item is the live check named in live_check."
lane: parked
live_check: "live check on the sandbox image with the devp29 fork build: vault Equip and Wear set write the items at once (item equipdirect, item wearset), displaced pieces become vault records; Sorceress 3 row not run yet; success = GREEN on both classes, writes limited to the ADR 0029 purpose"
lane_note: "deferred 2026-12-25 (owner approved test-scope plan section 7.4, coordinator relay): blocked on an engine pin with the equipv2 capability; reopen when a pin carries it"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Size: M. User request 2026-11-25 (instant vault equip). Done when the one-tap flow wears at once and the sandbox runs the devp29 image.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Equip and Wear set write the items into the body slots through the direct verbs, old pieces become vault records
- [x] #2 Older image or knob 0 falls back to the order flow; measured run refused
- [x] #3 Unit and node tests for two classes pass
- [x] #4 Proving Ground vault.equip-v2-swap and set10 GREEN on devp29
- [ ] #5 Live check on the sandbox image (needs the devp29 image)
<!-- AC:END -->
