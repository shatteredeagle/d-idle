# Skill proof: Druid, 2026-12-01

Author: Claude (agent skpdruid). Card TASK-1476. User decision 2026-12-01: every skill of every class is proven in the Proving Ground, CHEATED heroes allowed for mechanics only (never balance or pace). Both runs: seed 11, `-parallel 1`, nice 19, load 10 to 11 at the start, lab d2d `d2d.rebase-20261130-d7e6d776-linuxbuild`, one run each, `writes after start: 0` (V: runner assertion `no_writes`), deaths 0 (V: bot log `death report total=0`). Setup before the run start: clvl 30, table points by `cmd skillpt`, 30000 gold, a tome, max mana 235 (debug stat 9 and 8).

Rows (`tools/provingground/scenarios/skpdruid.json`): `loadout.druid-tornado-cheated` (`druid_tornado_endgame90`, the table with the most unproven skills at clvl 30: Raven, Spirit Wolf, Oak Sage, Arctic Blast, Cyclone Armor, Twister, Tornado) and `loadout.druid-fire-cheated` (`druid_fire_normal30`: Firestorm, Molten Boulder, Eruption; the default table buys no Cyclone Armor and no summons).

## Tornado row: RED on its own wrong assertions plus the blind census
- Casts at kills (last_skill, V bot log): Tornado 858, Arctic Blast 270; Cyclone Armor buff lines 45. Twister 0 (a fallback below the Tornado band, never reached).
- Raven, Summon Spirit Wolf, Oak Sage: each cast once at the start (`combat pet ... paid=true`, V), then `cast expect failed reason=no_effect` and `pets=0 grew=false` for all three; never recast. The census read pets 0, so whether the minions stood is U. First version asserted `combat summon`, which the Druid never logs (it logs `combat pet`): fixed in the row, not rerun.
- `minions_at_least` BLOCKED: `debug minions not observed`, with `lab-verbs-attach` and `read.minions` in `needs`; same unresolved gap as round 3 Necromancer (the census is not observed in the row run; a runner or lab-verbs issue, outside this card's owns).
- Cyclone Armor: cast and recast 45 times (buff lines), proven as a cast; whether the armor absorbed damage is U.
- Not in any table row to clvl 30, so unproven: Hurricane, Summon Grizzly, Summon Fenris, Heart of Wolverine, Spirit of Barbs (need the endgame table past clvl 30 or a table edit: a plandata change, outside owns).

## Fire row: GREEN
- Casts at kills: Firestorm 1117, Eruption 502 (V). Molten Boulder 0 (fallback in the band, never reached): not proven.
- Eruption (Fissure) is proven as a cast and kill; its aim rule radius 3 stays U.

## Proposed `data/capabilities/proven.json` rows (NOT written; CHEATED, one seed)
Eruption, Firestorm (druid fire), Tornado, Arctic Blast, Cyclone Armor (druid tornado). Not proposed: Raven, Spirit Wolf, Oak Sage (cast, no effect observed), Twister, Molten Boulder, Hurricane, Grizzly, Fenris, Heart of Wolverine, Spirit of Barbs.

## Findings for owners
- Druid summons log `cast expect failed no_effect` and `pets=0` right after the cast: a combat/census follow-up (not touched).
- The shared `needs` lab-verbs-attach / read.minions census still does not report in a Proving Ground row.
