# Skill proof: Assassin and Paladin builds, 2026-12-01

Author: Claude (agent skpassa). Card TASK-1477. User decision 2026-12-01: every skill is proven in the Proving Ground, CHEATED heroes allowed for mechanics only (never balance or pace). Rows in `tools/provingground/scenarios/skpassa.json`. One run each, seed 11, `-parallel 1`, nice 19, load under 12, lab d2d `d2d.rebase-20261130-d7e6d776-linuxbuild`. Setup before the run start by ledgered lab verbs (clvl 30, table points by `cmd skillpt`, 30000 gold, a tome, max mana 235 by debug stat 9 and 8). `writes after start: 0` in both (V: runner assertion `no_writes`). The runner printed "NOT RECORDED in the ledger" (host role unknown, `D2D_HOST_ROLE` unset here): results are in the per-run json and bot log only.

## 1. loadout.assassin-fireblast-cheated (`assassin_fireblast_normal30`): GREEN (V: results json, bot log)
- Deaths 0. Kills by last_skill: Fire Trauma 982, Wake of Fire Sentry 643, Quickness 5.
- `combat trap` lines: Wake of Fire Sentry 570. `combat buff`: Quickness 44. `combat shadow`: 0.
- Not provable with this table (it buys only Fire Trauma 7, Claw Mastery 1, Quickness 5, Wake of Fire Sentry 20): Fade, Shadow Master, Shadow Warrior, Death Sentry, Lightning Sentry, Charged Bolt Sentry. They need `assassin_sentry_endgame90` (clvl 36+) or a table change outside this card.

## 2. loadout.paladin-hammerdin-guide-cheated (`paladin_hammerdin_guide`, profile hammerdin): RED on a wrong expectation (V)
- Deaths 0. Kills by last_skill: Blessed Hammer 827, Smite 153, Attack 122. `combat aura up`: Concentration 1 line. Might and Prayer: 0 lines.
- The Might and Prayer assertions were my wrong expectation (Concentration is the held aura of the hammer band, Prayer is life-conditional, Might never swaps in); dropped from the row, expected GREEN now, not rerun.
- Holy Shield and Charge come from the Izual quest point (row 26): the hero has no quest point, so they are not learned (quest-point gap, TASK-1291). Not asserted.
- Default paladin build (TASK-1291): its unproven Blessed Hammer is the same cast as above (hammerdin_guide), Holy Shield as above. hammerdin_zeal (TASK-1310): the profile belongs only to `paladin_hammerdin_zeal_endgame90` (clvl 90), unreachable at clvl 30; Smite and Blessed Hammer share the casts above but the profile itself is unproven.

## Proposed proven.json rows (NOT written; promotion needs 2 of 3 seeds, here one)
- assassin/default: Fire Trauma, Quickness, Wake of Fire Sentry via `loadout.assassin-fireblast-cheated`.
- paladin/hammerdin: Blessed Hammer, Smite, Concentration via `loadout.paladin-hammerdin-guide-cheated` (Blessed Hammer is already seen GREEN in `loadout.paladin-hammerdin-late-cheated`).
