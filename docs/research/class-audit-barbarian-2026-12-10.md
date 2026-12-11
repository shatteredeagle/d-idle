# Barbarian class audit: build lint mutation test, plan data, skill fidelity, gaps to an earned Andariel kill

> status: current (card barbaudit, 2026-12-10). Docs only; no Go change, no game. Modelled on `docs/research/class-audit-amazon-2026-12-10.md` (branch `agent/audit-amazon`, queued #2734). Read-only inputs: the build lint of branch `agent/buildlint` (queued #2730, not on main yet), the plan tables, the combat profiles, the older Barbarian docs and probes.

Tags: **V** read or run by this card (file, test or command named), **S** secondary (an older doc of ours or a public guide quoted by one, named), **U** unverified or from memory. Target: classic 1.14d, not D2R. Mutation runs were done in a scratch copy of the lint branch (tip `5a7f08b20`, a temporary test file, not committed anywhere); method and commands in "Reproduce".

## Summary

1. **The lint's "0 violations" for the Barbarian is real for B1 to B4, B6 and B7 and wrong for B5; it also cannot see a main attack that is never bought** (V section 1). B5: the stat allowance is `5*(clvl-1) + 5*diffs` from the first row. A 30-level table (`barbarian_melee_normal30`) accepts 10 stat points at clvl 2 (limit 5 per level plus the Lam Esen 5 credited at once); both 90/99-level tables (`barbarian_warcry_endgame90`, `barbarian_frenzy_guide`) accept 20. Removing every Frenzy point from the default table (its `main_attack` for clvl 25 to 30) gives 0 violations; removing every Bash point from the War Cry table gives 0.
2. **The default table's `main_attack` is dead data for the Barbarian and the profile disagrees with it** (V section 2). `main_attack` is applied only for the Amazon (`gearcheck.go:95`). The default `barbarian` profile lists `Bash, Double Swing, Attack` (Frenzy first from clvl 18 once learned), so Bash is the cast at clvl 6 to 24 although the table calls Double Swing the main attack and spends 12 points on it. The planner's own agreement fixture says Bash too (`internal/agency/testdata/agreement.json`). Frenzy needs a melee weapon in the off-hand (`gearcheck.go:71`); the shipped kit and the starting gear hold a shield there, so Frenzy was never cast in any measured cell (V `data/gearTiers/barbarian.json` T18: `2ax` plus `lrg`).
3. **Skill fidelity is wide on paper and thin in play** (section 3). The calc cells of all 30 skills equal game.exe (S, V run in `docs/research/skbarb-trace.md`: 0 of 27,800 differ), but the bot plays 5 attack skills and 3 buffs; Howl is a crowd side action; Whirlwind, Leap, War Cry casts as crowd rows, Battle Cry, Find Potion, Find Item, Grim Ward, Berserk, stamina and the weapon swap are not played. The immunity table lists Berserk under Fire (wrong) and no shipped default or War Cry table buys Berserk or Concentrate.
4. **The earned-run gap is a gate-and-supply story plus one unproven kit**: the best measured cells (CHEATED setup, 8 seeds) killed Andariel 2 of 8 at clvl 18 and 1 of 7 at 24; the paired lever rerun was 1 of 9 against 2 of 16 (S probes). No Barbarian row exists in `actgates.json` (V), so the board applies melee 15/14 while the probe proposed a provisional 26 that was never written. No earned Barbarian run exists.

## 1. Build lint mutation test for the Barbarian (V)

Method: scratch copy of the `agent/buildlint` worktree, a temporary test that loads the real tables (`LoadTables`, `LoadBuilds`, `LoadCatalog`), clones a real Barbarian table (`barbarian_melee_normal30`, `barbarian_warcry_endgame90`, `barbarian_frenzy_guide`; the five `sololeveling_barbarian_*` tables share the shape) and injects one fault. Baseline: `go run ./cmd/buildlint --class barbarian` prints `0 violations`; the three tables are clean before mutation.

| Rule | Injected fault (every table unless noted) | Result |
|---|---|---|
| B1 | extra level point in the first row; +3 Den of Evil points | flagged (`level-points`, `quest:den_of_evil`) |
| B2 | Frenzy at clvl 10 (needs 24); War Cry at clvl 12 (needs 30) | flagged, plus the B3 chain (`Frenzy<-Double Throw`, `War Cry<-Battle Cry`, `War Cry<-Battle Orders`) and `level-points` |
| B3 | Whirlwind without Leap Attack and Concentrate; Berserk without Concentrate | flagged |
| B4 | Fire Ball (Sorceress); Zeal (Paladin); typo `Double Swng`; zero-point entry; 25 points in Bash | flagged (`/class`, `/unknown`, `/points`, `/max`) |
| B5 | 6 stat points added to the first row | flagged on the 30-level table, **NOT flagged on the 90 and 99-level tables** |
| B5 | a negative stat entry | flagged |
| B6 | Barbarian removed from the catalogue defaults | flagged (`default:barbarian`) |
| B7 | hotkey that is a typo (`Frenzzy`) or a Sorceress skill | flagged |

**B5 miss, measured.** Extra stat points added to the first row (clvl 2) before the first flag: `barbarian_melee_normal30` accepts up to +5 (10 spent at clvl 2, flagged from +6, `diffs` is 1 because the table ends at clvl 30); `barbarian_warcry_endgame90` and `barbarian_frenzy_guide` accept up to +15 (20 spent at clvl 2, flagged from +16, `diffs` 3). Same cause as the Amazon: `lint.go` credits `statQuest*diffs` from the first row. Also: the table-wide total at clvl 90 is 445 points spent of 445 allowed (V by script), so the real tables have no overspend today; the check only fails to protect future edits.

**Gaps the lint does not see** (V by mutation or script; none fires):

| Gap | Evidence | Real instance in the Barbarian tables |
|---|---|---|
| main-attack skill never bought | every Frenzy point removed from `barbarian_melee_normal30`: 0 violations; every War Cry point removed from the War Cry table: 0 violations (a Battle Orders removal is only caught by the `War Cry<-Battle Orders` prerequisite) | none today |
| hotkey or main attack used before its first point | script over all `build-*barbarian*.json` | `barbarian_warcry_endgame90`: hotkey Shout from clvl 6, first point 11; hotkey and main attack War Cry from 30, first point 31; main attack Bash from 1, first point 2 (also in the default table) |
| catalogue default vs the Go maps | default switched to the endgame-only `barbarian_warcry` in the catalogue: 0 violations (`gear.DefaultBuild` and `endgameBuild` unchanged) | none today; three places name the default (section 2) |
| skill-point waste or stranded points | every skill entry removed from a table: 0 violations | none seen |
| point spent on a skill the profile never casts | no rule | Double Swing 12 points in the default table, never first in the profile (section 2) |
| quest-point timing | not checked inside the total | Den 5, Radament 15, Izual 21 on the 30-level table; the War Cry table tags itself U for timing |
| per-level skill cap (clvl minus reqLevel plus 1) | `data/build-cap-ratchet.json` already lists `barbarian_frenzy_guide` rows (Double Swing clvl 8 to 10, Frenzy clvl 26 to 28) | d2d does not enforce the cap (V `docs/points.md` line 34); whether game.exe 1.14d does is U (S: it is a Kolbot rule) |
| stat requirement of the kit (str for Spirit or Fortitude swords and armour) | the plan rows carry no kit | the War Cry table tags Str 43 by clvl 24 and 77 by clvl 50 (S, from `milestones.json`); the table adds 47 Strength in total on top of 30 base |

## 2. Plan data and the default build

Barbarian plan tables (V, `internal/plandata`):

| Table | Role | Default? | Notes |
|---|---|---|---|
| `barbarian_melee_normal30` | catalogue `barbarian_frenzy` default variant, `gear.DefaultBuild("barbarian")`, profile `barbarian` | yes | clvl 2..30; Bash 7, Axe Mastery 4, Double Swing 12, Howl, Shout, Double Throw, Battle Orders 1 each, Frenzy 6 (from clvl 25); stats Str 30, Dex 15, Vit 100, Energy 0; `main_attack` Bash 1 to 5, Double Swing 6 to 24, Frenzy 25 to 30; no hotkeys |
| `barbarian_frenzy_guide` | catalogue variant of the same build (`selector barbarian_frenzy_guide`, `combat: frenzy`, tier experimental) | no | clvl 2..99; Double Swing 13, Iron Skin 20, Frenzy 20, Battle Orders 10, Stun, Concentrate, Berserk and Natural Resistance 5 late; stat rows carry fixed 2/1/2 splits to clvl 16 then Vitality; no `main_attack`, no hotkeys; 5 rows already in the per-level-cap ratchet |
| `barbarian_warcry_endgame90` | `endgameBuild["barbarian"]` (selector `endgame`), catalogue build `barbarian_warcry` (not `classDefault`) | endgame only | clvl 2..90, no respec; Bash 8 carries clvl 2 to 29, Battle Cry 20, Taunt 20, Battle Orders 20, War Cry 20 from clvl 31, Howl 4; `mana_heavy: true`; hotkeys F1 Bash, F3 Shout, F4 Battle Orders, F2 War Cry |
| `sololeveling_barbarian_{start,leveling,frenzy,singer,whirlwind}` | catalogue group `community`, opt-in, experimental | never | five SoloLeveling orders to clvl 30 as data; selects profiles `barbarian`, `warcry`, `frenzy`, `whirlwind`; none has `main_attack` or hotkeys; `whirlwind` and `singer` buy no Whirlwind (Shout 18 points) |

How the default is chosen (V): `leveler.SelectBuild` calls `DefaultBuildName`, whose Go `defaultBuild` map has no Barbarian entry, then `gear.DefaultBuild`, a Go `switch` on the class code returning `barbarian_melee_normal30` (`internal/gear/gear.go:386`). `endgame` resolves through the Go map `endgameBuild` to the War Cry table. The catalogue (`barbarian_frenzy`, `defaultVariant`) serves the UI. All three agree today (V by reading them); B6 only checks the catalogue. The same "builds are data" breach as the Amazon audit.

**The Barbarian default does not continue past clvl 30.** The Amazon and Assassin catalogue entries carry an endgame variant with `fromLevel: 30`; `barbarian_frenzy` lists only the 30-level table and the guide table, and the War Cry table is a separate non-default catalogue build (V). `leveler/plan.go:60` walks "past the current level when more points" exist, but a table that ends at 30 has no row 31 (what a Barbarian does with later points is U; not run). A mid-game table switch is declared unsupported (`leveler/build.go` comment on `endgameBuild`), so "same default per class" for the Barbarian means a 30-level plan with no stated handover; the endgame table also starts differently (Bash only to clvl 29, no Double Swing or Frenzy). That is an owner decision (section 5).

**Which skill the profile casts, versus the table (V by reading).**
- `main_attack` of a table is applied by `gearFilter` only `if p.Class == d2.Amazon` (`internal/combat/gearcheck.go:95`). The Barbarian ignores it.
- Default `barbarian` profile bands (V `classdata/profiles.json`): from clvl 18 once Frenzy is known `[Frenzy, Bash, Double Swing, Attack]`, else `[Bash, Double Swing, Attack]`. `attackSkills` takes the list in order and skips only unusable or unaffordable skills, so Bash (2 mana) is the cast for clvl 2 to 24; Double Swing is a fallback that only runs when Bash is unaffordable (U: not observed live).
- The planner agrees with the profile, not the table: `agreement.json` has `profile Bash, plan Bash, best Bash` for the default table at clvl 6, 12, 18, 24 and `Frenzy` at 30 (V).
- The profile `barbarian/frenzy` (`combat: frenzy`) does put Double Swing first from clvl 6 and Frenzy from 24; it is the table `barbarian_frenzy_guide` that selects it.
- Frenzy additionally needs a melee off-hand (`dualWield`, `gearcheck.go:71`; the comment tags the pair rule U, and the d2d trace says the Frenzy do-function was not read, so whether a single weapon works is U, S `docs/research/skbarb-trace.md` B5). The start kit is a hand axe plus a shield (V live BARBLIVE, `docs/classes/barbarian.md`); the arena kit is a Double Axe plus a large shield in every tier (V `data/gearTiers/barbarian.json`). No code buys or keeps a second one-handed weapon (V grep: only `gearcheck.go` and a comment in `merc/kinds.go` mention it; `docs/process/barbarian-support.md` B2 lists it as a later card). Frenzy has therefore never been cast in a measured run (V by the rule, I that the logs would say so; not grepped).
- Barbarian profile numbers in `melee` differ by profile: default and warcry `surround 6` below 50 percent, frenzy and whirlwind `surround 4` below 65. The Andariel probe says the "fight on in a surround" change (6 below 50, was 4 below 65) was **reverted** (S `docs/probes/barbarian-andariel-2026-12-05.md` section 4), but `git log -- classdata/profiles.json` has no revert commit and the default profile still carries 6 and 50 (V). Either the revert was never merged or the data changed later; the measured arm (0 of 8) was not better than noise either way. A probe-versus-code mismatch to settle.

Sanity against a veteran build (S: the project's own SME file `docs/sme/class-barbarian.md` and `docs/classes/barbarian.md`, both Maxroll and Arreat based; the d2-sme agent was not run; D2R guide differences U):
- Default table: Bash 1, Axe Mastery 3, Double Swing 6 to 11, Howl, Shout, Double Throw (Frenzy prerequisite), Battle Orders 24, Frenzy 25 to 30, Vitality heavy, Strength 30, Dex 15. That is the Maxroll Normal route shape with the Whirlwind and War Cry respec removed (no respec in this bot); S Maxroll buys Mace Mastery, S the SME file buys Sword Mastery 10 and Frenzy 20 for a dual-wield sword path. Mastery depth is the notable difference: 4 points (Axe, chosen because the start weapon is an axe, U check live) against 10 in the SME file; Increased Stamina and Iron Skin are not bought (the 2026-11-30 guidefix removed them), so stamina is thin for the class with the lowest base (no stamina logic exists, section 3).
- `barbarian_warcry_endgame90`: matches the Maxroll War Cry end state in the tags (War Cry, Battle Cry, Taunt, Battle Orders 20; Find Item, Grim Ward, Increased Speed, Iron Skin, Natural Resistance, Leap 1 each; Howl 4 is below the guide's "max Howl", U). Opening: Bash 8 carried to clvl 17 with Strength first, no Double Swing, then Taunt 20 and Battle Cry 20 before War Cry exists at 30 (V skills.txt reqlevel, per the table tags). A veteran would respec at 30; without a respec the first 29 levels are a Bash-and-curses build, so it is an endgame table to continue into, not a fresh start (the probe cell: 0 of 8 at clvl 18, S).
- `barbarian_frenzy_guide`: the Double Swing, Frenzy, Iron Skin line to 99, the only table that takes Berserk (clvl 38 after Stun and Concentrate), the only physical-immune answer the tables contain. Experimental, opt-in.

`leveler.ParseBuild` still defaults an empty class to `"sorceress"` (V `build.go:145`); shipped tables all declare a class so the Barbarian cannot reach it. AGENTS.md forbids the fallback (same finding as the Amazon audit).

## 3. Skill fidelity, per skill

Columns: **cap** = `data/capabilities/capabilities.json` (reqLevel and prerequisites; the Barbarian rows are V from the patched skills.txt per `docs/process/barbarian-support.md`, a doc of ours); **combat** = `internal/combat/classdata` (`skills.json` row, profile use); **plan** = which tables buy it; **d2d** = the calc and rule check of `docs/research/skbarb-trace.md` (S: V run by that card, 0 of 27,800 calc cells differ; not re-run here, no fork grep: the fork directory has no source checkout on this box).

| Skill | cap | combat (`skills.json` / profile) | plan | d2d, notes |
|---|---|---|---|---|
| Bash | 1 | melee, left hand; first in the default band (clvl 1 to 24) | all | calc equal; the stun is an EType 5 row |
| Double Swing | 6, Bash | melee row; second in the default band, first in `frenzy` | default 12, guide 13 | calc3 attack rate +50 equal; the dual-weapon hit count (two hits with a weapon in each hand, S trace Q3) not played |
| Frenzy | 24, Double Throw | melee row; band from clvl 18 (default), 24 (`frenzy`); `dualWield` gate | default 6, guide 20 | stacking identical on both sides (S trace Q4); a Frenzy point converts a percent of damage to magic (Q8) |
| Stun, Concentrate, Berserk | 12 / 18 / 30 | melee rows; only `frenzy` lays out F7 and F8; no band casts Stun | guide only | Berserk is full magic damage (S trace Q8); capability notes say "prerequisite points here" |
| Howl | 1 | buff row; a **crowd mark** (radius 6, `minNear` 4, life 85) and the town-trip escape row in every profile (card barbsme, U live effect) | one point in each table, 4 in War Cry | **D3 to D5, d2d weaker**: fear 25 frames at L1 where game.exe has 75, ring reach about 4.7 subtiles against 15 at L20 (S trace). A soak on d2d understates Howl |
| Taunt, Battle Cry | 6 / 18 | Taunt buff row, no loop; **Battle Cry has no `skills.json` row**, capability driver none | warcry 20 each; sololeveling | **D6: d2d lets every ring missile hit (4.3 hits a monster) against 0.5 on game.exe** (S trace), so War Cry and Battle Cry damage in d2d is optimistic by about 8x until fixed |
| Shout, Battle Orders, Battle Command | 6 / 24 / 30 | buff upkeep, recast 30 s before the end (profile `skillRows`, U number); Battle Command only in `warcry`, `frenzy`, `whirlwind` buff lists | Shout 1, BO 1 default; BO 20 warcry; BC only sololeveling | state numbers not read back: Shout recast on every fight start, "no_effect" 28 times in one run (S probe follow-up) |
| War Cry | 30, Battle Cry + Battle Orders | melee row range 6 (now an attack; the 2026-11-02 trace said buff and uncastable, so that finding is fixed, V `skills.json`); first in the `warcry` band from clvl 30 | warcry table from clvl 31 | needs positioning and mana (mana_heavy); never run live |
| Whirlwind | 30, Leap Attack + Concentrate | melee, `hold`; only the `whirlwind` profile bands it and has a `whirl` move row; **no table buys it** | none | D1 hit radius 5 subtiles on game.exe against 5 cells on d2d (S trace); driver K12 unsupported (S barbarian-support B4) |
| Leap, Leap Attack | 6 / 18 | Leap has no row; Leap Attack has a move row (gap, escape) in three profiles | warcry 1 Leap; nothing buys Leap Attack except Whirlwind prerequisites | landing rules not compared (U) |
| Double Throw | 12, Double Swing (cap table) | melee row; no band; needs throwing weapons | 1 point as the Frenzy prerequisite | not a played skill |
| Find Potion, Find Item, Grim Ward | 1 / 12 / 24 | no rows, driver none (corpse target plus weapon swap) | warcry 1 each; singer 3 Find Item | calc only (S); the 1.14d Find Item chance table is in the trace; no weapon-swap rule exists (S barbarian-support B6) |
| Sword, Axe, Mace, Pole Arm, Throwing, Spear Mastery | 1 / 1 / 1 / n/a / 6 / 6 | passives need no rows | Axe in the default, Axe 3 in the guide, Mace in sololeveling | masteries read only `lvl` (S trace); the default buys Axe because the start weapon is an axe (U) |
| Iron Skin, Natural Resistance, Increased Stamina, Increased Speed | 18 / 30 / 12 / 24 | passives; Iron Skin has a stale `buff` row | guide, warcry | stamina is not read by any bot code (S B7); the old B8 "remove Iron Skin from the default buff ladder" is already done (the default profile buffs are Battle Orders, Shout, V) |

What is **not** modelled or wrong, each V by file:

1. **Immunity workaround** (`internal/combat/rules.go:259`): Physical lists Double Swing, Frenzy, Whirlwind (all physical hitters, useless against a physical immune), Magic and **Fire** list Berserk. Berserk, Concentrate and Frenzy are magic-typed (S trace Q8: Berserk 100 percent, Frenzy and Concentrate at one percent per Berserk point), so the Fire entry is wrong (trace B2, still present). The real answer to a physical immune pack is therefore Berserk (clvl 30, Bash, Stun, Concentrate first), and **only `barbarian_frenzy_guide` buys it (clvl 38)**; the default and War Cry tables buy no Berserk, no Concentrate, no Stun. Normal has no physical immunes (S `docs/sme/class-barbarian.md` section 0, T tables: none in Nightmare either, 2 to 4 types an act in Hell; U for 1.14d Normal beyond that), so this is not an Andariel blocker, only a Hell one. The `fight.go:706` caller feeds the workaround only for a target whose resistances were read; the read is by stat list or monstats (V `fighter.go:1160`).
2. **Dual-wield and weapon policy** (section 2): the Frenzy line, Double Swing's second hit and Whirlwind's two hits all depend on two one-handed weapons; the gear code has no rule to get or keep them and the arena kit never gives them.
3. **Stamina** is not read or managed (S barbarian-support B7); Increased Stamina is in no default table.
4. **`LadderRunewords("barbarian")` returns an error** (V `plandata/ladder_runewords.go:10`: rows only for Paladin and Sorceress), while the War Cry table lists `ladder_only: Spirit, Insight, Fortitude`. With `items.ladderRunewords` on, the Barbarian path would hit that error (U whether any caller reaches it unguarded; not traced).
5. **`resource/swing.go` has no Barbarian row** (Sorceress and Paladin only): scenario use only, returns an error that names the class (not silent).
6. **Sorceress-bound helpers**: `combat/skills.go:126-135` `attackOrder`, `buffOrder`, `Layout` call `ProfileFor(d2.Sorceress, b)` (the same dead code as the Amazon audit's item 2). The class-literal grep of `internal/combat`, `leveler`, `plandata`, `town`, `loot`, `resource`, `supply`, `gear`, `boss` finds Barbarian as data keys (potion factor 200 percent, prefs `DmgWeight 0.8`, `boss_levels`, `MeleeTank`, `chores-defaults`); an unknown class errors with its name (`LookupProfile`, `SelectProfile`), so there is no silent fall back to the Sorceress for a Barbarian on any path I read.
7. **Barbarian chore defaults** (`chores-defaults.json`): no mana potions, health 1 column, buffs Battle Orders and Shout, trip at 3 health potions or 25 percent durability. The arena probes used `hp1,hp1,mp1,mp1`; the SME review rates half the belt as mana a likely waste (S).
8. **Merc**: Act 1 Rogue is the Normal claim (ADR 0006, S probes); the SME file prefers an Act 2 Defiance or Prayer merc later. Merc gear has no equip verb in the fork (S gearTiers `gaps`); the merc was dead in a large share of logged runs (S probe).

## 4. What an honest earned Barbarian run to the Andariel kill needs

Evidence in hand (all CHEATED setup: fixed kit, set level, potions, Rogue, from town; mechanics and direction only, S):

| Cell | Result | Source |
|---|---|---|
| default table, clvl 14, 16, 18, 20, 22, 24 | 0/6, 0/7, 2/8, 0/8, 0/8, 1/7 | probe 2026-12-05 |
| War Cry table 18, Frenzy guide 18 | 0/8, 1/8 | same |
| lever rerun at 22 (portal-first, Howl, tome top-up) | levers 1/9; A/A 2/10 and 0/6 (pooled 13 percent, CI about 2 to 38) | levers doc 2026-12-06 |

No earned Barbarian run exists (V: `~/d2d-lab` has `earnedandy`, `earnedpal`, `earnedsorc` and none for the Barbarian; `docs/probes/test-characters.md` lists only fresh-hero level 1 to 30 smoke runs and a CHEATED loadout row). The runs end by the 45 virtual-minute budget, not by death; the hero chickens on Catacombs 4 (19 of 23 chickens at 16 to 28 percent life with an empty belt, S). Kit and potion supply, not skills, are what the probe blames. **Gate row**: no Barbarian row in `actgates.json` (V: classes Paladin, Sorceress, Necromancer only); `data/questboard/families.json` maps `barbarian` to the melee family, so the board holds her to 15/14 (S: a placeholder, see probe: "26 provisional, U" was proposed and not written). `internal/plandata/boss_levels.go` gives 14/13/11/10 to every class including the Barbarian (V).

Gaps, ranked (impact on a kill first):

| Rank | Gap | Evidence |
|---|---|---|
| 1 | The arena kit and the real bot never hold two one-handed weapons, so the Frenzy line and the SME's dual-wield advantage are untested; the shield kit also means a 377-life hero takes a crowd | V gearcheck, V gearTiers; S SME review Q1 point 4 and rank 4 |
| 2 | Potion supply: Minor Healing only from Akara (V `AkaraMin` table in the levers doc), the belt empties in about 17 s of a crowd fight with 8 to 11 potions in the pack; no in-fight refill; Find Potion is not played | S probe follow-up, levers doc |
| 3 | Default profile prefers Bash over the table's Double Swing (12 points that are not used) and the profile defaults changed (surround 6) against a probe that says reverted | V section 2 |
| 4 | No gate row; the board either auto-starts her at 15 or needs a provisional higher value | V |
| 5 | Lint blind spots: B5 slack, main attack or hotkey never bought, three default sources | section 1 |
| 6 | Merc dead or naked (no equip verb in the fork); Rogue revive on every portal trip not wired for the Barbarian runs | S SME Q1 point 5, gearTiers gaps |
| 7 | Howl fidelity: d2d fear 25 frames against 75, ring reach 4.7 against up to 15; bot Howl row measured only as "fired" (57 casts in one arm), not as benefit | S trace D3 to D5, levers doc |
| 8 | Default build has no stated continuation past clvl 30 and the War Cry table starts as Bash-only | V section 2 |
| 9 | Stamina, Find Item, Whirlwind, Berserk answer: not needed for Andariel (Normal), needed before Nightmare and Hell | S |

Ordered cards (new, hand-written proposals; ids to be taken by the coordinator; nights = worker-host heavy-run nights in the 23:00 to 07:00 EST window, hidden instances; every card takes the Barbarian plus one other class for its test, per AGENTS.md "Build flexibility"):

| Card | Title | Owns | Acceptance | Nights |
|---|---|---|---|---|
| BA1 | buildlint: credit stat quests by reachable level, add main-attack and hotkey purchase rule, default parity | `internal/buildlint/**`, `internal/buildlint/allowlist.json` (after #2730 merges) | stat quest points credited only from the clvl the quest is reachable (a 30-level table at most 5 over 5 per level); a rule that every `main_attack` and hotkey skill has a point by its `from_clvl` (the three War Cry rows and the default `Bash from 1` become fixes or allowlist entries); a rule that `gear.DefaultBuild`, `defaultBuild`, `endgameBuild` and the catalogue default agree per class; the mutation cases of section 1 kept as unit fixtures on a real Barbarian and a real Amazon table | 0 |
| BA2 | Barbarian main attack: one source of truth (table versus profile) and the surround numbers | `internal/combat/classdata/profiles.json` (barbarian rows), `internal/plandata/build-barbarian_melee_normal30.json`, `internal/combat/gearcheck.go` (class-aware main attack), tests | the table `main_attack` and the profile band agree at every clvl for the default Barbarian and one other class (a test, not a comment); the Double Swing points are used or moved; the surround numbers match what the probe says shipped (6/50 or 4/65 chosen on the A/A data); if the main attack is promoted for all classes, the Amazon behaviour is unchanged | 1 (8 seeds, clvl 18, A/A first) |
| BA3 | Barbarian gate row and board family | `internal/plandata/actgates.json`, `data/questboard/families.json` | provisional Barbarian row (level above the highest cell with kills, labelled U, `provisional: true`, retreat required) replaced only by BA8's measurement; unit test the board reads it | 0 |
| BA4 | Dual-wield weapon policy and a two-weapon arena kit | `internal/gear/**`, `internal/loot/**` (weapon pick), `data/gearTiers/barbarian.json`, `internal/combat/gearcheck.go` | with two one-handed melee weapons equipped Frenzy and Double Swing are cast; the bot keeps or buys a second one-hander (and drops the shield by a stated rule) and a two-class test shows a non-Barbarian is untouched; the d2d question "does Frenzy work with one weapon" answered by a read of the do-function or a live check and the `dualWield` comment retagged | 1 (SME rank 4: shield plus axe versus two weapons, 16 seeds) |
| BA5 | Immunity and tables: Berserk class option, ladder runeword row, swing data | `internal/combat/rules.go` (Barbarian entry), `internal/plandata/ladder_runewords.go`, `internal/resource/swing.go`, optional `build-barbarian_melee_normal30.json` tail | Fire entry removed; a physical-immune target proposes Berserk only when it has a point (two-class test); `LadderRunewords("barbarian")` returns a row or the caller is guarded; a decision recorded on whether the default buys Stun, Concentrate, Berserk before Nightmare | 0 |
| BA6 | Supply and survival for the melee tank: in-fight belt refill from the pack, potion grade, Rogue revive per trip | `internal/town/**`, `internal/resource/**` (owned by their cards; check first) | the "belt0 then chicken" pattern (S) drops in the Catacombs 4 drill; chickens per attempt and kills reported with an A/A pair; works for the Paladin as the second class | 2 |
| BA7 | Default continuation: clvl 30 handover for the Barbarian default | `internal/plandata/build-catalog.json` (barbarian entries), `internal/leveler/build.go` only if an owner decision allows | owner chooses the post-30 table (War Cry endgame, or the Frenzy guide extended); catalogue shows an endgame variant with `fromLevel 30`; the three default sources agree (BA1 test) | 0 |
| BA8 | Earned Andariel row for the Barbarian: fresh character, zero setup writes | `data/scenarios/**` row, results doc | N registered seeds, Normal, default table, `writes after start: 0`, Unverified/Verified/Earned label per `docs/process/run-labels.md`; kill rate with a Clopper-Pearson interval, potion and chicken tallies; the BA3 row replaced by the measurement | 3 |
| BA9 | Stamina read and Increased Stamina rule, Find Item with a weapon swap (loot feature) | `internal/combat/**` or `internal/bot/**` (stamina), `internal/town/**` (swap) | stamina below a line walks or drinks; Find Item hork pass after a boss kill with a stated gold/loot gain measured over N runs; after Andariel, not before | 2 |
| BA10 | Whirlwind and Leap driver (K12) | `internal/combat/**`, `internal/nav/**` | needed only for the Hell-era build; out of the Andariel path; one drill with the d2d D1 radius deviation named | 3 |

Order: BA1, BA3, BA5 and BA7 are offline and independent; BA2 before BA4 (the profile must decide what to cast before a weapon policy matters); BA4 and BA6 before BA8; BA9 and BA10 last.

## 5. Open questions

- Owner: for "same default per class", should the Barbarian default after clvl 30 be the War Cry endgame table (a different early game) or the Frenzy guide extended? Today the catalogue says neither.
- Does 1.14d let Frenzy use one weapon (the trace did not read the do-function), and does Double Swing need two? U; one read or one live check settles BA4.
- Does game.exe 1.14d enforce the per-level skill cap? U; d2d does not (V `docs/points.md`).
- The default profile's `surround 6/50`: shipped on purpose or a revert that never landed? (V: no revert commit; the probe says reverted.)
- Normal difficulty physical immunes: none expected (S SME file), U for 1.14d beyond the SME's tables.

## Reproduce

```
# scratch copy of the lint branch, then temporary test files (not committed):
go run ./cmd/buildlint --class barbarian          # baseline: 0 violations
go test ./internal/buildlint -run 'TestMutBarb' -v -count=1
python3 -I tools/backlog/check.py                 # card shape
```
The tests load the real tables with `LoadTables`, `LoadBuilds`, `LoadCatalog`, clone a table, apply one mutation and print the rule ids `LintBuild` and `LintAll` return, as in the Amazon audit.
