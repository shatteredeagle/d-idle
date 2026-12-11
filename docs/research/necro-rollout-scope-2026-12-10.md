# Necromancer rollout scope: the pilot for "each other class, one by one" (2026-12-10)

> status: current, docs only (card necroscope, TASK-36100). Nothing was run, no Go, no scenario, no save touched. Tags: V = read in the named file in this tree, S = derived from V lines, U = not shown. Classic 1.14d. Consumer: the coordinator's post-0.1.7 queue.

Owner order (memory d2-class-rollout-order, user 2026-11-08): Paladin and Sorceress first, then each other class one by one; stable 0.1.7 names only those two (`release/gates.json` G1 counts the two recert rows, V docs/process/gate-evidence-plan-2026-12-10.md section 1). This doc scopes the Necromancer as the first of the rest. Rule from the same memory: no per-class fixes before their turn; the cards below are the Necromancer's turn and stay class-generic where possible (AGENTS.md build flexibility).

## 1. What exists today (V unless marked)

| piece | state | source |
|---|---|---|
| class traits | `internal/d2/classtraits.json` Necromancer row: caster, mana need 2, `mercEarlyRogue` true, merc aura Normal Defiance / Nightmare Might / Hell Defiance (test `TestMercAuraFor`) | docs/probes/necrorerun-2026-12-07.md (b) |
| plan tables | six: `necromancer_summoner_normal30` (the default), `_leveling_normal30` (Teeth then Bone Spear), `_summoner_sme`, `_poison_nova_sme`, `_summoner_endgame90`, the SoloLeveling start; `internal/plandata/build-necromancer_summoner_normal30.json`; rows also in levelplan-normal and act2plan (review-only, `active:false`) | docs/classes/necromancer-gap-2026-11-27.md |
| combat profiles | `default`, `summoner`, `poisonnova`, `bonespear` in `internal/combat/classdata/profiles.json`; Necromancer upkeep in `internal/combat/necro.go` (census, Raise Skeleton / Mage / Clay Golem from the nearest corpse, caps by evidence `capSeen`, curses at the pack target, Bone Armor by state 14) | docs/summon.md |
| curses | Amplify Damage, Lower Resist, Weaken, Iron Maiden (row first on elite or boss), Decrepify; durations read from skills.txt `auralencalc` (8, 14, 12, 4, 20 s at level 1) and the curse memory uses them | necrorerun (c) |
| keys | d2d backend binds every learned skill to a pseudo key `sk<id>`; layout past F8 is not needed on the shipping path; no live log of a curse or Fire Golem cast on d2d | necrorerun (a), necrokeys |
| Andariel encounter + gate rows | Necromancer encounter row in `internal/boss/encounters.json` (enabled, kite none); level floor 17 no merc / 15 with merc (`boss.andarielMinLevel*` knobs); provisional gate row 18; Blood Raven needs clvl 8 | andariel-gate-recalibration-2026-11-24, merc-policy.md line 33, necromancer-compare |
| certification row | `official.necromancer-andariel-t18-town` (T18 kit, Rogue merc, setup-written = Unverified by the label rules), seeds 9760-9771 registered; rerun PREPARED, NOT RUN (slots full, disk) | necrorerun section 4 |
| arena evidence (CHEATED setup: mechanics and direction only) | table B at clvl 18: 21 of 24 after the judge and approach fixes (11 and 10 of 12, M1); table A (Bone Spear) 0 of 6 at 18 and 20; a coin flip around 50 percent on other seed sets (8 of 16 on seeds 2180-2183 across three trees): seeds label a sample, they do not replay one | necrosolid, necro-cell-reconcile |
| earned row (E5) | `level.fresh-andariel-necro-b` (SoloLeveling start, seeds 2860-2865) and `-c` (`necromancer_summoner_normal30`, seeds 2866-2871) in `levelfresh.json`: zero writes, `leveler.gearScore 1`, `read.minions`, `expect_label Earned`, `stop_on boss_killed`, 4000 virtual min. CARD DONE, LIVE AC #3 NOT DONE: no lab run ever happened | backlog TASK-21500 (AC #3 unticked), earned-snapshots-2026-12-08 section 5 |
| Act 1 earned | `necro.act1-earned` (fresh clvl 1, no writes): BLOCKED, record 6 not seen in 400 virtual min; Rogue Encampment exit to Cold Plains refused as an unwanted trigger 37 times (not Necromancer specific, U), Den for a Necromancer did not finish in 45 virtual min under a CHEATED fixture level (U why). Those are 2026-11-22 results; the nav and board work since is not re-measured for this class | necromancer-act1-drill-2026-11-22 sections 1 and 5 |
| Act 1 board rows | `step.act1.*.necro` (smith room stand, caster belt restock, caster loop barracks, plan_overlap) GREEN with `-class Necromancer`; `necro.act1-tools` RED: Tools of the Trade reward word `0x204e`, the fork's Imbue line, a backend limit; `necro.act1-andariel` GREEN only as a milestone (Outer Cloister entered, no kill) at clvl 26 CHEATED | necromancer-gap-2026-11-27 AC 7, act1-drill 2026-11-22 line 157 and 224 |
| minion drills | `necro.upkeep-pack` GREEN with `combat.minionRead` 1 (lab, not live); `necro.corpse-ce1/ce5` RED (Raise Skeleton never cast, Corpse Explosion no line, TASK-1127); `necro.revive-after-death` RED (no Revive in a 9 s run); `combat.army-holds` RED (assertion `^combat minion` missing). Live (2026-10-29, Necki, i2): golem, skeletons up to skill-level cap, mages, Bone Armor state 14 | lab-night-results-2026-11-28b; docs/summon.md live results |
| Act 2 to 5 drills | `necro.drill.act2.*`, `act3.*`, `act4.*`, `act5.*` exist as scenarios on a CHEATED caster stand-in (yew wand, 700 life, two-mana belt); `necro.earned-act2` exists as a scenario. All CHEATED or unrun: no earned Necromancer Act 2 evidence | necromancer-gap section Acceptance AC 5 and 6 |

