---
id: TASK-212
title: 'invui: inventory page with sell and keep marks, player equip and slot pins'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-09T13:53:00Z'
updated_date: '2026-11-10T16:54:00Z'
labels:
  - watch
  - feature
  - lane-bot
milestone: m-19
dependencies: []
priority: medium
ordinal: 163000
card: "invui"
verified: offline
result: "merged, not verified live: UI: the inventory desk is tested offline; its live drill sits in docs/live-checks.md. Earlier result: Offline only: desk, routes and wiring tested; table-dependent town and leveler tests compile but skip without game tables (U). Not verified live. Deployed to the preview sandbox, see docs/inventory-ui.md. closecards3: ticked #1, #2, #3 (desk and API tests green: go test ./internal/invdesk (V 2026-11-27)). closecards3: #4 not ticked, superseded by card nopins 2026-11-11, pins deprecated (docs/inventory-ui.md). closecards3 Remaining (live): #5 need the live game, a browser or a worker-host run; not verified here. Board pass 2026-12-17: moved Done to Verify, merged with the live check still open: A player equip pins the slot; the bot never undoes it; only the player s unpin ends a pin. Backlog cleanup 2026-12-20 (bclean-verify1): stays Verify, the only open item is the live check named in live_check."
evidence: "merged on origin/main; offline tests named in the result; no live run (board-drift-1229c)"
partial: true
partial_reason: "closed as merged, not verified live (board-drift-1229c): the unticked box needs a live or earned run, tracked in docs/live-checks.md"
owns:
  - "internal/invdesk"
  - "internal/watch/invapi.go"
  - "internal/watch/invapi_test.go"
  - "internal/watch/invui.go"
  - "internal/leveler/playerequip.go"
  - "internal/leveler/playerequip_test.go"
  - "internal/town/invmarks_test.go"
  - "cmd/d2bot/invwire.go"
  - "docs/inventory-ui.md"
  - "internal/watch/funwire.go"
  - "internal/watch/web/watch.html"
  - "internal/leveler/equip.go"
  - "internal/leveler/leveler.go"
  - "internal/town/town.go"
  - "internal/town/shop.go"
  - "internal/town/stashfull.go"
  - "internal/town/rebuy.go"
  - "internal/town/ammo.go"
  - "internal/bot/contracts.go"
  - "internal/bot/runner.go"
  - "internal/bot/leveling.go"
  - "cmd/d2bot/behaviors.go"
  - "cmd/d2bot/d2dwire.go"
  - "cmd/d2bot/d2dbackend.go"
  - "cmd/d2bot/live.go"
  - "cmd/d2bot/ladder.go"
exclusive: []
contracts: []
lane: "later"
live_check: "follow the live drill checklist in docs/inventory-ui.md on a lab hero: player equip pins the slot, bot never undoes it, only the player's unpin ends the pin (internal/invdesk instant_test.go covers it offline); POST routes refuse without the answer listener token"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Player inventory control on the watch screen. Done when the page, marks, equip and pins pass the offline tests and the live checklist.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Inventory page at /watch/inventory shows equipped slots, backpack, stash and belt with name, quality, props and a why line
- [x] #2 Sell and keep marks persist in the state dir and the town honours them (never-sell items refused)
- [x] #3 Equip request is queued, refused with a reason (not in town, class or stat requirements), done at the gear step through the normal click path
- [ ] #4 A player equip pins the slot; the bot never undoes it; only the player's unpin ends a pin
- [ ] #5 POST routes use the answer listener gates; two-class tests; live drill checklist in docs/inventory-ui.md
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Closed in the 2026-11-10 true-up (docs/research/project-review-2026-11-10.md section 3.1): merged, offline acceptance proven; open live checks moved to docs/live-checks.md (TASK-253).
<!-- SECTION:NOTES:END -->
