---
id: TASK-75295
title: 'slantidote8: eight antidotes carried and drunk at the Andariel door'
status: Deferred
assignee:
  - credit-runner
created_date: '2026-12-21T18:08:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
dependencies: []
priority: medium
ordinal: 69168000
card: "slantidote8"
no_milestone: "SoloLeveling alignment (owner decisions 2026-12-21)"
branch: agent/slantidote8
lane: parked
lane_note: "owner 2026-12-26 (popup): outcome not measured: reopen when a recipe night or door bench measures its metric (live_check) within the ten-card outcome cap"
verified: U
result: "merged, not verified live: Andariel rows preAntidotes 1 -> 8 and carryAntidotes 4 -> 8 (all five class rows, data only, no knob); the gate takes the stock from the row (max with the plan), so gate.go is unchanged; two-build tests (Sorceress, Paladin) drink 8 and read 8/8 (12 with a living merc, mercShare 4 on top, unchanged)"
evidence: "go test -p 1 -count=1 -short ./internal/boss ./internal/task ./internal/plandata ./internal/effcfg ./internal/combat ./internal/bot; effcfg --app hash unchanged 74cf2b26a97d; merge 5ece095880 of agent/slantidote8 on origin/main; moved to Verify by groomapply1224 (TASK-75744, 2026-12-24), live check open"
partial: true
partial_reason: 'live reading (criterion 2) not taken'
live_check: "lane-lab: one arm group on the earned Andariel run; read poison damage share and deaths per arm."
owns:
  - "internal/boss/encounters.json"
  - "internal/task/gate.go"
  - "internal/boss/cure_test.go"
  - "internal/boss/preantidote_test.go"
  - "internal/boss/restock_test.go"
  - "internal/bot/hellrules_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Source: docs/probes/sololeveling-synthesis-2026-12-21.md rank 4; row ids below are from the seven audit docs `docs/probes/sololeveling-rowbyrow-<class>-2026-12-21.md`. Tags: V read in the audit, S secondary, U unverified; nothing here ran.

SoloLeveling vs ours: SoloLeveling buys 8 antidotes and drinks them all whenever poison resist is under the cap, which is always in Normal (`Scripts/andariel.js:27-32`, `TownOverrides.js:726-760`; PAL B17, BARB B20). Ours: `preAntidotes` 0 or 1, `carryAntidotes` 4 (`encounters.json`, `tuning_boss.go:111`), board gate asks 2 to 3 (`actgates.json:17`). Audits differ on the split (SORC 9, PAL 2, NEC 6, AMA 8, BARB 6); this card uses 8 and 8 and lets the arm settle the split (synthesis conflict 7). Poison as a cause of death is U (Paladin kill 6140 lost 413 life at the boss, S).

Metric: poison damage share at Andariel and deaths with the poison state active, antidote gold per attempt.

Lever freeze (R3 5.5, owner 2026-12-20): no new knob; data rows and code changes only; one behaviour change per arm group; no default flip without a reading on the new panel.

Behaviour change: the test runs against two builds (the default Sorceress and one other class), per AGENTS.md build flexibility; builds are data (profile or class rows), no class check in Go.

Review line: 2027-01-04 (14 days after filing): read the metric; if it did not move, revert the row or fold it into a constant.

Done when: the change merged with its test, metric read on the next arm group; the card is filed only, work not started.

Finding (lane-bot read, 2026-12-21, coordinator risk question: where do bought antidotes go, belt or pack). Tags: V read in code or docs, U unverified live.
- (V) Purchase: `buyAntidotes` (internal/town/shop.go:1044) buys through `buyUnit` (buy verb or a right click on the vendor item, shop.go:160-193) and counts belt plus inventory (`antidoteCount`, shop.go:1025). It chooses no destination. Order in the shop chore (internal/town/chores.go:756-781): scrolls, potions (kit and belt plan), THEN antidotes, then the pack buffer, so the planned healing and mana columns are filled before any antidote is bought.
- (V for pickup, docs/decomp-queue.md DECOMPBELT; U for a vendor right-click) The game puts a potion into the belt first: a column of the same kind, else an EMPTY column. The belt plan has no antidote column, so antidotes can take a belt column only when one is completely empty; they never displace a filled or part-filled healing/mana column (they are not the matching kind). With the usual four assigned columns there is no empty column and the antidotes go to the pack. The Andariel door already handles the other case: card mercantidote2 (docs/BACKLOG.md line "mercantidote2") drinks the smallest mana column empty to free a column for the merc antidote and never touches healing, rejuv or antidote columns.
- (V) Pack: antidotes do not stack, one cell each. `buyAntidotes` has no cell check (the keep-8 line, resource.packBufferKeepCells, guards only the pack buffer purchase). 8 + 4 (merc share, boss.mercShare with a living merc) = 12 cells of a 40 cell pack. If the pack has no room the buy fails with "gold did not change (no room...)", is logged and ends the attempt with a short count (no loop); whether the gate then holds the hero in town on `kitShort` is U.
- Number: the data as committed (carry 8, pre 8, merc 4) needs up to 12 pack cells and at most one belt column if one is empty. A tighter alternative is a total of 8 with a living merc: carryAntidotes 4 + mercAntidotes 4 (the old numbers) and preAntidotes 8 (drinks what it holds), or carryAntidotes 8 + mercAntidotes 0 (no merc feed). The card keeps 8 and 8 per the owner's SoloLeveling alignment; if the coordinator wants the cap, change `mercAntidotes` or `carryAntidotes` in the five Andariel rows of internal/boss/encounters.json, data only.
- Live check for lane-lab (add to the LIVE box): after the Andariel pre-buy log the belt columns and free pack cells; any "no room" buy line is a miss.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The change is made as described in the description (data row or code, no new knob) and its test passes for two builds
- [ ] #2 Live check (lane-lab): one arm group on the earned Andariel run; read poison damage share and deaths per arm.
<!-- AC:END -->