## 2. What the Andariel gate needs for this class

Gate means (V gate-evidence-plan section 1): a fresh hero kills Andariel in at least 8 of 10 registered seeds on the shipping engine, label Earned, writes after start 0, minions' kills count (owner 2026-12-07, V `level.fresh-andariel-necro-c` notes), judge keys on `combat kill` or the observer `killtime` line (V necrosolid; the OFFICIAL row regex in `official.go` was NOT widened, so a minion kill can read RED there: U, owner decision, necrorerun section 3).

Class-specific inputs:
- Poison (V decomp57, `docs/research/decomp57-andariel-poison-and-modes-2026-12-10.md`): her melee poison is 20 per frame in 256ths for 60 frames, about 4.7 life over 2.4 s (corrected from a x16 error). Her bolt poison (32 to 64 per frame) replaces a running melee poison, never the reverse. Her real poison threat is the bolt, unresisted by default. The Necromancer has no poison-resist skill in Normal: Poison and Bone and Skeleton Mastery are offence; resist comes from gear, the Antidote potions and Rogue merc buying (U: the table buys no resist; antidotes are in the `necro.act1-andariel` setup, V act1-drill). Whether the shipped kit buys antidotes for the earned run is U.
- Curses (S necro.go, V curse durations): Amplify Damage is the table's curse (state 9), Lower Resist when physical resist is under 50 and magic at least 50, Iron Maiden first on a boss. Decrepify (4 s) and Lower Resist have no live d2d cast log (U). Andariel is a unique boss; whether a curse lands on her at all is U (Lower Resist state number unknown, V summon.md).
- Army: skeleton and mage caps are guesses (U, necrorerun (c)); `capSeen` learns them at runtime. Boss corpses cannot be raised (U, never seen live). Mana is the limit: `golem mana:1; mage mana:1; skeleton mana:1` with pool 65 in the first-contact deaths (V necrosolid 2.3).
- Level floor 17 / 15 with merc and Blood Raven at clvl 8 (V above); the earned run reaches those by play, which the Sorceress needed "1953 game minutes to clvl 17" for (V earned-snapshots section 5, U for the Necromancer).

