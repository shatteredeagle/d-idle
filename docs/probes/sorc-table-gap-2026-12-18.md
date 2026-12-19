# Sorceress profile names the default table never buys (card sorctablegap, 2026-12-18)

> status: analysis only, docs only, no Go, no game, no test run. Nothing here is verified live. Tags: V verified live (none used), S source read (file:line named), U unverified. A claim with no read is U. Target: classic 1.14d via our offline tables; no D2R facts used.

## What the test says (S)

- `TestDefaultTableBuysWhatItsProfileNames` loads `leveler.SelectBuild(class, 1, nil)` for each class, takes the profile of that table's `combat` line and lists the skills of its bands and buff groups that the table never buys up to clvl 30 (`internal/combat/barbshouts_test.go:41-77`, gap list `:16-19`). S.
- A fresh Sorceress gets `sorceress_normal30_atk` (`internal/leveler/build.go:297-299,310,337-339`), `combat: fire` (`internal/plandata/build-sorceress_normal30_atk.json:4`), so the profile checked is sorceress/fire (`internal/combat/classdata/profiles.json:210-270`, `"build": "fire"` at `:216`). S.
- The gap note in `internal/combat/tablecover_test.go:15` says "cold default spends no point on it". That reason is stale: the default has been the fire table since 2026-12-04 (`build.go:297`), and the cold table (`build-sorceress_normal30.json`, 16 Charged Bolt rows) does buy Charged Bolt. S (row counts read with a script over `internal/plandata/build-*.json`).

## How an unbought skill behaves (S)

- A skill the hero does not own is inert, not an error. `KnownSkills` keeps only skills in `p.Skills` with effective level >= 1 (`internal/combat/skills.go:144-163`); the buff pass skips a name that is not in `known` (`internal/combat/fighter.go:904-909`); the attack list is intersected with the same known set. The profile row costs nothing at run time until the hero owns the skill.
- Effective level includes item bonuses (`p.Effective`, `skills.go:151`), so a +skills item or a charge-less staff bonus could make a name live without a table point. Whether charged-item skills (stat 204) appear in `p.Skills` is U; no read.

## Where the three names sit (S)

Six Sorceress profile rows exist (`profiles.json:4,82,149,210,2669,2758`; builds blizzard, cold, lightning, fire, meteor, nova).

| Skill | Profile rows that name it | Tables that buy it |
|---|---|---|
| Charged Bolt | blizzard `:40,46,63`; cold `:101,107,130`; lightning `:171,191` (first in band); fire `:233,239,256` (last in both bands); meteor `:2704-2718,2743`; nova `:2781,2788,2811` | normal30 / _vit / _str (16 rows each, cold), fallback-lightning v1-v3 and primary-blizzard (20 rows), sololeveling_sorceress_start (4 rows, lightning). NOT atk, fire_normal30, leveling_vitfirst, or any other sololeveling_* table (0 rows) |
| Shiver Armor, Chilling Armor | the single armor group of every Sorceress profile: `:55-56,119-120,180-181,246-247,2725-26,2797-98`, each after Frozen Armor | no Sorceress table, none of the 17 |

Frozen Armor is bought at clvl 25 in atk (`build-sorceress_normal30_atk.json`, row 25), 12 in the cold tables, 3-5 in most others. S.

## 1. Charged Bolt

- Learned another way? No evidence. Skills.txt level 1, no prerequisite (`docs/research/skill-req-check.md:34`), and `unlocks-sorceress.json:4` lists it under `mustFree`, which means "never locked", not "granted". The Den, Radament and Izual rewards are skill points, not skills. Starter skill: no source in the repo says so; `docs/research/class-early-game.md:44` says "free" in the unlock-schedule sense. The brief's "starter skill" idea is U and, from the repo's own tables, wrong: every table that fights with it spends 4 to 20 points on it.
- Dead or live? Live, in a narrow way. For the default atk/fire hero the row is the last entry of both fire bands (`profiles.json:233,239`) and is skipped because Charged Bolt is unowned. It becomes reachable for any hero that owns it but fights on the fire profile: (a) an existing hero on the legacy table (`SelectBuild` keeps the old table when an owned skill, Charged Bolt named in the comment, is not in the new table: `build.go:327-329,360-362`), and (b) the sololeveling_*leveling* rows, whose `combat` is fire (`build-sololeveling_sorceress_leveling.json`) while the allocator spent normal30 points on Charged Bolt (`docs/research/sorc-firebolt-vs-chargedbolt-2026-12-17.md:11-12`, V there, not re-checked here). Counts there: Fire Bolt 49,585 vs Charged Bolt 23 attack events.
- Role of the row for the default hero: it is the lightning fallback when the fire elements are blocked (`tg.Immune(sp.Elem)` removes a band skill, `internal/combat/resource.go:50-53`). Without it a fire-immune target falls to the Static Field fallback slot (`profiles.json` slot "onlyWhenBlocked"), then melee. How often a fire-immune target is met before clvl 30 Normal is U; no count.
- Charged Bolt share in the GK runs: the only figure in the repo I found is "85% of the kills" and 4163 of 4866 kills after line 250000 in GK-6150 (`docs/probes/sorceress-deaths-2026-12-18.md:9,116`, S). The "62-84%" figure from the brief was not found; U. These runs used `sololeveling_sorceress_start` on the lightning profile, which buys Charged Bolt, so they say nothing about the default fire table.
- keepPrimary: `economy.keepPrimary` (`classdata.go:103-113`, `resource.go:49-57`) is set only on the blizzard (`profiles.json:11`, below clvl 26) and lightning (`:157`) profiles; neither fire nor cold carries it. So the sorcattack fix does not touch the default hero. S.
- If the row is dropped from fire only: no behaviour change for the default hero (never owned). Existing legacy heroes and the sololeveling leveling rows lose their lightning fallback and cast Fire Bolt only; effect on earned runs is U and likely zero for fresh runs.
- If the table buys one point: Charged Bolt costs 3 mana at level 1 (24/8, `sorc-firebolt-vs-chargedbolt:29`, S). One point from clvl 2-5 competes with Fire Bolt, which the atk plan wants at 11 points by clvl 11 (`build-sorceress_normal30_atk.json` rows 2-11) and carries Fire Ball synergy; a point in Charged Bolt costs about 14 percent of Fire Ball damage per Fire Bolt level lost (note in the atk table, V skills.txt there). Benefit is a lightning option against fire-immune packs, Andariel Normal is -50 fire so not needed there (same note).

