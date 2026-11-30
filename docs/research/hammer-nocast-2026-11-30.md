# Why the Paladin clone never cast Blessed Hammer, 2026-11-30 (card hammernocast)

Author: Claude (agent hammernocast). > status: current. Diagnosis of the open question in `docs/probes/paladin-tomefix-rerun-2026-11-30.md` (branch agent/paladintomefix, not yet on main). Tags: V = read in the run's bot logs or the hero save on the worker host, or in the repo files named; S = read in another doc; U = unverified or inferred.

## Verdict

Not a bug in the combat profile, the capability table or a block: **a plan-order effect**. The hero never LEARNED Blessed Hammer, so there was nothing to cast. The clone's played skill points sit in the wrong skills for the plan table that drives it, and the table refills its old gaps (Holy Fire, Charge, Holy Bolt) before it reaches the Blessed Hammer row. At one point per level, Hammer is about clvl 27 to 28, not 21 (U arithmetic, section 3).

## 1. What the logs show (V)

Run `loadout.paladin-example-clone`, seeds 11 to 13, bot logs under the Proving Ground dir the rerun doc names (`out1/*.bot.log`).
- Every seed: `class-aware start ... levelerBuild=paladin-normal30-v2` (the plan table is `internal/plandata/build-paladin-normal30-v2.json`).
- The only skill points spent after the clone started (seed 13, the only seed with `skills: allocated` lines): clvl 21 `skills: allocated Holy Fire+1` (`leveler: plan ... +1 Holy Fire`), clvl 22 `skills: allocated Resist Fire+1`. Never Holy Bolt or Blessed Hammer. Seed 11 reached clvl 21 but `points not spent` attempt 1 to 3 at 09:05 (three failed spends, then the level-21 retry gate; no `leveler: plan` line, so no skill was bought at all); seed 12 never levelled.
- `combat kill ... last_skill`: Zeal 6,247, Attack once; no Hammer cast line. The grep hits for "Hammer" are monster names (Wrath Head the Hammer, Spine Pus the Hammer).

## 2. What the clone owns (V for the numbers; U for the skill-id order)

Read from the corpus set `pal-canary-clvl20` save (skill block, 30 bytes in skills.txt id order; the order is from memory of the Paladin skill ids and is consistent with the logs: Might is the aura used, Zeal the damage skill, and no Holy Fire aura line ever appears):

| skill | clone owns | v2 table gives by clvl 21 |
|---|---|---|
| Might | 11 | 8 |
| Sacrifice | 1 | 1 |
| Prayer | 1 | 1 |
| Smite | 2 | 1 |
| Zeal | 5 | 4 |
| Holy Fire | 0 | 4 (rows 16 to 19) |
| Charge | 0 | 1 (row 16) |
| Holy Bolt | 0 | 1 (row 20) |
| Blessed Hammer | 0 | 1 (row 21) |

20 points in 20 skill levels: the canary spent them on Might, Smite and Zeal beyond what v2 allots and never bought Holy Fire, Resist Fire, Charge or Holy Bolt.

## 3. Why the plan does not reach Hammer (V code, U arithmetic)

`Build.PlanWhy` (`internal/leveler/plan.go`) walks the table rows from the top and subtracts owned points per skill (`owned[skill]--`); points the hero holds beyond a skill's table count are dead and never credited to later rows. Each row with a deficit takes the point in table order. For this clone the deficits before Blessed Hammer are Holy Fire x4 (rows 16 to 19), Charge (16) and Holy Bolt (20); Hammer also needs Holy Bolt (`reqSkills ["Holy Bolt"]`, `reqLevel 18`, `data/capabilities/capabilities.json`). So the point order is Holy Fire, Holy Fire, Holy Fire, Holy Fire, Charge, Holy Bolt, then Blessed Hammer: with one point per level from clvl 21 that is clvl 27 for Holy Bolt and 28 for the first Hammer point, plus one more point if Holy Fire needs Resist Fire (the clvl 22 `Resist Fire+1` line looks like that prerequisite, `docs/classes/paladin.md` calls Resist Fire "only a Holy Fire prerequisite"; U). The two observed buys, Holy Fire then Resist Fire, are the first two of that sequence (V).

The skill-unlock table is NOT the cause: `internal/plandata/unlocks-paladin.json` locks Blessed Hammer until `boss:andariel`, but `docs/skill-unlocks.md` says the engine is not wired into the runner, and `Options.Unlocks` is only set by tests (no assignment in non-test code, grep). If it were wired, the clone (Andariel not killed) would be blocked at row 21 too, so it must be wired or dropped before this is fixed (U).

## 4. Profile, band and mana (not the cause; U for the cast after learning)

- The default Paladin profile band (`internal/combat/classdata/profiles.json`, class paladin, `minLevel 18`, `requires "Blessed Hammer"`, attack `[Blessed Hammer, Zeal, Attack]`) puts Hammer first once known, and the `hammerdin_zeal` variant has the same band. `requires` makes the band inactive until the skill is learned, so Zeal is the fallback now (V: the band text; the runtime pick is U, no log of it).
- The combat build in the run was `combatBuild paladin` (V, `class-aware start`); the planner shadow line says `plan=Zeal/5 ... warnings=mana_starved` (V). The clone has 52 mana at clvl 21 (V, `zone entry mana 52/52`), so Hammer's mana cost could still throttle it after learning (U; the capability row says `positioning ... not modelled`).
- Capability table: `Blessed Hammer` is kind damage, ground, tier as the capability file says; the proven row is experimental (`data/capabilities/proven.json`, `TestProvenRowsAreEvidenced`). No block there.

## 5. Bug, plan choice or block

- A plan choice with a data mismatch: the proof row assumed "Hammer at plan clvl 21" (`loadout.json` notes), true only for a hero whose points match the table. The played clone does not.
- Minor bug, separate: seed 11 `points not spent` x3 at clvl 21 gave up for the level and no skill was bought (`internal/bot/leveling.go` `pointsStep`: three attempts that spend nothing stop for the level; seed 13 needed the same retries before it spent). Seed 11 therefore had a spendable point for the rest of the run.

## 6. Options (for the owner; nothing changed here)

1. Change the proof row, not the code: use a hero that matches the plan (a fresh run through the table) or accept that the clone cannot reach Hammer before clvl 28; move the Hammer assertion to a row that starts at clvl 28 or later.
2. Make the plan skip dead deficits: when the hero owns surplus points in a skill the table does not need, let the plan jump to the first skill the build needs for the combat profile (Blessed Hammer with its prerequisite Holy Bolt) instead of refilling Holy Fire and Charge. That is a design choice for the leveler owner (`internal/leveler/plan.go`), not made here.
3. Keep it as it is: Holy Fire and Charge are what the table values at those levels (U).

## Open questions
- The skill-id order of the save block (U) and whether Holy Fire needs Resist Fire in 1.14d (the clvl 22 line suggests it; V would need `Skills.txt`).
- Why seed 11 never spent its clvl 21 point (the cause of the three failed attempts is not in the logs I read).