## 3. Known gaps from the decomposition series that hit necromancers

- decomp29 (skill damage), decomp43/44 (monster and pet block traces), decomp42 (crush), decomp51 review: they name Necromancer minions as block and damage subjects (V grep of the files). Which of them found a d2d deviation for the Necromancer path, as against a confirmed match, I did not read in full (U): the follow-up card A8 below reads them and writes the class table.
- decomp57 (V): no deviation in Andariel's mode rates (567 of 567); D2 (player poison tick order) and D3 (her thinks while the hero is in town) stay I or U, and D3 matters for a summoner who fights from town-adjacent positions (I).
- Judge gap and approach loop are fixed on main (V necrosolid): `boss_killed` takes `killtime`, `approachPointClear` turns around cave mouths. The approach fix was measured on the Necromancer only (U on other classes).

## 4. What is missing to run a Necromancer honestly, clvl 1 to the Andariel kill

Honest means no setup write after the start, label Earned (docs/process/run-labels.md), minions count. Gaps in dependency order:

1. No earned run has ever been executed (V earned-snapshots, TASK-21500 AC #3). Everything downstream is U until one run reports.
2. Early levels 1 to 8 (V act1-drill): Den took 45 virtual minutes with a CHEATED level fixture and the Rogue Encampment exit was refused 37 times. Re-measure on main; do not assume the 11-22 blockers still stand.
3. Raise Skeleton at skill level 1 to 3: `calc1` is zero below level 4 for the damage formula (V necrorerun (c)), so a clvl 5 to 9 hero has weak skeletons; the table's early path (Teeth first, V summon.md) is the fallback. Whether the bot survives clvl 6 to 12 on Teeth plus a golem is U.
4. Tools of the Trade: imbue reward fails (`0x204e`, RED). The earned run needs the Charsi imbue or a documented skip; skipping loses a free item (S).
5. Revive, Corpse Explosion drills RED in lab: Revive is optional, Corpse Explosion is not in the default table's attack list. Not blocking the first kill (S).
6. Merc: Rogue from Act 1 (`mercEarlyRogue`, V). No earned evidence of the merc surviving to Andariel for the Necromancer (the arena shows merc death is the top red factor, V cell-reconcile section 4).
7. Resist and potions: antidotes and belt rules are the Sorceress caster rows copied (U for this class, V necromancer-gap decide catalogue).
8. Nightly and gate wiring: no andyrecert row exists for the Necromancer (V gate-evidence-plan: two rows only).

## 5. Ordered card list (nights = hours of worker-host time in the 00:00 to 08:30 EST window, V night plan; estimates U)

| # | card (proposed) | owns | acceptance | nights |
|---|---|---|---|---|
| N1 | `necrofirst`: run `level.fresh-andariel-necro-c` (seeds 2866-2871) and `-b`, read the first result honestly | `docs/probes/necro-earned-first-<date>.md` | per run: reached clvl, last quest record, deaths, potions, kill y/n, label, `writes after start: 0`; closes TASK-21500 AC #3 as a result, GREEN or RED | 1 (6 to 12 slots) |
| N2 | `necroact1`: fix what N1 names for clvl 1 to 12 (exit refusal if still present, Den time, the early Teeth and golem fallback) | table or board data first; `internal/combat/necro.go` only if N1 points there | `necro.act1-earned` reaches record 6 (Andariel open) in 3 of 3 seeds, earned | 1 to 2 |
| N3 | `necrotools`: Imbue reward word `0x204e` (fork Imbue line) or an explicit skip rule in the board | board data; fork patch only through the fork rules (AGENTS.md) | `necro.act1-tools` GREEN or the skip is a documented board row with a test on two classes | 0 (offline plus one run) |
| N4 | `necrojudge`: widen `official.go` regex to the `killtime` line so a minion kill reads GREEN on an official row (owner decision first) | `tools/provingground/scenarios/official.json`, `internal/scenario/official.go` | the necrosolid base seed 6500 re-judged GREEN; Paladin and Sorceress official rows unchanged | 0 |
| N5 | `necropoison`: antidotes and poison resist kit for the earned hero; bolt-vs-melee poison rule from decomp57 | `data/` caster kit rows; tests on Necromancer and Sorceress | an earned run log shows antidotes bought and drunk, no poison death in 6 seeds | 1 |
| N6 | `necrorecert`: andyrecert rows for the Necromancer, 10 registered seeds, shipping engine | `tools/provingground/scenarios/levelfresh.json` copy of the recert rows, seeds file registered first | `docs/probes/andariel-table-<engine>-<date>.md` with the Necromancer line, 8 of 10 | 2 (Sorceress took 2 nights for 10, V gate plan) |
| N7 | `necrodecomp`: class table of the decomp series for minions and curses (A8, section 3) | docs only | one table: file, claim, tag, deviation y/n for Necromancer | 0 |
| N8 | `necroact2`: earned Act 2 run (`necro.earned-act2`), replaces the CHEATED drills as evidence | `docs/probes/` | Radament, Horadric, Duriel records earned, or the first named blocker | 2 |

Order: N1 first (it decides everything); N7 and N4 in parallel (offline); N2, N3, N5 from N1's findings; N6 only after N1 and N2 give 3 of 3; N8 after N6. A Necromancer GREEN on N6 on the first try is not to be assumed: the Sorceress took several runs and a bot commit (V earned-snapshots section 5, U).

## 6. Evidence a third class needs for the stable gates (G1 to G8 per class)

Gates today (V `release/gates.json`): only G1 is per class. A stable that names the Necromancer needs:
- G1: `andariel-table-*.md` carrying a Necromancer line, 8 of 10 fresh earned seeds, shipping engine pin. Scope decision for the owner: the checker counts the two recert rows only (V gate plan section 1); add a Necromancer row to the table generator or the gate stays silent about her.
- G2, G3, G4: soaks and smoke are per bundle, not per class. The Necromancer needs her own soak only if the notes claim long-run play for her. The 12-09 soak used a stand-in Sorceress (V soak-gates); a Necromancer stand-in soak is an owner choice (proposed: not required for first naming, mark "Andariel kill only").
- G5, G8: bundle-wide; G8 needs her named in `docs/releases/<version>.md` with the label (Earned or Verified, never "tested").
- G6: offline tests; add a necro two-build test row only if the release file lists change (U).
- G7 (Baal unlock): class independent reader; a Necromancer Baal save is not needed.
Net: for the first Necromancer stable mention, G1 per class is the only new evidence; the claim in the notes is "kills Andariel in Normal", not "plays all acts".

## 7. Recommended sequencing after 0.1.7

1. Before 0.1.7 is cut: nothing. Notes say Paladin and Sorceress only (owner 2026-11-08); the Necromancer is not named.
2. Night after the 0.1.7 cut: N1 (one night, uses the 6 `-c` seeds plus the 6 `-b` seeds on 12 slots; or 6 on `-c` only if load is high).
3. While N1 runs, offline agents on N7, N4 and the first part of N3.
4. Then N2 and N5 as N1 dictates (one agent each, class-generic where the code is generic).
5. N6 after two consecutive nights where N1-style runs reach the Andariel fight; target the Necromancer in 0.1.8 or 0.1.9 as "Andariel kill only".
6. Next class (owner picks; Barbarian is the other melee-caster gap-listed class with an Andariel encounter row, V amazon-andariel audit table) repeats N1 to N6 as a template; the Amazon stays Proposed until its turn (TASK-204).

## 8. Open questions for the owner

- Q1: Is a minion kill of Andariel a certificate for the official rows (N4)? The earned rows already say yes.
- Q2: Which table is the Necromancer's shipped default, B (summoner) as now, or a decision after N1? (B is the only one with evidence; V necromancer-compare.)
- Q3: Does the first Necromancer stable claim need a soak?