Verdict Charged Bolt: KEEP the row, with a corrected gap note. It is the intended fallback on the fire profile and is inert for the default hero; deleting it changes only legacy and mismatched heroes, for the worse. The knownTableGaps entry should be reworded, not removed (the test still requires the entry while the table never buys it). Risk of keeping: none beyond the test noise.

## 2 and 3. Chilling Armor and Shiver Armor

- Learned another way? No. Shiver Armor needs Frozen Armor and level 12, Chilling Armor level 24 (`internal/leveler/aheadhold_test.go:10-12`, level gates S). No quest or starter source in the repo.
- Dead code. No Sorceress table buys either (script over all 17 Sorceress tables read, 0 rows), so in every shipped build they are inert: Frozen Armor, listed first, is the only one the hero can own, and `buffPass` casts the first known entry of a group that is due (`fighter.go:904-909,934`; the loop `break`s a group once its first known skill is not due; the `if !due { break }` is at `:934-936`).
- Game rule: one armor at a time. Shiver, Frozen, Chilling are in state group 1 and a recast removes the others (`docs/research/sk-armor-trace.md:11`, V read of game.exe there); d2d lets them stack (`:11,68`, S there). A hero holding two would flap or double-spend mana in d2d, so a table that bought both would need the group to stay "first known wins". That is how the group is written today.
- Cost against Frozen Armor: mana 7 / 11 / 17 for Frozen / Shiver / Chilling (`sk-armor-trace.md:26`, D there). Armor percent 30+5(L-1) / 45+6(L-1) / 45+5(L-1) (`:23`), which is near zero for a Sorceress without body armor (the atk table note says so). Shiver adds melee cold retaliation, Chilling a return bolt (`:56-58`); neither is modelled by the bot (no cast-time value; only states are read for the log, `castlog.go:142`, `necro.go:39-40`).
- What dropping the two names changes: nothing at run time. `classDB.names` (`classdata.go:424-428`) and `profileUses`/`playable.go:45` would lose two names; both are used for lookups only. `castlog.go` and `buffStates` still name the states, so the cast log would still read an armor state if a hero ever gets one by item or hand-spending. Risk: a user who respecs by hand to Shiver Armor on a build with these rows would have it cast; without rows it would never cast. That is the only behaviour lost.
- What buying changes: one point (Shiver, clvl 12 earliest, needs Frozen Armor first) delivers 45 percent armor on a hero with no body armor, i.e. a handful of defense, for the point a Fire Ball or Static Field level would take; and it replaces Frozen in game.exe but not in d2d. Expected effect on earned runs: negative or zero; no data.

Verdict Shiver Armor and Chilling Armor: DROP the rows from all six buff groups, in profile data (`internal/combat/classdata/profiles.json`), then delete both from `knownTableGaps` and `tableGapNotes`. They never ran and the table decision (Frozen Armor only, atk table row 25) is deliberate.

## Two builds checked

- Default Sorceress (atk, fire profile): Charged Bolt unbought, row inert; armors inert. `build-sorceress_normal30_atk.json` rows 2-30.
- Other build table (cold, `build-sorceress_normal30.json` and its _str/_vit twins, cold profile `profiles.json:82-148`): Charged Bolt IS bought (16 rows) so that row is live and not a gap; Shiver and Chilling are still never bought. The same drop verdict holds. (sololeveling_sorceress_start, lightning profile, likewise buys Charged Bolt 4 rows.) The profile-name test covers only the default table per class, so the other tables are not checked by it; this doc's counts come from a one-off script (U for re-runs).

## Proposed follow-up card text (not created)

Title: `sorctable2: drop Shiver Armor and Chilling Armor from the Sorceress buff groups; reword the Charged Bolt gap note`
- owns: `internal/combat/classdata/profiles.json`, `internal/combat/barbshouts_test.go`, `internal/combat/tablecover_test.go`.
- Do: remove the two names from the six `buffs` groups (`profiles.json:55-56,119-120,180-181,246-247,2725-26,2797-98`); change `knownTableGaps["sorceress"]` to `{"Charged Bolt"}`, delete the two `tableGapNotes` keys and rewrite the Charged Bolt reason to: fire-profile fallback, inert for the default hero, kept on purpose (S). Check `buffrecast_test.go`, `castlog_test.go`, `class_test.go`, `classapply_test.go` for tests that expect a three-name group (they name these skills; not read here, U).
- Gates: `go vet` and `go test -p 1 ./internal/combat`. Two-build rule: assert on the fire and the cold profile that the buff group is `[Frozen Armor]`.
- Result line: merged, not verified live; no play change (inert names).
- Not recommended: buying either armor, or a Charged Bolt point in the atk table; either needs an earned-run comparison that the Freeze does not block but nothing here justifies.
- Open question for the owner: is Charged Bolt wanted as a fire-immune fallback in the atk table (one point at the Den, costing one Fire Bolt level)? Data only (`plandata`), size U.
