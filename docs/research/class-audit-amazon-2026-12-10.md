# Amazon class audit: build lint mutation test, plan data, skill fidelity, gaps to an earned Andariel kill

> status: current (card amazonaudit, 2026-12-10). Docs only; no Go change, no game. Read-only inputs: the build lint of branch `agent/buildlint` (queued #2730, not on main yet), the plan tables, the combat profiles, the d2d fork checkout, the older Amazon probes.

Tags: **V** read or ran by this card (file, test or command named), **S** secondary (an older doc of ours or a public guide quoted by one, named), **U** unverified or from memory. Target: classic 1.14d, not D2R. Mutation runs were done in a scratch copy of the lint branch (a temporary test, not committed anywhere); the commands are in section 1.

## Summary

1. **The lint's "0 violations" for the Amazon is real for B1 to B4, B6 and B7 and wrong for B5.** Mutation tests flag every injected B1/B2/B3/B4/B6/B7 fault, but B5 lets a clvl-2 Amazon spend up to 20 stat points (limit is 5 per level plus ALL stat quests times 3 difficulties from the first row; V section 1). It also cannot see: a main attack or hotkey skill that is never bought, a default that disagrees between the catalogue and the Go maps, wasted points, quest-point timing, and the per-level skill cap.
2. **Three places name the Amazon default, and nothing ties them** (V section 2): the catalogue (`amazon_bow` class default, variant `amazon_bow_normal30` then `amazon_multishot_endgame90` from clvl 30), `gear.DefaultBuild` (Go switch, `amazon_bow_normal30`) and the `endgameBuild` map (Go, `amazon_multishot_endgame90`). They agree today; B6 only checks the catalogue.
3. **Skill fidelity is good where it matters for the default bow path** (all 22 attack and buff skills have a `skills.json` row, d2d models every Amazon skill id by data; V). The weak spots are the immunity workaround table (no Magic Arrow, no Fire Arrow, no Cold Arrow, no Lightning Bolt), the Sorceress-bound `attackOrder`/`buffOrder`/`Layout` functions (dead code, V), and the `multishot` table's opening (no Vitality until clvl 8, four of the first five points on non-damage skills; U that a veteran would do this).
4. **The earned-run gap is mostly supply, not skill**: the last measured cells (8 seeds, CHEATED setup) killed Andariel 2 of 8 at clvl 18 and 3 of 8 at clvl 22, and every kill was a run that kept its quiver; the quiver was lost in 6 of 24 runs and never re-bought because the hero was poor (S `docs/probes/amazon-andariel-2026-12-06.md`). The supply planner still lists `ammo` as a future line (V `internal/supply/priority.go:14`). No Amazon row exists in `actgates.json` (V), so the board applies the melee 15/14 gate.

## 1. Build lint mutation test for the Amazon (V)

Method: scratch copy of the `agent/buildlint` worktree (tip `5a7f08b20`), a temporary test that loads the real tables (`LoadTables`, `LoadBuilds`, `LoadCatalog`), clones a real Amazon table (`amazon_multishot_endgame90`, `amazon_javelin_normal30`, `amazon_bow_normal30`), injects one fault and calls `LintBuild`/`LintAll`. Run: `go test ./internal/buildlint -run 'TestMut|TestStatSlack|TestCap' -v`. Baseline (no mutation): 0 violations on all three tables.

| Rule | Injected fault | Result |
|---|---|---|
| B1 | 2 level points in the clvl-2 row; extra point in the clvl-30 row; 3 extra Den of Evil points | flagged (`level-points`, `quest:den_of_evil`) |
| B2 | Valkyrie bought at clvl 10; Strafe at clvl 20 (needs 24) | flagged, plus the B3 chain |
| B3 | Guided Arrow without Cold Arrow; Valkyrie without Evade | flagged (`Guided Arrow<-Cold Arrow`, `Valkyrie<-Evade`) |
| B4 | Fire Ball (Sorceress), Zeal (Paladin), a typo `Multishot`, a zero-point entry, 26 points in one skill | flagged (`/class`, `/unknown`, `/points`, `/max`) |
| B5 | 6 stat points in the clvl-2 row | **NOT flagged** |
| B5 | a negative stat entry | flagged |
| B6 | Amazon removed from the catalogue defaults; default table missing | flagged |
| B7 | hotkey or main attack that is a Sorceress skill or a typo; catalogue table that does not exist | flagged |

**B5 miss, measured** (`TestStatSlack`): in `lint.go` the limit is `5*(clvl-1) + statQuest*diffs`, where `statQuest` sums every quest's stat reward (Lam Esen, 5) and `diffs` is 3 for a table that reaches past clvl 30. The quest allowance is therefore available from the first row. Stat points at clvl 2: 6, 10, 15 and 20 pass; only 25 and above are flagged. For a table that ends at clvl 30 (`diffs` 1) the slack is 5. The comment in the source says "5 per level plus the stat quest rewards", which is correct only if the quest is credited at the level it can be done.

**Gaps the lint does not see** (all V by mutation or by script, none fires):

| Gap | Evidence | Real instance in the Amazon tables |
|---|---|---|
| Hotkey or main-attack skill never bought, or bought later than its `from_clvl` | javelin table with every Lightning Bolt point removed: 0 violations | `amazon_multishot_endgame90`: hotkey Guided Arrow `from_clvl` 18, first point at clvl 21; Dopplezon F8 from 24, first point at 25. Harmless (the fighter skips unknown skills) but the data lies |
| Catalogue default vs Go maps | default switched to `amazon_javelin` in the catalogue: 0 violations, `gear.DefaultBuild` still says bow | none today, so the drift is possible and silent |
| Skill-point waste or stranded points | all skill entries removed from the endgame table: 0 violations | none seen |
| Quest-point timing | an Izual point at clvl 5 is flagged only because the total exceeds the pay; a single point inside the total at a level before the quest exists is not | Izual points at clvl 26, 56, 82 and Den at 8, 38, 68 are U timing (card text of the table says so) |
| Per-level skill cap (clvl minus required level plus 1) | `TestCap`: `amazon_javelin_normal30` puts 5 points into Poison Javelin at clvl 6; `amazon_multishot_endgame90` has Multiple Shot level 4 at clvl 8 | U whether the game enforces this cap. The SoloLeveling card notes say the planner respects it; the leveler code does not mention it (V grep of `internal/leveler`). Decide with a live drill or drop the claim |
| Stat requirement of the kit | bow table with Str and Dex rows zeroed: 0 violations | the plan rows carry no kit (the lint header says so) |
| Respec target | `LintBuild` alone does not check it; `LintAll` does | none |

## 2. Plan data and the default build

Rows of the Amazon plan tables (V, `internal/plandata`):

| Table | Role | Class default? | Notes |
|---|---|---|---|
| `amazon_bow_normal30` | catalogue `amazon_bow` default variant, `gear.DefaultBuild("amazon")`, ammo path `bow`, combat profile default | yes (what a fresh Amazon runs) | clvl 2..30; Magic Arrow 1, Fire Arrow to 11, Multiple Shot 1 at 7, Exploding Arrow from 12 (19 points by 30); Vitality except Str/Dex at 12 and 13 (Hunter's Bow needs 28 Dex, V per the table tags) |
| `amazon_multishot_endgame90` | `endgameBuild["amazon"]` (selector `endgame`), catalogue variant from clvl 30; combat `multishot`, ammo `bow` | endgame default | clvl 2..90, see sanity below |
| `amazon_javelin_normal30` | catalogue `amazon_javelin`, non-default; combat `javelin`, ammo `javelin` | no | Poison Javelin from clvl 6, Lightning Bolt from 14; Str/Dex 12 to 16 |
| `sololeveling_amazon_{start,leveling,javazon,witchyzon}` | catalogue group `community`, opt-in, `unproven` | never | transcribed from a public bot (GPL, rewritten as data); `javazon` selects the `lightningfury` combat profile, the only table that does |

How the default is chosen (V): `leveler.SelectBuild` calls `DefaultBuildName`, which checks the Go map `defaultBuild` (no Amazon entry) and then `gear.DefaultBuild`, a Go `switch` on the class code returning `amazon_bow_normal30`. The `endgame` alias resolves through the Go map `endgameBuild`. The catalogue (`ClassDefault`, `DefaultForClass`) serves the UI and `cmd/d2bot/autoallocwire.go`. This is a "builds are data" breach in the sense of AGENTS.md (a Go switch decides which build a class gets); it is consistent today (V by reading all three).

Sanity against a veteran build (S: the repo's own research of Maxroll and Arreat; no new fetch this card; the d2-sme agent was not run):

- `amazon_bow_normal30`: Fire Arrow early, then Exploding Arrow, Vitality, minimal Dex: matches the Maxroll leveling line our guide research recorded (S `docs/research/guides-amazon-assassin-2026-11-30.md`). Reasonable for a Normal run to Andariel. U: no Energy and low Dex means mana and attack rating stay thin (the two guides it follows also have none, per the table tags).
- `amazon_multishot_endgame90`: end state (Multiple Shot 20, Guided Arrow, Pierce, Critical Strike, Penetrate, one point each in Dodge, Avoid, Evade, Decoy, Valkyrie) is the Multishot Amazon direction (S Maxroll via the table tags). Prerequisite chain is correct (lint B2/B3 clean, and cross-checked against the capability table in section 3). Skill order by level is questionable in its first 15 levels (U, needs an SME read): clvl 2 Magic Arrow, 3 Critical Strike, 4 Inner Sight, 5 Critical Strike, then Multiple Shot from 6; stats Str 5, 5, then Dex 5 x4 before the first Vitality at clvl 8. That is four of the first five points on passives and a buff, and no Vitality for the first seven levels. The Normal bow table opens with Fire Arrow and Vitality instead. If `--build endgame` is the owner's "same default per class", this opening should be reviewed before an earned run.
- `amazon_javelin_normal30`: sensible shape (Poison Javelin, then Lightning Bolt, Vitality). Lightning-immune monsters appear from Nightmare (U), not a Normal problem. No Power Strike or Charged Strike, the usual javazon melee-javelin options; the profile has no entry for them either.
- The class default and the catalogue's "classDefault" agree: bow Normal table, then multishot at clvl 30. A mid-game table switch is declared unsupported in `leveler/build.go` (V comment on `endgameBuild`), so how an Amazon that started on the 30-level table continues past clvl 30 is not explained in code I read (U; the plan data stops at 30, and the catalogue variant says `fromLevel: 30`).

`leveler.ParseBuild` still defaults an empty class to `"sorceress"` (V `build.go:144`). `LoadBuild` rejects a table without `class` and `combat` first, so the shipped tables cannot reach it; a direct `ParseBuild` caller can. AGENTS.md forbids that silent fallback.

## 3. Skill fidelity, per skill

Columns: **cap** = capability table `data/capabilities/capabilities.json` (reqLevel and prerequisites; the rows say "S: game knowledge, no skills.txt on the build box", so these are not V); **combat** = `internal/combat/classdata` (`skills.json` row, profile use); **plan** = used by a plan table; **d2d** = the fork checkout under `components/` (grep of the skill, or its engine function; S, not re-run: the d2d-vs-game.exe differential of docs/research/skamazon-trace.md V run is the evidence for calc cells, 0 of 27,800 differ). All 30 Amazon skills are modelled in d2d by Skills.txt data (the trace's Q1 table lists every start/do function); the table below only flags what is special.

| Skill | cap | combat (`skills.json` / profile) | plan | d2d and notes |
|---|---|---|---|---|
| Magic Arrow | req 1 | bolt, 25; first/last in every bow ladder | bow, multishot | fire-and-forget conversion row unread in the trace (U, D5) |
| Fire Arrow | 1 | bolt, 25 | bow (12 points) | modelled |
| Cold Arrow | 6 | bolt, 25; not in any profile | multishot (1 point, prerequisite only) | modelled |
| Multiple Shot | 6, Magic Arrow | bolt, 25; `multishot` main attack from 6; `amazon` default band from 18 | all three bow tables | fan (`kMissileFan`, FUN_005db410) modelled; ammo cost per arrow U |
| Exploding Arrow | 12, Fire Arrow + Multiple Shot | bolt; default band from 12 | bow (main attack 12 to 30) | modelled |
| Ice Arrow, Immolation Arrow, Freezing Arrow | 18 / 24 / 30 | Ice yes; **Immolation and Freezing have no `skills.json` row** (V) | none | modelled in d2d; no plan buys them |
| Guided Arrow | 18, Cold Arrow + Multiple Shot | bolt; layout F7, in no ladder | multishot (about 14 points) | modelled; **bought but never cast by the profile** (not in any `attack` list, V) |
| Strafe | 24, Guided Arrow | bolt, `hold`; `multishot` band at clvl 22 requiring Strafe, a `presses` slice | none buys it (plan note: D2R unique) | held-skill timing U (S D3 in skamazon-trace). The Strafe band is dead data |
| Jab | 1 | melee, left hand | none | `SkillUsable` drops it with a bow (weapon type from skills.txt itypea, V `gear.SkillUsable`) |
| Power Strike, Charged Strike, Impale, Fend, Lightning Strike | 6 / 12 or 18 / 12 / 24 / 30 | melee rows exist; no profile uses them (`lightningfury` has Jab) | none (sololeveling `leveling` uses Power Strike) | modelled; the javelin melee line is not an Amazon option in the bot |
| Poison Javelin | 6 | bolt, 20; javelin ladder from clvl 6 | javelin | modelled |
| Lightning Bolt | 12, Poison Javelin | bolt, 20; javelin ladder from 14 | javelin | modelled |
| Plague Javelin | 18, Lightning Bolt | bolt, 20; only in the immunity table | none | modelled |
| Lightning Fury | 30, Plague Javelin | bolt; `lightningfury` profile with a 10 s recast (S Kolbot idea) | sololeveling javazon only | no default table reaches it; the whole profile is U |
| Inner Sight | 1 | buff; marks block in `lightningfury` only | multishot (1 point, prerequisite) | state aura modelled; never cast in default/multishot |
| Slow Missiles | 12, Inner Sight | buff; marks block in `lightningfury` only | multishot (1 point) | d2d: the Slow Missiles stat slows CanSlow missiles; never cast in default/multishot |
| Decoy (Dopplezon) | 24, Slow Missiles | summon; `lightningfury` minion group only | multishot (1 point) | d2d: Decoy summon function; not used in play |
| Valkyrie | 30, Decoy + Evade | summon; buff row in every Amazon profile | multishot from clvl 30 | d2d summons and pets modelled; recast rule U (smoke finding 9: timer only; not re-checked) |
| Critical Strike, Dodge, Avoid, Evade, Penetrate, Pierce | 1 / 6 / 12 / 24 / 18 / 30 | passives need no rows | multishot only | Dodge/Avoid/Evade used in the hit roll (`combat.cpp` lines 1205 to 1208, V read); deadly/critical stats read; **Pierce charges now implemented** (`rules::pierce_charges`, FUN_0059f940 test), which supersedes the "Pierce does nothing" finding of the 2026-11-02 trace; Penetrate's attack-rating effect not found by name (U) |

What is **not** modelled or wrong, each V by file:

1. **Immunity workaround table** `internal/combat/rules.go` `classOptions[d2.Amazon]`: Physical lists Multiple Shot, Strafe, Fend (physical hitters); Lightning lists Lightning Fury and Charged Strike; Fire only Exploding Arrow; Cold only Freezing Arrow; Poison the javelins. Missing: Magic Arrow (the free skill every bow table buys, the usual answer to physical immunes), Fire Arrow, Cold Arrow, Lightning Bolt, Ice and Guided Arrow. With a Normal bow Amazon against a fire-immune pack the workaround proposes nothing she owns. (The same table gives the Paladin "Charged Strike", which is an Amazon skill; a Paladin-owned fix.)
2. **Sorceress-bound helpers** `internal/combat/skills.go:126-135`: `attackOrder`, `buffOrder`, `Layout` call `ProfileFor(d2.Sorceress, b)`. No caller outside their definitions (V grep), so inert, but they are exactly the pattern AGENTS.md forbids and a future caller would get the wrong class silently.
3. **Default profile has `Jab` and `Attack` as last entries for a bow table**. `Jab` is dropped by the weapon check; `Attack` with a bow is the bare-bow swing. The Andariel probe logged 4,000 to 5,000 "no bound attack skill, swinging the basic attack" lines in the runs that lost the quiver (S).
4. **Guided Arrow, Valkyrie, Decoy** are bought by the multishot table and not used the way the table implies (Guided Arrow never selected, Decoy/Inner Sight/Slow Missiles only in the unselected `lightningfury` profile). Their points are prerequisite spend; not a bug, but nothing proves the endgame table out.
5. **`classdata/skills.json`** has no row for Immolation Arrow or Freezing Arrow; harmless until a table buys them.

Unmodelled items and ammo (V):

- Ammo is modelled: `gear/ammo.go` (arrows 350 stack, bolts 250, low line at a fifth, javelins at a third), `town/ammo.go` (`AmmoPlan`, `buyAmmo`, bow trip at 150 gold, bow and quiver worn after purchase), `combat/gearcheck.go` (`WeaponProblem`, `AmmoLow`, `SkillUsable` against the weapon type, `gearFilter` promotes the build's main attack), `plandata/chores_defaults.go` (`ChoreAmmo` for the bow Amazon only, `ammo_below_pct` 20), `combat` refuses to attack with a launcher it has no ammo for. The old smoke findings 1 to 3, 5 and 12 (docs/classes/smoke-amazon.md, 2026-10-28) are therefore stale and fixed in code; findings 7 to 11 are not all re-checked (S).
- Other classes never run the ammo chore (`AmmoPlan` returns nil for any class but the Amazon, V), so a stray bow cannot drain a Sorceress.
- Unknown item or skill: `gear.WeaponProblem` returns no problem for an unknown base ("do not refuse on a table gap", V `gear.go:285`), `SkillUsable` returns usable for a skill with no `itypea` row (V). That is a fail-open, not a Sorceress fallback; acceptable but means a typo in a table cannot stop an attack.
- Class-literal check (V grep of `internal/combat`, `leveler`, `town`, `loot`, `resource`, `supply`, `gear`): the Sorceress appears as data keys (prefs, swing data, potion factors, `freshBuild`), in the dead helpers of item 2, in `town/panel/panel.go:76` (a case, with an Amazon case of its own), and in `leveler.ParseBuild` (default class on an empty file). `PrefsFor` logs an unknown class and scores by damage only (V `prefs.go:50-56`): visible, not silent. `swingData` has no Amazon row (V `resource/swing.go`, Sorceress and Paladin only): scenario use only.

Town trips: buying arrows is in the chore (`ammo` step, order identify, equip, sell, ammo, belt, repair; V `town/chores.go:495`); the ammo trigger is `ammo_below_pct` 20 (V `chores-defaults.json`). The supply budget (`internal/supply`) lists `ammo` as a **future** line (V `priority.go:14`), so ammo spend is not ranked against potions and repair; this is the mechanism behind "hero too poor to re-buy" in the Andariel probe.

## 4. What an honest earned Amazon run to the Andariel kill needs

Evidence in hand: three CHEATED cells (fixed kit, potions, a Rogue; S): 2/8, 3/8, A/A 0/8. They show direction only (labels-and-claims). No earned Amazon run exists (V: no `fresh-andariel` row for the Amazon in `data/`). Gate row missing: the board maps `amazon` to the melee family (`data/questboard/families.json`, V), so the Amazon is held to the Paladin-melee 15/14 until a row exists, while the measured bow cells reached clvl 22 and killed 3 of 8.

Gaps, ranked (impact on a kill first):

| Rank | Gap | Evidence |
|---|---|---|
| 1 | Quiver not protected: lost in 6 of 24 runs, never re-bought when poor (gold floor 300 in the trip budget), then 4,000+ basic-attack lines | S probe section 5; V supply `ammo` is a future line |
| 2 | No Amazon gate row; board uses melee 15/14 | V `actgates.json`, `families.json` |
| 3 | Potion shape of the Barbarian: 30 to 34 potions per run, lowest life 13 to 28 percent; belt cells ran 2 health 2 mana columns | S probe section 5, 7 |
| 4 | Immunity workaround omits the skills she owns | V section 3 item 1 |
| 5 | Multishot table opening (U) and lint blind spots (B5, hotkey ownership, default parity) | sections 1 and 2 |
| 6 | Javelin path unproven: no javelin cell, thrown-stack recovery from the floor untested (S chores note "javelins are picked up from the floor", the smoke doc lists it not verified) | S smoke-amazon, probe section 7 |
| 7 | Merc: Act 1 Rogue free claim modelled (V `docs/merc.md` item 1); Cold Arrow row picker and revive were U in the smoke run | S |

Ordered cards (new, hand-written proposals; ids to be taken by the coordinator; all docs-and-data or Go packages named; nights = worker-host heavy-run nights, 23:00 to 07:00 EST window, hidden instances):

| Card | Title | Owns | Acceptance | Nights |
|---|---|---|---|---|
| AM1 | buildlint: close the B5 slack and add hotkey/main-attack ownership and default parity | `internal/buildlint/**`, `internal/buildlint/allowlist.json` (after #2730 merges) | stat quest points credited only from the clvl the quest is reachable, or at most 5 per table; a rule that every `main_attack`/hotkey skill has a point by its `from_clvl` (two Amazon violations become the allowlist entries or table fixes); a rule that `gear.DefaultBuild`, `defaultBuild`, `endgameBuild` and the catalogue default agree per class; mutation tests above kept as unit fixtures on a real table | 0 |
| AM2 | Amazon gate row and board family | `internal/plandata/actgates.json`, `data/questboard/families.json` | provisional Amazon row labelled U (clvl 26 as proposed in the probe) and a ranged family; replaced only by an earned measurement | 0 |
| AM3 | Ammo in the supply plan and quiver re-buy when poor | `internal/supply/**`, `internal/town/ammo.go`, tests | `ammo` leaves `futureLines`; a quiver below the low line outranks potion top-up above a stated floor; test with two builds (bow Amazon, javelin Amazon) and a non-Amazon proving it never fires | 1 (8 seeds per cell re-run of the probe cells at clvl 22) |
| AM4 | Immunity workaround for the Amazon skills she owns; remove the Sorceress-bound helpers | `internal/combat/rules.go`, `internal/combat/skills.go` | `classOptions[Amazon]` lists Magic Arrow, Fire Arrow, Cold Arrow, Lightning Bolt first by damage type; unit test: fire-immune pack gives a skill the Normal bow table has bought; dead helpers deleted or made class-aware | 0 |
| AM5 | SME review and fix of the multishot opening; per-level skill cap decision | `internal/plandata/build-amazon_multishot_endgame90.json`, its tests | d2-sme review recorded; if the first 15 rows change, only rows not yet owned by running characters; B2/B3 stay clean; the skill-cap question answered by one live drill or removed from the SoloLeveling notes | 1 |
| AM6 | Earned bow Amazon Andariel row (fresh character, zero setup writes, `writes after start: 0`, Unverified/Verified/Earned label per `docs/process/run-labels.md`) | `data/scenarios/**` row for the Amazon, results doc | N registered seeds, Normal, bow table, kill rate with a Clopper-Pearson interval and the quiver and potion tallies; the AM2 row replaced by the measurement | 3 |
| AM7 | Javelin Amazon drill: throw, pick up, restock, Lightning Bolt ladder | `internal/combat/classdata/profiles.json` (javelin), `internal/town/ammo.go` tests, drill result doc | thrown-stack recovery from the floor proven or the restock rule made the only path; 4 seeds clvl 14 to 22 | 2 |

Order: AM1 and AM2 and AM4 are offline and independent; AM3 before AM6; AM5 before AM6 only if `--build endgame` is the run's build (the bow Normal table is the default and is not blocked by it); AM7 last.

## 5. Open questions

- Is `endgame` meant to be the fresh-Amazon table from clvl 2 (then AM5 is blocking) or only a continuation after clvl 30 (then the 30-to-31 table handover needs a stated rule)?
- Does 1.14d cap a skill's hard points by `clvl - reqLevel + 1`? (U; one drill settles it, section 1.)
- Penetrate and Critical Strike effect in d2d: found by stat, not by a differential run (U).

## Reproduce

```
# scratch copy of the lint branch, then (temporary test file, not committed):
go test ./internal/buildlint -run 'TestMut|TestStatSlack|TestCap' -v -count=1
python3 -I tools/backlog/check.py   # card shape
```
