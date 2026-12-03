# Paladin default plan review (Normal to clvl 30), veteran read, 2026-12-02

Author: Claude (d2-sme agent palreview). > status: current advice, applies nothing. Tags: V = read in the repo (path given), U = veteran memory or judgment, not looked up this run. Classic 1.14d, offline, softcore. No game was run.

## 0. Verdict
Sound skeleton, not yet solid. `paladin-normal30-v2` is the right default of the four, but three data choices cost pace and survival, and nothing proves it past clvl 18 uncheated. Fix the three diffs in section 5, then re-prove with section 6.

## 1. Which table is the default (V)
- `internal/plandata/build-catalog.json` `defaultVariant: "paladin-normal30-v2"` for `paladin_hammerdin`; `internal/leveler/build.go` `freshBuild["paladin"] = PaladinV2`. `paladin-normal30` (legacy) is kept only for existing heroes. `paladin-zealot-lite` is its own catalog build ("opt-in by name, never a default"). `paladin_hammerdin_guide` is tier `experimental`, opt-in.
- The combat side is the default Paladin profile in `internal/combat/classdata/profiles.json` (the entry with no `build`), not the `hammerdin` profile.

## 2. What v2 does, level by level (V, `build-paladin-normal30-v2.json`)
- Skills (33 points = 29 level points + Den 1 + Radament 1 + Izual 2): clvl 2 Might; 3 Sacrifice (Zeal prerequisite only; profile `avoid`); 4 Prayer; 5 Might x2 (Den point); 6-9 Might (7 total); 10 Smite; 11 Holy Bolt; 12-15 Zeal x4; 16 Holy Fire + Charge (Radament point); 17 Holy Fire (2 total); 18 Blessed Hammer 1; 19 Blessed Aim; 20 Concentration; 21-30 Blessed Hammer (13 by clvl 30 incl. Izual +2 at row 23).
- Stats: clvl 2-13 Str 2 / Vit 3 (Dex 1 at clvl 6); 14-19 Str 1 / Vit 4; 20-30 Str 1 / Dex 2 / Vit 2. Energy 0 throughout.
- Combat bands (V profiles.json): Attack with Might to clvl 11; Zeal from 12 (needs it learned); band at clvl 18 attacks Blessed Hammer, then Zeal, then Attack, with Concentration first in the aura ladder. Prayer only when resting under 70 percent life or fighting under 50 with at most 2 potions; Holy Fire only vs a crowd; Might otherwise.
- Merc (V `act2plan.json`): Act 2 Desert merc, Defiance, hire from clvl 12, always revive. No Act 1 Rogue step in plandata (grep, U whether code does it; `docs/sme/mercenary.md` says the free Rogue after Blood Raven is the correct early pick, V there).
- Potions (V `docs/plan/data/potions-belt.json`): belt `hp hp mp hp` for clvl 1-30; thresholds 55 percent heal, 35 rejuv, 25 mana, chicken 25. The plan JSON itself carries no gear, rune or town/gold choices: those are in `docs/sme/early-gear-policy.md` (V: wear what drops, no armor trips below clvl 15, gold order tome, potions, belt) and the knobs. Runewords Spirit and Insight are ladder-only and sit behind `items.ladderRunewords` (V `ladder_runewords.go`); offline 1.14d has none of them (U), so the gear path is drops, Malice/Stealth-class runes (U).
- Den respec: unused by design (`respec.enabled` false, V). Repo docs disagree whether 1.14d Normal gives a free respec after Den of Evil (`builds-sorceress-paladin-2026-11-30.md` says yes via a 2010 Blizzard text; `class-paladin.md` says none before Act 5). UNSURE. Cheap check: read Akara's dialog after the Den turn-in and log it.

## 3. Where a veteran would change it
1. Hammer too early (survival and pace). The profile switches to Blessed Hammer the moment it is learned (clvl 18, level 1: 14-18 magic damage, V class-paladin.md section 2) although Zeal 4 plus Might 7 is the better attack until about Hammer 5 (U). Mana pool is about 43 at clvl 20 with no Energy (V class-paladin.md section 3), so Hammer 1 burns 8 casts and then potions. Gate the band at clvl 23.
2. Two dead point groups. Smite (clvl 10) and Charge (Radament) exist only to reach Holy Shield (needs Charge and Hammer, clvl 24), which no row buys (V paladin-proof section 4) and Charge has driver `none` (V capabilities). That is 2 of 33 points doing nothing at clvl 30. Holy Fire stays at 2, far under the community 4 (V guides-paladin-barbarian 2a) while the Zeal phase is the longest (clvl 12-22).
3. Potions: Hammer from clvl 18 is a mana spender with one mana column of four (V potions-belt.json). The 2005 Hammerdin guide carries 1 red and 3 blue rows (V community-builds, single source). Also `resource.PlanFor` says melee `hp hp hp mp` while potions-belt.json says `hp hp mp hp`: two sources, which one governs is U.
4. Order of play (U, human norm; V docs/sme/pace-tables.md for the timetable): Den, skip Blood Raven until clvl 8-10 with potions (free Rogue), Countess for runes, Andariel at clvl 14-17 with antidotes (Paladin has no poison resist), Act 2 Radament, skip Summoner extras, Duriel at clvl 20-22 with Zeal not Hammers in the tomb corridors and cold resist from drops, Travincal, Mephisto about clvl 24-27, Diablo about 27-30. Normal needs no resist penalty (V resist-floors.md: Normal 0), so resist is not a gate until Nightmare entry (raw 60).
5. Stats are acceptable (U): Str for a 55-Str scepter and shields, Dex 42-ish by clvl 30 for some block, Vit the rest. Minor: Dex before clvl 20 is 21, so block is near zero for Act 1-3; fine because the bot does not plan around block.
6. Auras: Prayer at clvl 4 is a good resting aura (V, Maxroll skips it, community UNVERIFIED); Holy Fire needsCrowd after Concentration means it is never chosen once the band is on (V ladder order).

