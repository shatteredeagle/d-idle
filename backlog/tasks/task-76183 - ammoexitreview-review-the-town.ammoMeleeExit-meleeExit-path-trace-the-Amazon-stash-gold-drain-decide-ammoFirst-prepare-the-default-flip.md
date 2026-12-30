---
id: TASK-76183
title: 'ammoexitreview: review the town.ammoMeleeExit meleeExit path, trace the Amazon stash gold drain, decide ammoFirst, prepare the default flip'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-30T08:37:00Z'
labels:
  - bot
  - bug
  - lane-hero
dependencies: []
priority: medium
ordinal: 69528000
card: "ammoexitreview"
serves: "bot-pilot"
no_milestone: "from G1 Amazon 129502 VOID triage"
branch: agent/ammoexitreview2
lane: next
verify: live
verified: U
result: "review and stash-gold trace in the card; default flip PREPARED (town.ammoMeleeExit 1, row default-on, config_hash e30ae07c8ffc, knobs.md regenerated): play-behaviour change when flipped; merged, not verified live; DO NOT MERGE before earned lab arms meet the enable_criteria"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "lab G1 Amazon treatment arms with town.ammoMeleeExit=1 meet the enable_criteria (4 treatment + 2 forced-broke seeds, earned, no stall over 60 vmin, kills/h above 300 on 3 of 4)"
started: 2026-12-30
owns:
  - "internal/town/ammo.go"
  - "internal/town/supplypolicy.json"
  - "internal/env/tuning_town.go"
  - "data/darklaunch/town.ammoMeleeExit.json"
  - "data/darklaunch/town.ammoFirst.json"
  - "internal/town/ammo_test.go"
  - "docs/knobs.md"
  - "release/gates.json"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
G1 Amazon 129502 (pin 74d6d90213, VOID) stalled ~3750 vmin broke with an empty quiver (log L100997 'launcher without quiver'; findings ~/.cache/tick lane-bot notes, worker file g1-amazon-129502.md); the fix town.ammoMeleeExit is a dark-launch row defaulting to 0 (internal/env/tuning_town.go:163). lane-lab now runs G1 Amazon with ammoMeleeExit=1 as a treatment arm. Hero-lane card filed by lane-bot at the coordinator's word 2026-12-30; 129502 stays VOID.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Review of internal/town/ammo.go and supplypolicy.json meleeExit against the enable_criteria in data/darklaunch/town.ammoMeleeExit.json, findings written in the card
- [x] #2 Stash gold 5111 -> 536 between vmin 91 and 228 in G1 Amazon 129502 traced (potions/TPs?) with log lines, and a recommendation whether town.ammoFirst should be on too
- [x] #3 Default-flip change prepared (data/darklaunch row, knob default 1, test with the Amazon and one other class), NOT merged until the lab treatment arms meet the enable criteria
- [ ] #4 Live check: lab G1 Amazon treatment arms with town.ammoMeleeExit=1 meet the enable_criteria (4 treatment + 2 forced-broke seeds, earned, no stall over 60 vmin, kills/h above 300 on 3 of 4) (live check)
<!-- AC:END -->

## Review (steps 1 and 2; tags V verified in code or log, U unverified)

- Test TestAmmoMeleeExitNoScrollNoPotions (internal/town/ammo_test.go, V passes): Amazon with purse 22 or 5, stash 0, bow worn, no quiver, no town portal scroll, no potions takes the bow off; Paladin keeps it (case of run 129502).

