# Mana supply, what still starves it (2026-12-22, card manasupply, TASK-75351)

Tags: V verified (how), S secondary, U unverified. Offline only; evidence is the SXO3010 bot log (arm L, sololeveling Sorceress, 60 game hours, clvl 7 to 21) and the code on origin/main 89c4de6c1a.

## The draft of 2026-12-21 is stale (V)
- The belt repair failure it blames ("belt box click lifted the worn belt", "no column for mp ... emptying hp") is fixed by `beltmp` and `beltgrade2`. V: in SXO3010 the repair line is followed by `belt: put ... kind=mp ... inBelt=true` and `moved 3 potions from pack (hp 8->6 mp 3->6)`; `could not move` appears 0 times.
- The belt also fills: late minute rows show `mana 6` (two mana columns of three) right after each visit.

## What the log shows (V, counted from SXO3010)
- 342 `kitgate-trip` and 899 `town: restocked mana potions` in 60 game hours, 2004 Minor Mana Potions bought (33 per game hour), 4363 `combat out of mana: backing off`, 32 `kit trip cap`. Gold is not the limit: 2300 to 3000 carried at every visit (stash 50k to 120k).
- A typical visit (22:16:38): wantMP 2, then 4, bought 6 Minor Mana Potions, 468 gold spent of 3000, belt mp 0 -> 6, pack mp 0. Vendor stock is `Minor Mana Potion/60` only (no Light, no Greater), clvl 19 pool 101 mana, one minor potion restores about 30.
- So one visit carries 6 x 30 = 180 mana, under two pools, and the hero empties it in 2 to 4 real minutes of fighting. The shop buys exactly the belt plan (`band.Want`, 6 at 12 slots) and `bufferWant` returns nothing because the Sorceress packBuffer row is `none`. The purse, the stock and the belt layout are not the limit; the carried quantity is.

## Cause and fix
1. Supply cap (V): spare mana in the pack is zero by data (`internal/d2/classtraits.json`: no `packBuffer` row for the casters), although the buffer machinery (`internal/town/packbuffer.go`, knob `resource.packBufferPct` 100, gold floor 250, 8 free cells kept) works and buys last, only above the floor. Fix: Sorceress, Necromancer and Druid get `{"fromClvl": 6, "mpBarPct": 150, "mpMin": 4, "mpMax": 6}`: mana only, no healing spares. 6 spares at pool 101 (150 percent of the pool in minor potions, capped), 4 at a pool of 35 to 80. A build with no mana column buys none (bufferWant checks the belt plan).
2. Kit gate read (V, code): `kitRead` counted belt mana only while `tripReasons` (manatripgate) counts belt plus pack. With spares in the pack the gate would send the hero home while the pack still holds mana. `kitRead` now adds pack mana when the pack counts as stock (as it already does for healing).

## Decision conflict, say it plainly
docs/decisions.md line 275 (D5): "caster mana pack buffers are NOT a default: one treatment arm group after the J arms". The 2026-12-05 buffer was withdrawn on deaths 8 to 15 of 24 (V sololeveling-synthesis, R3 line 236). That run predates `beltmp` (belt repair that lifted the belt, so a pack buffer there stayed in the pack and the belt stayed empty: U whether this explains the deaths). The owner's 2026-12-22 call "fix the supply first" is the reason this card ships it on; to take it back delete the three rows (data only) or set `resource.packBufferPct` 0.

## Not verified (U)
- Whether 6 spares lowers `combat out of mana` and deaths: needs the live arm named in the card (Nova arms and the SXO3010 baseline).
- Whether the vendor really sells no Light/Greater mana potion at clvl 21 (the stock line is all we have; U if a second page or another vendor exists).
- 12 game minutes per belt is demand-bound: the larger lever may be mana per kill (skills, `mana_starved` warnings in the planner shadow), not supply.
