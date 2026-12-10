# Necromancer class audit: build lint mutation test, skill cap, plan data, skill fidelity, gaps to an earned Andariel kill

> status: current (card necroaudit2, TASK-40750, 2026-12-10). Docs only; no Go change committed, no game. Modelled on the Amazon, Assassin, Barbarian and Druid audits of the same date (`docs/research/class-audit-*-2026-12-10.md`). It builds on `docs/research/necro-rollout-scope-2026-12-10.md` (TASK-36100) and does not repeat its inventory of drills, rows and nights; section 6 says what is new. The cap rule is `docs/research/decomp71-skill-cap-2026-12-10.md`.

Tags: **V** read or ran by this card (file, test or command named), **S** secondary (an older doc of ours, named), **U** unverified or from memory. Target: classic 1.14d, not D2R. Mutation runs used a temporary test in `internal/buildlint` against the real tables on main (`LoadTables`, `LoadBuilds`); it was deleted before the commit (reproduce block at the end).

## Summary

1. **The lint's "0 violations" for the Necromancer is real for B1 to B4, B6 and B7 and wrong for B5, and it has no cap rule.** Every injected fault of B1 to B4 and B7 fires (section 1). B5 accepts 10 stat points at clvl 2 on a 30-level table and 20 on a 90-level one (same slack as the other classes: the Lam Esen 5 is credited from the first row). Not seen at all: a main attack or hotkey skill that is never bought, stranded points, the decomp71 per-level cap, and catalogue-vs-Go default drift. B8 (cap) is not on main (V: `lint.go` header lists B1 to B7); card TASK-40711 (buildlint8) owns it.
2. **The default Necromancer table obeys the decomp71 cap on every level (V replay, section 2).** `necromancer_summoner_normal30` has 0 breaks in 29 rows, as do `_leveling_normal30`, `_endgame90`, `_guide`, `_sme`, `_ce1` and the SoloLeveling tables. The one Necromancer table that breaks it is `necromancer_poison_nova_sme` (14 row-level breaks, 2 first breaks: Poison Dagger from clvl 6 to 17, Poison Nova at clvl 38). It is the catalogue default variant of the `necromancer_poison_nova` build, not the class default. This is the best result of the five audits so far.
3. **The default is a sane summoner whose levels differ from the veteran path in three places** (section 3): Raise Skeleton and Skeleton Mastery at 4 and 4 by clvl 17 where the class SME file has 5 and 5, with five Skeletal Mages bought instead of one; Bone Armor 1 where the SME has 3; no curse beyond Amplify Damage in 30 levels, so the profile's Iron Maiden, Weaken, Decrepify and Lower Resist rows are inert for it. None is a bug. The owner-level question (which table is the shipped default, Q2 of the scope doc) stays open and has numbers now.
4. **Minion and curse code is the most developed of any class, and rests on three unproven numbers** (section 4): the summon caps (`step3` curve, mage max 4, Revive max 8, all U), the mage and non-Clay golem census class ids (364, 290 to 292 are not V), and the curse states other than Amplify Damage 9 (Weaken 19 is S; Iron Maiden, Decrepify, Lower Resist, Dim Vision have none, so a 3-try cast memory stands in).
5. **Data names are the Necromancer's weak spot, not logic.** `chores-defaults.json` names summons "Skeleton" and "Golem" and no buff (none is a skill name, V); `capabilities.json` holds both `FireGolem` and `Fire Golem`; the plan tables use `BloodGolem` and `IronGolem` while the profile lists `FireGolem`, `Fire Golem` (section 4, items 4 and 5).
6. **No earned Necromancer run exists** (V: TASK-21500 AC #3 unticked per the scope doc; I re-read `level.fresh-andariel-necro-b/-c`, section 5). What the two rows need is below; the first run decides everything else.

## 1. Build lint mutation test for the Necromancer (V)

Baseline: `go run ./cmd/buildlint --class necromancer` prints `0 violations`; `LintBuild` over all 12 Necromancer tables (including the SoloLeveling ones) returns 0 for each. Each row below is one injected fault on a clone of a real table (`necromancer_summoner_normal30` unless named).

| Rule | Injected fault | Result |
|---|---|---|
| B1 | second level point in the clvl-2 row; extra point at clvl 30; a second Den point; a third Izual point | all flagged (`level-points`, `quest:den_of_evil`, `quest:izual`) |
| B2 | Clay Golem at clvl 4 (needs 6); Bone Spear at 12 (18); Poison Nova at 20 (30) | all flagged (B2, plus B3 for the missing prerequisite and B1 for the extra level point) |
| B3 | Skeleton Mastery with Raise Skeleton removed; Corpse Explosion with Teeth removed; Revive at 40 without Iron Golem (endgame90) | all flagged (`Skeleton Mastery<-Raise Skeleton`, `Corpse Explosion<-Teeth`, `Revive<-IronGolem`) |
| B4 | Fire Ball (Sorceress); "Blood Golem" (the table name is `BloodGolem`); a zero-point entry; 25 points in Raise Skeleton | all flagged (`/class`, `/unknown`, `/points`, `/max`) |
| B5 | 6, 10, 15 extra stat points in the clvl-2 row, `_normal30` | **+5 passes (total 10 at clvl 2); +6, +10, +15 flagged.** Slack 5 |
| B5 | 10, 15, 20, 25 extra, `necromancer_summoner_endgame90` | **+10 and +15 pass; +20 and +25 flagged.** Slack 15 (total 20 allowed at clvl 2) |
| B5 | a negative stat entry | flagged |
| B7 | Sorceress hotkey (Fire Ball); typo hotkey (Bone Spier) | both flagged |
| B6 | not re-run: the Amazon and Druid audits showed no catalogue-vs-Go parity rule; the Necromancer has three sources (catalogue `necromancer_summoner` classDefault, `gear.DefaultBuild("nec")` `internal/gear/gear.go:380`, `endgameBuild["necromancer"]` `internal/leveler/build.go:270`) and they agree today (V read) | no rule, no drift |

**Known holes, measured for this class:**

| Hole | Evidence | Real Necromancer instance |
|---|---|---|
| B5 stat slack | table above: `limit = 5*(clvl-1) + statQuest*diffs`, so Lam Esen's 5 is credited on row 1 and `diffs` is 3 past clvl 30 | 30-level tables carry 5 spare points at every level, 90-level tables 15. The real default spends exactly 5 per row (V replay: 145 points over 29 rows), so no real table hides here today |
| Main attack never bought | `TestMut`: all skill rows removed from the default: 0 violations; Teeth removed from the default: only `Corpse Explosion<-Teeth` fires, a prerequisite hit, not ownership | `necromancer_summoner_normal30`: `main_attack` Teeth from clvl 1, first point at 5 (rows 1 to 4 swing; the note says so). `_endgame90`: Teeth main attack from clvl 1 with first point at 13; Corpse Explosion main attack from 6, first point at 16. `_ce1`: same Teeth gap as the default. The tables are honest in notes, the lint cannot tell an intended gap from a typo |
| Hotkey before its first point | `TestMut`: removing the Amplify Damage point (hotkey F6 from clvl 11): 0 violations | none in the shipped tables (V replay: every `hotkeys[].from_clvl` has a first point at or before it in all 12 tables) |
| B8 cap | no per-point rule | `necromancer_poison_nova_sme`: Poison Dagger holds 2 at clvl 6 (cap 1) and stays over the cap at clvl 7, 8, 8, 9 to 13, 15, 15, 16, 17; Poison Nova 10 at clvl 38 (cap 9). 0 violations reported by the lint (V replay) |
| Stranded points | `TestMut`: all skill entries removed: 0 violations | `_sme`, `_poison_nova_sme` and `_guide` carry rows with no skill entry (clvl 57 on in the nova table, 63 on in `_sme`, 99 in `_guide`); points saved by design, U that the leveler banks them |
| Catalogue default vs Go maps | not mutated; agree today | `defaultBuild` in `leveler/build.go` has Sorceress and Paladin only; the Necromancer default comes from `gear.DefaultBuild`, the same "builds are data" breach as every class |

## 2. Per-level skill cap (decomp71) against the Necromancer tables

Rule (V `docs/research/decomp71-skill-cap-2026-12-10.md` section 0, run against game.exe): the nth point of a skill needs `clvl >= reqlevel + n - 1`. I replayed every Necromancer table row by row with reqlevels from `data/capabilities/capabilities.json` (decomp71 says they equal skills.txt for every skill in it; V), counting every entry, not only the first break.

| Table | Rows | Breaks |
|---|---|---|
| `necromancer_summoner_normal30` (default) | 2..30 | **0** |
| `necromancer_leveling_normal30` (Teeth, Bone Spear) | 2..30 | 0 |
| `necromancer_summoner_ce1` | 2..30 | 0 |
| `necromancer_summoner_endgame90`, `_guide`, `_sme` | 2..90/99 | 0 |
| `sololeveling_necromancer_start`, `_bone`, `_bonefinal`, `_summon`, `_poison` | 2..30 | 0 |
| `necromancer_poison_nova_sme` | 2..99 | **14 rows**: Poison Dagger at clvl 6 (2 vs cap 1), 7 (3 vs 2), 8 (4 and 5 vs 3), 9 (6 vs 4), 10 (7 vs 5), 11 (8 vs 6), 12 (9 vs 7), 13 (10 vs 8), 15 (11 and 12 vs 10), 16 (13 vs 11), 17 (14 vs 12); Poison Nova at 38 (10 vs 9) |

Default table, level by level (V): the tightest rows are Clay Golem at clvl 6 (first point exactly at reqlevel), Raise Skeletal Mage 1 at 12 and 2 at 13 (reqlevel 12, so 13 is the earliest second point), and Bone Armor at 14. Raise Skeleton 8 at clvl 30 against a cap of 30, Skeleton Mastery 8 against 30, Corpse Explosion 5 against 25, mage 8 against 19: the cap never binds after clvl 14 because the table spends only 8 points in any skill.

Two level-timing facts that the cap does not catch (V table tags): the quest points sit on clvl 5 (Den), 15 (Radament, Act 2) and 21 (two Izual points, Act 4). A row's quest point is bought "as soon as it is granted" (table schema), so a hero that kills Andariel at clvl 17 has not yet earned the clvl-15 and clvl-21 points; the plan rows cannot reach them before the Act 1 boss in the earned run. At the Andariel fight the default hero holds 17 points (16 level plus Den), not 18 (section 5).

The fix direction for the one breaking table is data only (bank the Poison Dagger points and add them as the levels allow; the table reaches 20 Poison Dagger anyway). The shipped default needs none.

## 3. Plan data and the default build

| Table | Role | Notes (V, `internal/plandata`, replay) |
|---|---|---|
| `necromancer_summoner_normal30` | catalogue `necromancer_summoner` classDefault (default variant), `gear.DefaultBuild("nec")`, combat profile `summoner`, the table of `level.fresh-andariel-necro-c` | clvl 2 to 30, 33 skill points (29 level, Den 1, Radament 1, Izual 2). Raise Skeleton 8, Skeleton Mastery 8, mage 8, Corpse Explosion 5, Clay Golem 1, Amplify Damage 1, Bone Armor 1, Teeth 1. Stats: clvl 2 = 3 Energy + 2 Vit, then Vit with Str 5 at 12, 13, 17 to 20 and 2 at 21 (Str 32, Vit 110, Energy 3 by 30). Dex 0 |
| `necromancer_summoner_endgame90` | `endgameBuild["necromancer"]` (selector `endgame`), catalogue second table | clvl 2 to 90. Same opening as the default; Raise Skeleton 19, Mastery 20, Amplify Damage 20, Corpse Explosion 20, Golem Mastery, Summon Resist, BloodGolem, IronGolem, Revive 1, the six single-point curses; Teeth main attack from clvl 1 with its first point at 13 |
| `necromancer_summoner_sme`, `_guide` | catalogue variants, experimental, opt-in (`levelerBuild ...`) | `_sme` is the class SME's path to clvl 99 (Raise Skeleton and Mastery 5 and 5 by clvl 12, one mage, Amplify Damage 1, Bone Armor 3, BloodGolem + IronGolem + Revive 1 at 30). `_guide` is the Maxroll order |
| `necromancer_summoner_ce1` | opt-in, `_normal30` with one Corpse Explosion point and the freed points into mages and Clay Golem | main attack Teeth first point at 5 |
| `necromancer_leveling_normal30` | catalogue `necromancer_bone`, combat `bonespear` | Teeth to 13, Bone Spear 10, Corpse Explosion 6; no summons; Iron Maiden at 12 |
| `necromancer_poison_nova_sme` | catalogue `necromancer_poison_nova` default variant, combat `poisonnova` | the cap breaker of section 2; 20 Poison Dagger, Poison Nova 20 |
| `sololeveling_necromancer_{start,bone,bonefinal,summon,poison}` | catalogue group `community`, opt-in; `_start` is arm b of the earned rows | rewritten as data from a public bot; `_start` is Teeth 12 and Bone Armor 1 at clvl 17, Bone Spear from clvl 20, 60 Energy points over the table (U for the earned bot: it has no summons before Clay Golem and one Golem Mastery point) |

**Sanity against the veteran build** (S: `docs/sme/class-necromancer.md` section 4 and the Maxroll summoner guide cited in the table tags; the d2-sme agent was not run this card):

- At clvl 17 the default holds Raise Skeleton 4, Skeleton Mastery 4, mage 5 (4 without the Radament point), Clay Golem 1, Amplify 1, Bone Armor 1, Corpse Explosion 1, Teeth 1. The SME's Andariel readiness row is "Raise Skeleton + Skeleton Mastery 5 each, mage 1+, life >= 150, 6 health potions, Defiance or Prayer merc" (S section 10), and the SME path at clvl 17 holds 6, 6, mage 1 (V `_sme` replay). The default trades one skeleton level and one mastery level for four mage levels. Skeleton count follows `level/3 + 2` for level 4 and up and 1 per level below it in the profile (S Kolbot, profile `step3`), so 4 gives 3 skeletons, 5 and 6 give 3 and 4, a 1-skeleton difference at the boss (U: the real formula was not read from skills.txt this card). Which is better against Andariel is U and is what the earned rows measure. Skeletal mages are ranged and fragile (S SME section 2); skeletons tank. The default's choice follows the "mages from 12" tag, an own order for a bot with no positioning micro (V table tags).
- Bone Armor 1 against the SME's 3: Bone Armor absorbs `11/20/30` at levels 1/10/20 (S SME table), so the default pays a spell cast for a small shield. U whether the extra points matter in Normal.
- Curses: only Amplify Damage reaches a hero by clvl 30 in the default, and the SME says "Amplify" is the only curse its summoner needs before Hell (S section 4). The profile's Iron Maiden (reqlevel 12), Weaken and Decrepify rows exist for builds that buy them (`_endgame90`, `_sme` at 30). Not a defect.
- Defence against Andariel's poison: the table buys no poison resist and no Energy beyond 3; the plan relies on gear, antidotes and the merc (the scope doc's N5, U).
- **Default stats**: Dex 0 throughout, Str 32 by 30. Necromancer base Str 15 means 47 Str at 30 (S SME class table); the Str is for light armour and a wand/staff (V table tag "Str 25 for gear"); the replay shows 32, not 25 (the tag is older than the row edits; the table's last Str spend is 2 at clvl 21). Cosmetic.

`leveler.ParseBuild` still defaults an empty class to `"sorceress"` (V `build.go:145`); `LoadBuild` rejects a table without `class` first, so a shipped table cannot reach it. `SelectProfile` documents "ties: the Sorceress" for a hero whose skills match no profile (V `classdata.go:586`): a Necromancer with a skill set the profile does not use is scored across all classes. The `summoner`, `poisonnova`, `bonespear` and `default` profiles each carry a required `necro` block (`validateNecro`, V), so a Necromancer that resolves to its own profile cannot fall back silently. Both are AGENTS.md "no silent Sorceress fallback" cases; neither bit a Necromancer in anything I read.

## 4. Skill and passive fidelity

Columns: capability tier and kind from `data/capabilities/capabilities.json` (all 31 Necromancer rows have an empty `tier`, V: none says experimental or unsupported; no Necromancer row in `proven.json`, V grep is empty for the class); combat from `internal/combat/necro.go`, `necro_corpse.go`, `classdata/profiles.json`.

| Skill | What the bot does | Verdict |
|---|---|---|
| Raise Skeleton, Raise Skeletal Mage | `planSummon` (necro.go:195): golem first, then for each summon rule while `census < wantMinions(level)`; the corpse must be a hostile-class monster in mode 12 within `summonReach` 4, or `corpseSearch` 14 with a walk when no hostile is within 10. `capSeen` learns the cap when a paid cast raises nothing and clears when the census drops. Cost check `s.Cost > Mana - MaxMana/10` blocks the cast | Raising needs a corpse: V (the code returns when `Corpses` is empty). Counts: `step3` curve from Kolbot (S), mage max 4 and Revive max 8 are U (`profiles.json` sources say so); real counts come from skills.txt params, not read. The first game-cap run learns them live |
| Skeleton Mastery, Golem Mastery, Summon Resist | passive or no use: no row in `skills.json` (V: Skeleton Mastery, Golem Mastery, Summon Resist all missing) and `deriveMeta` returns false for passives | The bot cannot misuse them; their levels reach the minions in game, not in our code. Nothing reads the mastery level to size the army |
| Clay Golem (golem list) | cast while `Golems == 0` and the skill is known, in profile order `FireGolem`, `Fire Golem`, `Clay Golem` | Fires for the first golem in the list the hero owns. `skills.json` has no row for `IronGolem`; Fire and Blood Golem census class ids 290 to 292 are not V (the minion kind code comment says V only for 363 and 289) |
| Revive | `corpseBest` aim, kind `revive`, census through monster state 105 (U meaning), max 8 U. Revive is `reqlevel 30`, so no default table reaches it before clvl 30 | Drill `necro.revive-after-death` RED (scope doc). Unproven; unreachable for an Andariel run |
| Corpse Explosion | `corpseExplode` only when no summon is wanted; `corpseNearPack` radius 6 and `minHit` 2 (both U) | Main attack from clvl 15 in the default; Teeth is the corpse-free fallback. Immunity table lists it under Physical and Fire (U which type the explosion deals) |
| Teeth, Bone Spear, Bone Spirit | `bolt` rows, range 20 or 25 | Magic damage in the table; immunity workaround lists Magic first. Used by `bonespear` and `poisonnova` profiles only |
| Poison Nova, Poison Dagger | `self` range 8 and `melee` rows in `skills.json`; `poisonnova` profile band from clvl 30 | Nothing in the default reaches it. Never cast live (S scope doc). Andariel is poison-immune in practice (decomp57 in the scope doc), so the nova line is a bad Act 1 plan; V that its table also breaks the cap |
| Bone Wall, Bone Prison | **no profile row, no `skills.json` row, no layout key** (V grep: only plan tables and capability data name them) | Tables buy 1 to 7 points of Bone Wall (`_bonefinal`, `_start`); the bot never casts it. Points for a skill the bot does not use |
| Bone Armor | buff ladder, state 14 read (V live 2026-10-29, `docs/classes/smoke-necromancer.md`). `Bone Armor` has no duration, recast when the state is gone | Fine. Chores defaults name no buff for the class (below) |
| Amplify Damage (state 9 V), Weaken (19 S), Iron Maiden, Decrepify, Lower Resist, Dim Vision, Terror, Confuse, Life Tap, Attract | `curseFor` takes the profile's list in order: Iron Maiden `eliteOrBoss`, Amplify any, Decrepify/Weaken `eliteOrBoss`, the rest unconditioned. `pickCurseTarget`: boss or elite scores +100 within 20 subtiles and above 25 percent life. Cast memory 3 tries, curse life capped by `auralencalc` at the skill's level | Curses are cast on bosses: V by the code path. With `combat.deliveryUpkeep` 2 (default since 2026-12-04, V `tuning_combat.go:221`) `Curse()` returns false and the mark driver (`mark.go`) curses instead; I did not read it for the Necromancer (U which rule it applies). States other than 9 and 19 are not read (the rule "state not proven readable, fall back to memory" holds). `skills.json` has no row for Dim Vision, Terror, Confuse, Life Tap, Attract: the cast falls to `deriveMeta` (a buff row), U that this works. Lower Resist states and its boss effect U (scope doc) |
| Minion tracking | `CountMinions`: `IsFriendly` census, class 363 skeleton, 364 mage, 289 to 292 golem, anything with state 105 "other" | V live for 363 and 289 only; whether mages come as one class (364) or four elemental variants, and whether Blood, Iron and Fire Golem are 290 to 292 in that order, is U. A mage class id outside 364 counts as "other" or nothing and the census would read the mage cap as always unmet |
| Boss corpses | `Corpses` skips `Monster.Boss`, `NPC` and `!Killable` per monstats | U (never seen live); the right default. Andariel's death raises nothing |
| Stance | `behindArmy` 4 subtiles, slack 3, `bossMin` 2 minions | U judgment (profile source line) |

**Not in the bot, by design or gap:** Skeleton Mastery scaling is not read; Bone Wall and Bone Prison are never cast; Poison Explosion is never cast (listed in the immunity table, no profile band); Attract, Confuse, Dim Vision and Terror have no `skills.json` row; Terror's `escapeCC` is "idea only, U" (V profile text).

**Data mismatches (V):**

1. `internal/plandata/chores-defaults.json` Necromancer row: summons `["Skeleton", "Golem"]`, buffs `[]`. Neither summon is a skills.txt name (`Raise Skeleton`, `Clay Golem`), and the default table buys Bone Armor. A silent data mismatch the lint does not read. Same class of fault as the Druid's "Creeper".
2. `capabilities.json` holds `BloodGolem`, `IronGolem`, `FireGolem` and `Fire Golem`; the plan tables and `skills.json` use the first three, `skills.json` also has both Fire Golem spellings, and the profile lists both. `classdata.go:153` says the catalog name is U ("skills.txt `FireGolem`, display `Fire Golem`"). One spelling is dead data; reading skills.txt (a Wine-less, offline read) settles it.
3. `classOptions[Necromancer]` (`rules.go:251`): Magic {Bone Spear, Bone Spirit, Teeth}, Poison {Poison Nova, Poison Dagger}, Physical and Fire {Corpse Explosion}. It is only used to log an immunity workaround at `fight.go:706` in the Druid audit's reading (V in that audit, not re-read here). Not Sorceress-literal. Missing: Poison Explosion, Bone Wall as a blocker, and the army itself as the workaround against a physical-immune pack (the skeletons are physical, S SME section 7: "cured by Amplify Damage or by the bone/poison/curse skills").
4. `Corpses`: `(u.X == 0 && u.Y == 0)` is an "unread position" guess (U, V code comment).
5. The capability table says every one of the 31 Necromancer rows has an empty tier; the Druid audit found the same for its class. Necromancer rows that ran live in 2026-10-29 (golem, skeletons, mages, Bone Armor 14; S scope doc, `docs/summon.md`) are not in `proven.json`.

## 5. What the earned rows need for an Andariel kill, and how this differs from the earlier scope

The two rows (V `tools/provingground/scenarios/levelfresh.json`): `level.fresh-andariel-necro-b` (arm `sololeveling_necromancer_start`, seeds 2860 to 2865) and `-c` (arm `necromancer_summoner_normal30`, seeds 2866 to 2871). Both: zero writes after the start (`no_writes`), `leveler.gearScore` 1, `board-taps` driver tapping Den, Burial Grounds, Cain, Tools of the Trade and the other quests listed, `boss_killed` Andariel with `stop_on`, 4000 virtual minutes, `read.minions` needed, `expect_label Earned`.

What `-c` needs the hero to have at the fight, by this table (V replay): clvl 17 (level floor 17 alone, 15 with a merc, V scope doc), points 16 level + Den 1 = 17, so Raise Skeleton 4, Skeleton Mastery 4, mages 4, Clay Golem 1, Amplify 1, Bone Armor 1, Corpse Explosion 1, Teeth 1 (the Radament point is Act 2). Against the SME's readiness row that is one skeleton level and one mastery level short and three mages over. The honest gates, in order of what blocks the run:

1. **A run has to happen** (N1 of the scope doc). Everything below is S or U until one result reports.
2. **Act 1 passage before Andariel without cheated levels.** `necro.act1-earned` was BLOCKED in 2026-11-22 (Rogue Encampment exit refused 37 times, Den not finished in 45 virtual minutes under a CHEATED level; not re-measured, S scope doc).
3. **Merc survival.** The class has `mercEarlyRogue`; no earned evidence the merc reaches Andariel (S `necro-cell-reconcile`: merc death is the top red factor).
4. **Poison.** No resist, no antidote rule in the table or the chores row (section 4 item 1: buffs and summons data are wrong, potions 1:1). Andariel's bolt poison is the threat (V scope doc, decomp57).
5. **Mana for the army rebuild.** Energy 3, Vit 110: pool about 65 at clvl 17 (S necrosolid, the first-contact deaths at `golem mana:1; mage mana:1; skeleton mana:1`). The default pays for four mages (about 8 to 12 mana each, S SME table) where the SME path pays for one.
6. **A minion kill must be a judged kill.** `boss_killed` reads `combat kill` or the `killtime` line (V, scope doc N4 for the official row only). `-b` has no minion army before clvl 20 (Teeth 12, Bone Armor 1, Clay Golem 1), so it is a caster arm and answers a different question than `-c`.

**What this audit changes against the scope doc (TASK-36100):**

- It adds the cap result: the default and every Necromancer table but one obey decomp71, so the new B8 rule (TASK-40711) will report 0 on the default and 14 rows on `necromancer_poison_nova_sme` (scope doc did not know, it predates decomp71).
- It adds the lint mutation table (the scope doc does not mention the lint) and the B5 slack of 5 and 15.
- It adds the table-vs-SME numbers at the gate (section 3) so Q2 of the scope doc ("which table is the shipped default") becomes a question about 1 skeleton level, 1 mastery level and 3 Bone Armor points.
- It shows the data-name faults (chores row, golem spellings) and the missing Bone Wall/Prison use, which the scope doc's N1 to N8 do not cover.
- It does not change the scope doc's order: N1 (first earned run) still goes first. N2 to N8 stand; N5 (poison and antidotes) now has a data bug to fix with it (chores `buffs`).
- It flags that quest points for Radament and Izual sit on rows that an Andariel-gate hero cannot yet have (Act 2 and Act 4), so "clvl 18 gate" lets one fewer table level of points count than a reader of the table would assume.

## 6. Ordered fix cards

Hand-written proposals; ids to be taken by the coordinator. Nights are worker-host heavy-run nights in the 23:00 to 07:00 EST window with a hidden instance. Where TASK-40711 (buildlint8) already covers a rule, the card here is only the Necromancer fixtures.

| Card | Title | Owns | Acceptance | Nights |
|---|---|---|---|---|
| NA1 | buildlint: Necromancer fixtures and the remaining holes | `internal/buildlint/**` (after TASK-40711 merges) | the mutation table of section 1 as unit fixtures on a real Necromancer table; B8 reports the 14 rows of `necromancer_poison_nova_sme` and 0 on the default; B5 credits quest stat points only from the clvl the quest is reachable; a rule that each `main_attack` and hotkey skill has a point by its `from_clvl` or the table carries a documented allowlist entry (`_endgame90` Teeth 13 and Corpse Explosion 16, `_ce1` and the default Teeth at 5); a catalogue-default vs `gear.DefaultBuild` vs `endgameBuild` parity rule; two classes in each fixture | 0 |
| NA2 | Fix `necromancer_poison_nova_sme` for the cap | `internal/plandata/build-necromancer_poison_nova_sme.json` | replay (B8 or `tools/emu/sk71_tables.py`) reports 0; B1 to B7 stay clean; Poison Dagger and Poison Nova end at the same levels | 0 |
| NA3 | Necromancer data names | `internal/plandata/chores-defaults.json`, `internal/combat/classdata/skills.json`, `profiles.json`, `data/capabilities/capabilities.json` (names only), tests | chores summons and buffs use real skill names (`Raise Skeleton`, `Clay Golem`; `Bone Armor`); one spelling each for Blood, Iron and Fire Golem, chosen from skills.txt and tagged V; `skills.json` gets rows for Dim Vision, Terror, Confuse, Life Tap, Attract, Iron Golem, or a test proves `deriveMeta` casts them; a test over the Necromancer and one other class | 0 |
| NA4 | Necromancer default shape: owner decision, then a table | `internal/plandata/build-necromancer_summoner_*.json` (variant of the existing ones), catalogue variant, tests | a variant of the default with Raise Skeleton and Mastery 5 and 5 by clvl 17, mage 1 to 2 at Andariel, Bone Armor 3; B1 to B8 clean; chosen as default only if NA7 shows no regression, otherwise opt-in | 0 to 1 |
| NA5 | Minion and curse census proof | `internal/combat/necro.go`, `friendly.go`, `classdata/profiles.json`, tests on recorded snapshots | live read of `read.minions` in a hidden row reports Clay Golem, 4 skeletons and mages by class id; ids for the four golems and the mage confirmed from `monstats.txt` (tag V); Curse states for Iron Maiden, Decrepify, Lower Resist, Dim Vision read from `Skills.txt aurastate` into the profile; a unit test per summon on a snapshot; `capSeen` cannot be set by a census blind spot | 1 (CHEATED hero, mechanics only) |
| NA6 | Summon caps from skills.txt, not guesses | `internal/combat/classdata/profiles.json`, `internal/data` reader if missing | `max` and curve for Raise Skeleton, Raise Skeletal Mage, Revive come from the skills.txt `calc` columns at the skill level (V), with `wishFor` kept as the check; a test on two skill levels per summon and one other class that has a cap | 0 |
| NA7 | First earned Necromancer rows: run `-b` and `-c` | `docs/probes/necro-earned-first-<date>.md` | per run: clvl reached, last quest record, deaths, potions, kill y/n, label, `writes after start: 0` (this is the scope doc's N1; listed here so the order is in one place) | 1 |
| NA8 | Poison and antidote kit for the earned run | `data/` kit rows, `chores-defaults.json`, tests on Necromancer and Sorceress | an earned run log shows antidotes bought and drunk, no poison death in 6 seeds (scope doc N5) | 1 |
| NA9 | Bone Wall and Bone Prison decision | design note only, `docs/research/` | whether the bot casts them (corpse-free wall, S SME) or the tables drop the points; the owner decides | 0 |

Order: NA1, NA2, NA3, NA6 are offline and independent. NA7 first among the live cards, with NA5 one night after it (the census and states are what N1 will first show). NA4 needs an owner choice and then NA7's numbers. NA8 follows NA7. NA9 is last. Nothing here moves the Normal Act 1 gate before NA7 measures.

## 7. Open questions

- Which table ships as the Necromancer default: `necromancer_summoner_normal30` as it is, or a variant nearer the class SME's path (NA4)? The SME path holds 1 skeleton level and 1 mastery level more at the gate and 3 Bone Armor points; the default holds 3 mages more (section 3).
- Does a Radament or Izual point exist in the earned run at the Andariel fight? No (Act 2, Act 4); so the gate hero holds 17 points, not 18.
- Is the Skeletal Mage one monster class (364) or four elemental variants in 1.14d, and which census ids do the Blood, Iron and Fire Golem have? U (`minionKind` comment is V for 363 and 289 only).
- Is Corpse Explosion Physical, Fire or a mix in 1.14d (`classOptions` lists both)? U.
- Do `Dim Vision`, `Terror`, `Confuse`, `Life Tap`, `Attract` cast through `deriveMeta` on the d2d backend? U.

## Reproduce

```
# temporary test in internal/buildlint (not committed), per package at nice 19:
nice -n 19 go test ./internal/buildlint -run TestMutNecro -v -count=1 -p 1
go run ./cmd/buildlint --class necromancer              # 0 violations (baseline)
python3 tools/emu/sk71_tables.py .                       # decomp71 table scan: necromancer 1 of 12 tables (poison_nova_sme)
# replay: python3 reading internal/plandata/build-*necro*.json with reqLevel from data/capabilities/capabilities.json
python3 -I tools/backlog/check.py                        # card shape
```