## 4. Which of the four is THE default
- `paladin-normal30-v2`: best. Hammer prerequisites met without respec, Zeal 4 at clvl 12-15, 33 points all legal, matches the user's "default to original game" rule. Keep.
- `paladin-zealot-lite`: Might 10, Zeal 5; steadier clvl 12-20 and a fair fallback if the proof shows Hammer 1-4 losing fights, but Hammer arrives clvl 21 and Prayer is demoted. Not the default.
- `paladin-normal30` (legacy): Resist Fire x3 and Holy Fire 4 before Zeal, Sacrifice as a skill; ignored by the ladder (V paladin-auras-2026-11-26 section 2). Reject.
- `paladin_hammerdin_guide`: all points saved to clvl 18 (rows 9-17 empty), Smite as the only attack, no Vitality before clvl 13, Str 3 / Dex 2 fixed. Weak life for Act 1 and Andariel; experimental. Reject.

## 5. Top 3 data diffs, ranked by expected effect
1. `internal/combat/classdata/profiles.json`, default paladin entry (no `build`), `bands[0]` (the `requires: "Blessed Hammer"` band): `"minLevel": 18` to `"minLevel": 23`. Data only. Zeal covers 12-22; Hammer is then about level 4-6 (Izual +2 at row 23 if done). Effect: no Hammer 1-3 fights in the clvl 18-22 stretch, Concentration is held back too. Verify: log `combat kill last_skill=` counts per clvl band; deaths in clvl 18-22.
2. `internal/plandata/build-paladin-normal30-v2.json`: row clvl 10 `{"skill":"Smite","points":1}` to `{"skill":"Holy Fire","points":1}`; row clvl 16 `{"skill":"Charge","points":1,"quest":"radament"}` to `{"skill":"Holy Fire","points":1,"quest":"radament"}`; hotkey F5 Charge row removed. Effect: Holy Fire 4 by clvl 17 (community 4), better Zeal-phase clear and Prayer-free sustain with a merc. Check first that `build-paladin_hammerdin_endgame90.json` does not assume Charge or Smite as already learned (it buys them itself, V rows 3 and later, U for Charge).
3. `docs/plan/data/potions-belt.json`: split `by_clvl` row `[13,30]` into `[13,17]` (`hp hp mp hp`, unchanged) and `[18,30]` with `"belt_cols": ["hp","hp","mp","mp"]`; add `paladin_normal30_v2` to `mana_heavy_builds.builds` only if the code reads the table by name (the file says it mirrors a `mana_heavy:true` flag; add the flag to the v2 table instead, U). Effect: Hammer from clvl 18 stops at "no mana", the commonest Paladin stall. Verify: `combat potion` lines by kind per clvl, belt-empty retreats.

## 6. What an uncheated proof run should assert ("writes after start: 0")
- Hero: fresh, zero setup writes (V paladin-proof section 2 harness). Run to clvl 30, not 1200 virtual minutes: V paladin-proof got clvl 17/14/18 at 1200 virtual min (seeds 11-13), under the repo's own floor.
- clvl by virtual minute (floor, from `docs/sme/pace-tables.md` section 5, U numbers; melee is not slower): clvl 12 by 4 h, 18-22 by 8 h, 30 by 24 h; fail below the floor, good at half-human or better.
- Deaths: at most 1 per act in Normal Acts 1-2 and none at Andariel, Duriel (V pace-tables no-loop rule: at most 5 Andariel attempts, 3 Blood Raven without a clvl change); 0 deaths with potions in the belt.
- Skill usage over the whole log: Zeal kills from clvl 12; Holy Fire `aura up` from clvl 16; Blessed Hammer kills only from clvl 23 after diff 1, with Concentration `aura up` active during them; Smite and Charge casts 0 (they should not exist after diff 2).
- Resource: potion drinks per fight, no belt-empty retreat before clvl 30, no death with `potions=0`; resist floors 0 (Normal).
- Merc: hired Rogue by clvl 8 or Desert merc by Act 2 entry, revived after death; `combat aura up` for Defiance read.
- Unproven today (V): Hammer and Concentration have no uncheated run; rerun4 (V paladin-hammer-rerun4-2026-12-01) is a CHEATED clvl 30 hero and proves only that the skill casts (154 kills, 0 deaths, 120 min).

## 7. Gaps for the research queue
No source states the 1.14d Den free respec; no classic Act 1 to 3 Paladin merc preference source; no measured Hammer 1-5 vs Zeal 4 damage-per-mana on this install; `class-early-game.md` is under `docs/research/`, not `docs/sme/`.