### Step 1: meleeExit path against data/darklaunch/town.ammoMeleeExit.json
Code read: internal/town/ammo.go (meleeExitOn 498, meleeExitDue 507, meleeExitHeld 542, stowLauncher 560, buyAmmo 252), chores.go:429, supplypolicy.json.
- Data vs code (V): the class switch is data, `supplypolicy.json` Amazon `meleeExit: true`; knob `town.ammoMeleeExit` default 0. Code gates: knob on, class row, `ammoPath == "bow"`, bot gear (not a player-owned set), right hand not pinned. Price is the vendor price of the ammoPlan lines (Arrows 81 gold, V log `shop: bought ... price 81`). No class name in Go. `ammoFirstQty` (60 here, 140 on the ammoqty branch) is data and belongs to town.ammoFirst, not to the exit.
- Criterion "no stall stretch (0 arrows, gold under 81) over 60 vmin": the code can satisfy it only after a town visit. The exit runs inside the ammo chore (buyAmmo), reached from ammoTodo (meleeExitDue counts) or, once held, from chores.go:429 on every visit. Gap G1 (U): in 129502 the hero ended with no town portal scroll, gold 22 and step Paused; a hero with no scroll and under 100 gold may never reach a town visit. The code has no field exit; the bot-lane saving_for portal loop is outside this card.
- Criterion "forced-broke reach gold 81 and ammo above 0 by vmin 60": after the exit the bow waits in the pack; the next visit with Gold+StashGold >= price buys and wears bow and quiver (wearRanged; equipTodo needs the ammo in the pack first, V ammo.go). Needs the bare-handed basic attack to kill: log `combat no bound attack skill, swinging the basic attack` was seen 117 times in the 129502 window (V), kill rate with empty hands at clvl 8 to 9 is U (the row's own why_off).
- Criterion "kills/h above 300, deaths at most 18, not flat at clvl 8 to 9": no code lever, measured only (U).
- Gap G2 (V code): meleeExitDue counts stash gold in "broke". A hero with stash gold is not broke, so no exit; she then spends the stash on potions and portals (step 2) and the exit fires only once the stash is empty. Stash gold is withdrawn by the visit, not by the exit. Correct as designed but it delays the exit by the stash.
- Gap G3 (U): `ammoPlan` with a hero that has a javelin in the pack returns false (thrower fallback). A start Amazon with the Javelin never exits.
- Proof line (V, ammo.go:577): `town: broke with an empty quiver, launcher taken off to fight bare-handed` (field `item`). Then `shop: bought item=Arrows price=81` (shop.go:191, field `gold left`) and the minute lines show `gold` >= 81 then arrows above 0; the worn quiver count is in the `worn at zone entry` line.

### Forced-broke start (for lane-lab; scenario row not added)
Twin of `level.fresh-andariel-amazon-b` (tools/provingground/scenarios/amazonassassin.json:5), same trigger, knob `town.ammoMeleeExit: 1` added to trigger.knobs, new id and seeds registered in data/seeds/heldout.d/:
```
"pre": {"hero_profile": "banked", "level": 8, "gold": 5,
        "worn": [{"code": "sbw", "slot": "rhand"}]}
```
- A quiver is not given, so the quiver slot is empty and `ammoRounds` is 0; the pack holds no arrows; gold 5 is under the 81 gold price. meleeExitDue holds at the first town visit (V from code; U live: the `worn` give verb for a bow with no quiver was not run).
- Why not the gate profile (V): data/gearTiers/amazon.json has only T14, T18, T22; every tier wears `hbw` plus the quiver `aqv` and the quiver count is whatever the give verb makes (U, "the ammo chore refills it"). `gateFieldsOnly` (gateprofile.go:31) allows only start town, level, gear tier, kit_extra, hero profile, gold, stash, waypoints, quests, belt, merc, board, full life; nothing in it empties a quiver, and `clear_kit` and `clear_gold` are not allowed fields. T14 is also clvl 14 gear for a clvl 8 hero. So a "Verified from gate" forced-broke start cannot exist today.
- Label (V from setup.go:380-410): `pre.worn` sets tag `worn`, so the run is CHEATED; `level` and `gold` are setup writes. The run is Unverified, mechanics evidence only (never an earned claim). Writes after start still must be 0.
- No-gold alternative: gold 0 writes nothing (`p.Gold > 0` only), so omit `gold` for 0.

### Step 2: stash gold 5111 -> 536, run 129502 (log: ~/.cache/andyrecert/exp-g1-amazon-andretreat-74d6d90213/level.fresh-andariel-amazon-b-129502/out/*.bot.log.zst, minute lines, `age` = vmin)
- V: stash 5111 at vmin 90..93 and 536 at vmin 227 (it reached 0 at vmin 233). The stash is only emptied by withdrawals at town visits; between vmin 85 and 228 `shop: bought` totals (V, summed from the log lines): Scroll of Town Portal 49 for 4900 gold, Minor Healing Potion 103 for 3090, Minor Mana Potion 49 for 2940, Arrows 8 for 648. Sum 11578 gold, of which about 5110 came from the stash, the rest from drops.
- The step names are mostly `Chores in town (emergency town portal)` 15 of the visible changes, plus `[ammo low]`, `[1 healing potions]`, `[pack 80% full]` visits. The potion count swings 0..6 every few minutes (V), so the hero burns about 1 potion per vmin and pays 100 for each emergency portal: 42 percent of the spend is portals, 27 percent potions, 25 percent mana potions, 6 percent arrows.
- Recommendation: do NOT enable town.ammoFirst on this evidence. Arrows were 6 percent of the drain; the drain is portals plus potions, which ammoFirst does not touch (it reorders ammo before potions only when the quiver is at or under the reserve). The 129502 stall began when stash and purse were empty; ammoFirst would have bought the last 81 gold of arrows earlier, but she would still be broke. Keep it a separate arm (U) after ammoMeleeExit is judged. A bot-lane card could look at the emergency-portal rate (49 in 140 vmin) and 49 mana potions for an Amazon; I did not touch that.
