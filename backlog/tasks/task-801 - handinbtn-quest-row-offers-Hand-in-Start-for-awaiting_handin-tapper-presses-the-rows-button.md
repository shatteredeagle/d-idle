---
id: TASK-801
title: 'handinbtn: quest row offers Hand in / Start for awaiting_handin, tapper presses the row''s button'
status: Verify
assignee:
  - credit-runner
created_date: '2026-11-22T04:03:00Z'
labels:
  - watch
  - bug
  - lane-bot
milestone: m-16
dependencies: []
priority: medium
ordinal: 367000
card: "handinbtn"
owns:
  - "internal/questboard/desk_action.go"
  - "internal/questboard/desk_action_test.go"
  - "internal/questboard/desk.go"
  - "internal/watch/web/panels/quest-board/panel.js"
  - "internal/watch/testdata/questui/quest_ui.mjs"
  - "internal/watch/testdata/quests/"
  - "cmd/d2scenario/tap.go"
  - "cmd/d2scenario/tap_test.go"
  - "docs/questboard.md"
exclusive: []
contracts: []
lane: next
result: "Merged (agent/handinbtn); ACs 1 to 3 checked against desk_action_test.go and the quest-board panel. Remaining (live): AC 4 scenarios merc.kashya-handin and act1.burial.blood_raven on a lab slot. closecards3: status set to Done, merged on main; only the live or lab boxes above remain open (listed in Remaining). Board pass 2026-12-17: moved Done to Verify, merged with the live check still open: merc.kashya-handin and act1.burial.blood_raven green on a lab slot. Backlog cleanup 2026-12-20 (bclean-verify1): stays Verify, the only open item is the live check named in live_check."
live_check: "Proving Ground row on a lab slot (tools/live.sh d2scenario -id <row>, scenario file tools/provingground/scenarios/merc.json), seeds Paladin 11 and Sorceress 3; success = GREEN 3 of 3 with writes after start 0 (setups are CHEATED, so mechanics only) row merc.kashya-handin and act1 row act1.burial.blood_raven; success = quest row offers Hand in and the tapper presses it"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Row of an awaiting_handin part shows one button (Start without a record, Hand in with one)
- [x] #2 Table test over every board state: a button or a stated reason
- [x] #3 Tapper presses the server action of the row
- [ ] #4 merc.kashya-handin and act1.burial.blood_raven green on a lab slot
<!-- AC:END -->
