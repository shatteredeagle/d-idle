# Gate synthesis: our progression gates against SoloLeveling and Kolbot-SoloPlay (2026-12-08)

> status: current (agent gatesyn, branch agent/gatesyn, TASK-21000). Docs only: no Go, no data, no knob changed, no run launched. Author: Claude (agent gatesyn).
> Inputs: the four gate registers [A](gates-A-roads-campaign-2026-12-08.md), [B](gates-B-bosses-plan-2026-12-08.md), [C](gates-C-combat-safety-2026-12-08.md), [D](gates-D-town-economy-build-2026-12-08.md) and the two prior-art reads [SoloLeveling at e938a70](priorart-sololeveling-gates-2026-12-08.md) (SL) and [Kolbot-SoloPlay at cf741fd](priorart-soloplay-gates-2026-12-08.md) (SP); also [admission-melee-floor](admission-melee-floor-2026-12-08.md), [reachtest-triage](../probes/reachtest-triage-2026-12-08.md), [sorc-b-slow](../probes/sorc-b-slow-2026-12-08.md), [earned-snapshots](../probes/earned-snapshots-2026-12-08.md). The six input docs were read from their worktrees (all six merged to main on 2026-12-08 before this doc). Both prior-art sources are GPL-3: rules are paraphrased from the two reads, no code was opened or copied by me.
> User directive 2026-12-08: trust the prior art until PROVEN FALSE, where proven false = a measured failure in OUR lab under THEIR rule (deaths, stall, missed kill). Arithmetic and design argument do not count. A measured failure of OUR gate (a stall it caused) is the strongest reason to drop it.
> Tags: V = I read it in this worktree (file, key) or in a register/prior-art doc that cites file:line and I checked the value; S = taken from a register or prior-art doc without re-reading the source; U = my inference or unverified. Prior-art cells are S unless marked (the two reads tag their rows clear/inferred; I keep "inferred" where they did).

## 0. Summary

> CORRECTED 2026-12-08 (card gatefix): the registers' "inert" column was wrong for 3 of the 4 candidates checked (B03, B11, B12 are read on the attended bossrun path or the board-off campaign path; only B20 is inert). So EVERY other REMOVE verdict that rests on "inert" or "redundant" must be re-verified by reading ALL readers (grep the knob and the field in Go, in data and in docs/contracts) before any removal. Counts below are adjusted for B03, B11, B12 (REMOVE 45 to 42, KEEP 77 to 80); the rest of the table is unchanged.

Verdicts over 209 rows (one per id of the four registers: A 47, B 47, C 60 plus one row for its unnumbered hardcore overlay, D 54), counted by script from the table in section 1:

| verdict | rows | meaning here |
|---|---|---|
| ADOPT-PRIOR-ART | 64 | replace our rule or number with theirs (a concrete prior-art rule exists) |
| KEEP | 80 | a measured failure is behind ours, it covers a mechanism they lack, it is the game rule, a user decision, meta/product, a fixture or a pointer whose target is judged elsewhere |
| REMOVE | 42 | both sources have no such gate (their "none" is the decision we adopt) or ours is inert, and no measurement of ours stands behind it |
| UNKNOWN | 23 | cannot decide without a run, or the sources do not cover it |

Top 5 changes (section 3 has the plan):
1. Drop the `underground_passage` life floor (caster 100, melee 180; A02/C70/B37). Neither source has a life gate anywhere; our caster floor has a MEASURED stall (sorc-b 2722: 1412 refusals, about 1800 game minutes, V) on the user's own source-of-truth SoloLeveling table. This is the one row that already meets the directive's "proven" bar, in the direction of removing our gate.
2. Andariel unattended start: board act gate clvl 18 (B09) to SP's 11 (refuse) / 12 (script abort). SL has no boss gate at all. Our 18 rests on CHEATED arena cells only.
3. Potion and chicken ladder (C01, C04, C05, C10, C11): chicken 25 to 10 (SL = SP = 10 softcore), drink 55 to 75 (SL; SP 80), mana 25 to 55, potion before chicken. Knob range of `combat.chickenPct` is 15..45 (V docs/knobs.md), so 10 needs a range change.
4. Kit and trip triggers (A21, A16, C53, C55, T3, T8): replace count floors (4 healing, 2 portal charges, kit floor tiers, recovery kit gate) with their "belt has no healing potion, from clvl 3, gold above 500, tome owned" trip trigger. Our count gates have two measured failures (106-refusal deadlock A16; 114-122 town loops A21, V in the registers).
5. Road, Forgotten Tower and Act 2 level and life floors (A01, A04-A13, A23, A24, A35, B07, B25, B27, B32): both sources gate none of them; none of ours has a measurement.

Biggest disagreement between the sources: Den of Evil (A19/B39). SL runs it first at clvl 1 (and every respec needs it); SP skips it on purpose until clvl 8 with 1000 gold (and skips again 9-11, Sorceress 9-17: "XP is bad, run it once we can blast through"). Ours (melee 3, caster 5) sits between. The other large one: the stash keep line (T1): SL keeps clvl x 100 carried, SP clvl x 1000, a factor of 10. Between prior art and us, the widest gap is B09 (18 vs 11 vs none).

Rows that need the user before any change (a user-decision source, AGENTS.md: such lines change only with the user's go): A20/B38 Monastery 10, A25/B05 Barracks 11, B09 act gate (owner decisions 2026-12-04/05), A39 act-1 legacy floors, G1 gear policy, D1 strict hold, R1 free Rogue, C61 death rule, M rows, B28/A41 autoStart never. They are KEEP or flagged "needs user go" in the table.

## 1. One row per gate

Columns: id; ours (value, short); origin of ours (from the register); SL; SP; agree (SL=SP, SL!=SP, and how both compare with us); verdict; reason (evidence and its strength). "none" in an SL or SP cell means the read found no such gate in that source (a decision in their design; a NOT READ file could still hold one, see section 5).

### 1.1 Register A: roads, campaign, leveler, quest order

| id | ours | origin | SL | SP | agree | verdict | reason (strength) |
|---|---|---|---|---|---|---|---|
| A01 | underground_passage minLevel melee 7 / caster 8 | U: SME ballpark after a clvl 4 no-potion death | none: no area level gate (only Tristram under 15, Tombs/Travincal under 24, temples under 50 NM; all upper XP windows) | none for Dark Wood; Tristram fail-fast under clvl 6 when the game is older than 15 min | SL=SP: no floor; both != us | ADOPT-PRIOR-ART | No floor; keep the kit (A03) which matches the incident (no potions). Ours: one incident under our flow (S), no measurement. Prove with P2. |
| A02 | underground_passage minMaxLife melee 180 / caster 100 | U: 110/70 from one 69-life hero, step to 180/100 uncited | none: no life gate anywhere (B1) | none: "no minimum life" (D24, inferred) | SL=SP: none; both != us | ADOPT-PRIOR-ART | Caster 100: MEASURED stall of our gate in our lab on the faithful SL Sorceress table (2722, 1412 refusals, about 1800 game min, V sorc-b-slow). Melee 180: unreachable by arithmetic (S) and no measurement. P1, P2. |
| A03 | road kit 2 healing, 1 portal | S/U SME, same incident | trip when belt has no healing potion (clvl 3+, gold > 500, tome); restock every chore pass | trip on an empty needed belt column (clvl 3+, gold > 1000); no potion buy under 450 gold or without a tome | SL~SP; both trip-based, ours entry-based | KEEP | Same substance (no field play with an empty belt); matches the one death (clvl 4, no potions; S). Form may follow the trip rule of P5. |
| A04 | act2_sewers 14/16, life 120/130 | U SME + legacyFloor | none (Act 2 scripts gated by act reachability and quest bits only) | none (Act 2 windows are upper bounds: Creeping Feature/Beetleburst 12-20, Fire Eye 16-23) | SL=SP none | REMOVE | U, never fired (A register V "none seen"). |
| A05 | halls 20/22, life 160/90 | U | none | none | SL=SP none | REMOVE | U, no evidence. |
| A06 | claw viper 18/20, life 180/100 | U; act2plan says 21/23 | none | none | SL=SP none | REMOVE | U; two homes disagree (V: admission.json 18/20 vs act2plan.json entry 21). |
| A07 | maggot lair 20/22, 160/90 | U | none | Maggot Lair only Normal, clvl 21 or less, teleport needed (upper bound) | SL none, SP upper window | REMOVE | U; SP's window is a farm choice, not an entry floor. |
| A08 | palace cellar 20/22, 160/90 | U | none | none | none | REMOVE | U. |
| A09 | arcane sanctuary 20/22, 220/150 | U | none | none (Summoner by quest order) | none | REMOVE | U. |
| A10 | ancient tunnels 19/21, 200/120 | U | Hell only, never Paladin | in Act 2 order after tombs | none in Normal | REMOVE | U; the SL Paladin skip is a Hell immunity rule (see C44). |
| A11 | tombs 24/26, 220/150 | U | Tombs Normal while clvl under 24 (XP road, upper bound) | Seven Tombs Normal, clvl 22 or less, Summoner dead | SL!=SP slightly; both upper bound, ours a floor | REMOVE | Ours is the opposite sign of both sources. U. |
| A12 | duriel lair 24/26, 220/220 | S/U Necro SME delta | none (staff placed, thawing at the door) | none | SL=SP none | REMOVE | U; duplicate home (act2plan duriel caster 150, A36). |
| A13 | shared Act 2 kit row 2/1 | U | general trip rule | general trip rule | as A03 | KEEP | Follows A03. |
| A14 | questWalk: clvl 5-14 needs 2 healing + 1 portal to leave town | S/U one incident | chores restock every visit before every script | chores before most scripts | both restock, neither refuses to leave | KEEP | Same substance (nobody leaves without potions after a restock); one V incident. Revisit with P5. |
| A15 | poverty: 0 healing and clvl 8+: no area with mlvl > clvl-3 | V/S one incident (Questy 6 deaths) | low gold (25 000 Normal): also pick items selling 10 gold per cell, Countess becomes a gold run | broke formula, off under clvl 15 and in Normal before Act 2 | SL!=SP; both != us | UNKNOWN | One measured incident under OUR flow; neither source restricts areas; their fix is income (junk loot, gold runs). Test with P5 arm. |
| A16 | kitFloor tiers (below 4 healing from clvl 8: first field only) | U, patched after a deadlock | none | none | SL=SP none | ADOPT-PRIOR-ART | MEASURED failure of our gate (106 refusals, deadlock, V register A); their trip rule instead (P5). |
| A17 | lean: no portal and < 4 potions: no new field below 60 % life | U one incident; leave side shadow-only (V) | town trip at 35 % life with a tome (softcore) | town trip at 35 % (softcore), off in hardcore | SL=SP 35 % trip | ADOPT-PRIOR-ART | Their 35 % town-trip line; the leave side does not act today (V), so it is half inert. |
| A18 | arrival crowd rule (xref C21) | V mechanics, CHEATED | none | danger score (2 s expected damage) covers it in kind | neither has it as such | KEEP | Covers a mechanism they lack; measured death (mechanics only, S strength). |
| A19 | Den floors melee 3 / caster 5 | S/U SME | Den first, clvl 1 | skip 9-11 (Sorc 9-17); run needs clvl 8 + 1000 gold; Cave and Bishibosh before | SL!=SP (biggest split) | ADOPT-PRIOR-ART | SL (the user's source of truth): clvl 1. No measurement of ours. Knob range 1..12 allows it (V docs/knobs.md). P6 tests SL vs ours. |
| A20 | monastery road clvl 10 (merc 10) | S: user recalibration 2026-11-24 | none (Andariel by quest bit) | Andariel skip under 11; Bone Ash skipped under 10 | SL none, SP ~10-11 = us | KEEP | User-set and SP agrees within one level. |
| A21 | road kit 4 healing, 2 portal charges, 2 mana | U "judgment" | empty-belt trip | empty-column trip | SL~SP; both != us | ADOPT-PRIOR-ART | MEASURED failure of our gate (114-122 town/field loops, commit 7238f5346, V register A), patched twice. P5. |
| A22 | kitRelaxMin 30 | V fix of A21 | none | none | n/a | REMOVE | Exists only to patch A21; goes with A21 (dependent on P5). |
| A23 | Forgotten Tower clvl 15 / 14 merc | S SME + interim ADR | Countess: no level; below clvl 15 clears every floor | Countess when runes needed or broke; no level | SL=SP none | REMOVE | One G1 incident with an empty belt (a kit failure, S); no measurement of the level. P7. |
| A24 | Forgotten Tower life 150, 16 if unreadable, 3 mana | U | none | none | none | REMOVE | U, one incident. P7. |
| A25 | barracks clvl 11 | S: user 2026-11-24 | Smith script commented out (no Tools of the Trade at all) | Smith above clvl 6 | SL!=SP; SP 7 < us 11 | ADOPT-PRIOR-ART | SP clvl 7, NEEDS USER GO (user-set number). No measurement of 11. P8. |
| A26 | imbue clvl 20 + living merc | V incident (3 deaths at clvl 12, G1) | none (no Smith) | Smith above clvl 6; imbue spent on the best candidate | SL!=SP | ADOPT-PRIOR-ART | SP clvl 7; our deaths were under our own walk/kit, not their rule. Contradicts A25 by 9 levels (registers). P8. |
| A27 | earlyRoute master switch | U | n/a | n/a | n/a | KEEP | A switch, not a number. |
| A28 | fresh-game restart limits | V seed 13 restarted 75 times | min game 400 s | min game 400 s, retry list once per pass | SL=SP 400 s | KEEP | Measured failure behind it; their 400 s minimum is the same idea. |
| A29 | Blood Raven floor/kit (xref B01/B02) | S/U | see B01 | see B01 | | KEEP | Pointer; judged at B01/B02. |
| A30 | Andariel 11/10 (xref B08) | S user | | | | KEEP | Pointer; judged at B08. |
| A31 | act gate Andariel (xref B09) | S + CHEATED V | | | | KEEP | Pointer; judged at B09. |
| A32 | levelplan-normal Paladin slices | S/I | XP from script order, no area chooser | per-script level windows | neither chooses areas | KEEP | 8 Earned Paladin runs reached the kill, 0 deaths (V register C section 13); covers idle area farming they lack. |
| A33 | levelplan inactive for 6 classes | S | n/a | n/a | n/a | UNKNOWN | Needs one reader check (register A U). |
| A34 | progression-normal windows | R/S Maxroll | upper windows only (Tristram < 15, Tombs < 24) | windows (Tristram < 12, Bone Ash 10-12, Act 2 12-23) | SL!=SP; both windowed | UNKNOWN | Live gate set of 6 classes; compare windows per area in a run. |
| A35 | act2plan slices + min_max_life | U | none | windows only | SL=SP no life | REMOVE | Life part: U, duplicate home with different numbers (V). Entry windows can stay as a chooser (A32 style). |
| A36 | act2plan merc hireFromClvl 12, duriel row | U | Prayer temporary merc in Normal Act 2, gold floor 10 000 | Defiance temporary merc, no hire under ((clvl-1)^2/2) x 7.5 gold | SL!=SP (aura, floor) | ADOPT-PRIOR-ART | SP gold formula (scales with clvl); SL 10 000 is far above a Normal Act 2 purse (U). Duriel row REMOVE with A12. |
| A37 | campaign normal.json floors (not enforced) | S/U | n/a | n/a | n/a | REMOVE | Inert as a gate (retired consumer, register A); keep as display text. |
| A38 | quest order requires (staff <- radament ...) | S/U | no cross terms: Radament does not gate the staff, amulet does not gate the Summoner (clear) | Act 2 order cube, radament, amulet, summoner, tombs, tunnels, staff, duriel | SL=SP order; both != our cross term | ADOPT-PRIOR-ART | SL is explicit (clear, S); our staff<-radament is not a game rule. Data change, offline check (P9). |
| A39 | legacyFloor acts 1-5 | act1 S user; acts 2-5 U | none except upper windows | Act 4 floors 24 / 40 / 80 (Normal / NM / Hell); Nihlathak Normal 30 | SL none; SP Act 4 only | ADOPT-PRIOR-ART | Acts 2-5: SP Act 4 = 24 (ours 30-33), drop the rest. Act 1 rows stay (user, needs user go to touch). |
| A40 | readiness dials and kit/resist lines | S/V dials, U kit | none | danger score is the nearest idea, not a margin | neither | UNKNOWN | A model, not a number; decide by word-vs-outcome over earned seeds. |
| A41 | autoStart never on 10 quests | U design | every script runs unattended | every script runs unattended | SL=SP | ADOPT-PRIOR-ART | Both run every quest; NEEDS USER GO (product: player attention). |
| A42 | retry/park: autoRetry, parkAfter 3, MaxDeaths 3 / 90 min, MaxChickens 8 | V chicken counted as death | 5 tries per script, then next script; next game again | 5 tries, retry list once per pass | SL=SP | ADOPT-PRIOR-ART | Their 5-try-then-move-on; ours has a V bug fix (MaxChickens) but no measured benefit of the park. |
| A43 | quests that cannot complete (pending.json) | V | n/a | n/a | n/a | KEEP | Capability gap, not a gate. |
| A44 | kitgate Blood Moor/Cold Plains (xref C53) | V | | | | KEEP | Pointer; judged at C53. |
| A45 | geargate (xref C54/G8) | U | | | | KEEP | Pointer; judged at C54. |
| A46 | pointsgate (xref D10) | decision | | | | KEEP | Pointer. |
| A47 | stale-pack hold (xref C56) | U | | | | KEEP | Pointer; judged at C56. |

### 1.2 Register B: bosses, areas, difficulty, plan

| id | ours | origin | SL | SP | agree | verdict | reason (strength) |
|---|---|---|---|---|---|---|---|
| B01 | Blood Raven clvl 9 caster / 8 melee | U SME | none (Normal while not done; after Den) | none (Normal until done) | SL=SP none | REMOVE | The only V (Soaky, clvl 6, belt 0) is a kit failure, not a level one. |
| B02 | BR kit 4/2/2 and 250 gold hold | U | general chores | general chores | SL=SP none | ADOPT-PRIOR-ART | Drop the gold hold; kit via the trip rule (P5). U. |
| B03 | act1 script MinLevel 6 | U | none | none | none | KEEP | CORRECTED 2026-12-08: not inert, readers: cmd/d2bot/boss.go:427 (attended bossrun, B01 not in front), internal/boss/run.go:144. Was REMOVE. |
| B04 | Smith gate clvl 8 + kit | V deaths on the walk + U count | no Smith | above clvl 6 | SP 7 ~ us 8 | ADOPT-PRIOR-ART | SP 7. Same as A26. |
| B05 | barracks 11 (= A25) | S user | | | | ADOPT-PRIOR-ART | Duplicate of A25; NEEDS USER GO. |
| B06 | imbue 20 (= A26) | V+U | | | | ADOPT-PRIOR-ART | Duplicate of A26. |
| B07 | Forgotten Tower 14/15/16 and life 150 (= A23/A24) plus script floor 14 | V incident + U | none | none | none | REMOVE | Five numbers for one fight; both sources none. |
| B08 | Andariel floor 11 / 10 merc | S user 2026-11-24 | none | refused under 11 (index), aborted under 12 in the script | SL none; SP = us (+1 in script) | KEEP | User-set and SP agrees. Optionally add SP's script abort at 12 (U). |
| B09 | board act gate Andariel: melee 15/14, caster 18, Paladin 18 (21 without retreat), Sorc 18, Necro 18 provisional, 6 potions, torso | V CHEATED arena + owner decisions 2026-12-04/05 | none: no level, life, potion, resist, merc or gear test before any boss | 11 / 12 as B08 | SL none, SP 11; both far below us | ADOPT-PRIOR-ART | SP 11 (SL is stricter only in having no gate). Our 18 has CHEATED cells only (no weight under the run-label rule). NEEDS USER GO (owner decision rows). P3. |
| B10 | Andariel kit 4 potions, TP, 3 mana, 2 antidotes at gold >= 150 | V parked heroes (andykit) + U counts | walk to the door, town for chores + 8 antidotes, drink when poison resist < 75 (almost always) | antidote (and thawing) trip when poison (cold) resist < 75 | SL=SP: buy at the door, never a hold | ADOPT-PRIOR-ART | Measured failure of our hold (andykit: Sorceress parked for antidotes, V register B). Their door trip instead. Claim that the shop sells no antidote before clvl 16 is U (register B, not checked). |
| B11 | boss.andarielHold | U | none | none | | KEEP | CORRECTED 2026-12-08: not inert, readers: internal/task/gate.go:128, internal/task/campaign.go:49, internal/bot/routeguard.go:560 (board-off campaign path; docs/contracts/merc-policy.md, soak-gates.md). Was REMOVE. |
| B12 | scriptlines Andariel minPotions 3 | U | none | none | | KEEP | CORRECTED 2026-12-08: not inert, reader: internal/boss/run.go:446 on the attended path (B10 does not cover it). Was REMOVE. Its chicken 12 see C69. |
| B13 | OuterClear 5 hostiles, 70 % life | V attempts 7-9 (16 Dark Ones) | none | walkers kill Dark Shamans first along fixed points | SP similar intent | KEEP | Measured crowd. |
| B14 | Andariel script 11 / NM 45 / Hell 65 | U for NM/Hell | none; NM/Hell Andariel every game | NM/Hell while teleport or clvl < 60, no floor | SL=SP no NM/Hell floor | REMOVE | NM/Hell parts U; Normal = B08. |
| B20 | Duriel/Mephisto/Diablo encounter stubs disabled | U | n/a | n/a | | REMOVE | Inert. |
| B21 | Paladin staging rows (retreat 45, pull 80, crowd 5/12/65, pullMinPotions 6, chicken 10) | V on/off arena, CHEATED, mechanics | no retreat step, chicken only (C16 of SL) | none | both lack it | KEEP | Mechanism they lack with a measured on/off difference (19/20 vs 12/20 attempts, S: CHEATED). Numbers UNKNOWN. |
| B22 | Sorc/Barb/Necro boss rows | U, one Sorc death trigger | none | none | | UNKNOWN | No measurement on earned kits. |
| B23 | boss.retreat off for 6 classes | V Paladin only | no retreat | no retreat | SL=SP = us (off) | KEEP | Agrees with both. |
| B24 | per-script minPotions, routeMinLifePct | U | Ancients: buffers 15 below clvl 40 else 8 | Ancients: buffers 15/15 | SL=SP for Ancients | ADOPT-PRIOR-ART | Ancients buffers from them; drop the others (U). |
| B25 | Act 2-5 script MinLevel (Radament 16 ... Baal 32) | U "R recollection" | none | Act 4 24 Normal; Nihlathak 30 | SL none; SP Act 4 | ADOPT-PRIOR-ART | Act 4 = 24 (SP); the rest removed (none in both). |
| B26 | farm-run floors (Cows 26, Travincal 24, Pit nm 42) | U | repeat bosses every game NM/Hell; Travincal under 24 (upper) | windows (Cows, Pits by class) | SL!=SP | UNKNOWN | Post-campaign; not testable now. |
| B27 | campaign vs board floor tables (Summoner 24 vs 28 ...) | U | none | Act 4 24 | | REMOVE | Two homes disagree; both sources none outside Act 4 (Act 4 via B25). |
| B28 | autoStart never (= A41) | U | | | | ADOPT-PRIOR-ART | Duplicate of A41; NEEDS USER GO. |
| B29 | readiness.json kit.minPotions 4, minResist nm 10 / hell 30 | S/U | resists only at difficulty change | resists only at difficulty change ("no resist target for entering an act") | SL=SP | REMOVE | The per-quest resist line; also contradicts B31 (20/25). Dials stay with A40. |
| B30 | NM/Hell entry floors 36/44/50/56/58, 66/72/75/80/82; margins 2/5/8 | S+U from levels.tsv | leave Normal at clvl 33, Nightmare at 65, all classes; override at cap + 5 | Normal 33 (HC 36); NM 60-75 by class (Sorc 64, Pal 65, Necro 70, Ama 70, Barb 75, Druid 73, Asn 65); override cap + 2 / + 5 | SL~SP (33 both); us 36 close | ADOPT-PRIOR-ART | Their per-class cap as data, no per-act floors inside a difficulty. Untestable until NM is reached. |
| B31 | resist gate NM 20 / Hell 25 post-penalty | U "usual advice" | fire, cold, lightning not negative after the next penalty | above 0 after the next penalty; poison reported only | SL=SP (~0); both < us | ADOPT-PRIOR-ART | 0 plus their overlevel override; ours U. |
| B32 | NM/Hell boss floors (Andariel 45/65 ... Baal 58/82) | S+U | none | Act 4 NM 40, Hell 80 (Sorc Diablo 85) | SP Hell 80 = our Diablo Hell 80 | ADOPT-PRIOR-ART | Act 4 from SP; others removed. |
| B33 | progression tables (= A34) | S | | | | UNKNOWN | As A34. |
| B34 | levelplan chooser (= A32) | S+V | | | | KEEP | As A32. |
| B35 | farmband.json | V/S/U | none | none | | KEEP | XP chooser, not a wall; catacombs band V. |
| B36 | act2plan (= A35) | S U | | | | REMOVE | As A35 (life part). |
| B37 | admission rows (= A02, A04-A12) | U | | | | ADOPT-PRIOR-ART | As A02 (none). |
| B38 | monastery road (= A20/A21) | V+U | | | | KEEP | Level part as A20 (user); kit part goes with A21/P5. |
| B39 | Den 3/5, NoKitMinLevel 5 (= A19) | U | clvl 1 | clvl 8 + 1000 gold | SL!=SP | ADOPT-PRIOR-ART | As A19 (SL). |
| B40 | fieldReady: naked hero only the safe area | V Soaky naked, four deaths | autoequip always on; no such gate | Den prep buys bows, belts under clvl 10 | both never naked | KEEP | Covers a state they cannot reach (our product gear policy is player-decides, G1); measured spiral. |
| B41 | next difficulty only after the Baal kill | S game rule | Baal dead + cap + resists | final boss done + cap + resists | all agree | KEEP | Game rule. |
| B42 | goal pauses after 5 deaths, rest 15 min to 2 h | U | none | none (softcore logs an XP drop as a death) | SL=SP none | REMOVE | U; no measured benefit. Note the three death counters (B42 5, C62 8/h, A42 3/90 min). |
| B43 | gateLocked: farm 3 levels in the old difficulty | U | wait until cap, override cap + 5 | override cap + 2 / + 5 | SL~SP | ADOPT-PRIOR-ART | Their overlevel override. |
| B44 | BRWaitLevel: next attempt waits clvl + fails | U | retry 5, next game again | retry 5 + retry list | SL=SP | ADOPT-PRIOR-ART | No level wait in either. |
| B45 | data/gearTiers fixtures | V/S/U | n/a | n/a | | KEEP | A lab fixture, not a bot gate. |
| B46 | chores-defaults belt and kit counts | V/U | belt layout by clvl and class (four healing columns at 1; two/two from 2 or 6); pack buffers per class | belt hp, mp, mp, rejuv; buffers from pool size | SL!=SP in detail | ADOPT-PRIOR-ART | SL layout and buffers per class as data (source of truth). |
| B47 | NoKitMinLevel | U | none | none | | REMOVE | U, never fired. |
| B48 | Recommended 14/13 warning | S+U | | | | KEEP | Never a wall. |
| B49 | named fallback floor 11/10 | U | | | | KEEP | Error-not-silent rule (AGENTS.md). |
| B50 | fresh/kitRelax (= A28/A22) | U | | | | KEEP | Fresh part as A28 (V); kitRelax goes with A22. |
| B51 | readiness model per area | S+U | none | danger score | SL none | UNKNOWN | SP's score is a different signal; needs a run (C40). |
| B52 | hellDungeonFloor 75 | U | none | Hell Sorceress stops the pass after Blood Raven below clvl 68 | different rule | REMOVE | U; Hell not reachable. |

### 1.3 Register C: combat and safety

| id | ours | origin | SL | SP | agree | verdict | reason (strength) |
|---|---|---|---|---|---|---|---|
| C01 | chickenPct 25 (leave game) | S potions-belt.json; SME "Kolbot 30" | 10 softcore, leave the game | 10 softcore, leave the game | SL=SP 10; both != us; SME "30" contradicted | ADOPT-PRIOR-ART | No measurement of 25 vs 10; 8 Earned Paladin runs with 25 show 25 works, not that 10 fails. Range 15..45 must open (V knobs.md). P4. |
| C02 | chickenHellPct 30 | S | 10 (no Hell difference) | 10 | SL=SP | ADOPT-PRIOR-ART | U for ours. |
| C03 | hellChickenFloor 25 literal | S | none | none | | REMOVE | Literal, U. |
| C04 | drinkLifePct 55 | S | 75 | 80 | SL!=SP by 5; both >> us | ADOPT-PRIOR-ART | SL 75. The boss-row drink A/B (50/70/80) found no arm better (V register C), so 80 has no measured failure either. P4. |
| C05 | drinkRejuvPct 35 | S | 40 (Sorc 50) | 50 | SL!=SP | ADOPT-PRIOR-ART | SL per class. |
| C06 | drinkRejuvBossPct 50 | S EXP | none (Ancients merc rejuv 25) | none | | REMOVE | Folded into C05. |
| C07 | championEarlyPct +10 pp | U | none | none (enchant hazards only) | | REMOVE | U. |
| C08 | packDrinkPct 55 | V beltfix | pack potions drunk BEFORE the belt | | SL similar | KEEP | Measured fix; SL agrees on drinking from the pack. |
| C09 | potion gaps 1 s / 0.3 s | S game rule | 1 s / 0.3 s | | all agree | KEEP | Game cooldown. |
| C10 | chicken chosen before a potion in a fight | V code | potion lines checked before chicken each tick | same tick order | SL=SP potion first | ADOPT-PRIOR-ART | C12 already measured the chicken-first failure in boss fights (V). |
| C11 | drinkManaPct 25 | S | 55 (Sorc 65) | 65 | SL!=SP | ADOPT-PRIOR-ART | SL per class; also undercuts C27 resting. |
| C12 | staged boss: potion before chicken | V clips 2026-12-04 death | potion first | potion first | all agree | KEEP | Measured. |
| C15 | crowdN 8 | V SME after a 22-near triple death | no swarm test | danger score only | both lack it | KEEP | Mechanism they lack; one measured incident; fires 19-47 per Earned Paladin run, 0 deaths (V). |
| C16 | crowd portal 70 / drink 65 / far leave 55 | S/U | town trip at 35 % life (tome) | town trip at 35 % | SL=SP 35 | ADOPT-PRIOR-ART | Their single 35 % trip line; the crowd step (C15) stays. |
| C17 | Barbarian safety block crowdN 4, portal 45 | U, A/B in noise | none | none | | REMOVE | U lever, A/B no gain (V barbarian-levers). |
| C18 | portal cast blocked by 3 adjacent | V soak death | none | no portal in danger (Sorc teleports away) | SP close | KEEP | Measured death. |
| C19 | crowdAbandon 15 / quest 40 | V soak deaths / U | none | none | | KEEP | 15 measured; 40 UNKNOWN inside the row. |
| C20 | crowd timers | U | none | none | | UNKNOWN | Tied to C15/C16. |
| C21 | arrival rows | V CHEATED | none | danger score | | KEEP | As A18. |
| C25 | engageLifePct 65 (rest before a pack) | U | none: no life abort but chicken | none | SL=SP none | REMOVE | U; 2439 rests in 2722 (V register C): cost without measured benefit. Their drink line (C04) replaces it. |
| C26 | minEngageLifePct 40 | U | none | none | | REMOVE | U. |
| C27 | caster rest to 60 % mana | U | mana potion at 55 (Sorc 65); curse floor 30 % | mana 65 | | ADOPT-PRIOR-ART | Drink, do not rest; 2722 rest counts are the cost (V). |
| C28 | fleeLifePct 50 (no potion, no portal) | U | none | none | | REMOVE | U edge case. |
| C29 | retreatBelt 0 (off) | U | none | none | agree (off) | KEEP | Already off. |
| C30 | hpReserve 1, mercDeadPack 2 | U | merc dead: go to town and revive at the next attack call | mercwatch with a gold formula | SL!=SP | ADOPT-PRIOR-ART | SL merc watch (trip on merc death). |
| C31 | portal cast damage guard | V soak death | none | none | | KEEP | Measured death. |
| C33 | kite 60 % life, all classes | U | Sorc from first respec (range 15, at 90 % or below), Assassin with Shadow Master, bow Amazon; never Pal, Barb, Druid, Necro | Sorc 75 from 26 (Start phase 50 %, range 7); Necro 90; Assassin 75 | SL!=SP in numbers; both per class | ADOPT-PRIOR-ART | Per class, from SL, as profile data. |
| C34 | curseRetreatPct 60 | U | none | none | | REMOVE | U. |
| C35 | missileDodge 0 (off) | V | none | dodge on Diablo's packet only | | KEEP | Off as shipped. |
| C36 | commit rows per profile | U | none | none | | UNKNOWN | Per class data, unmeasured. |
| C37 | Sacrifice above 70 % and a potion | U | none (Redemption pair 45/25) | none | | UNKNOWN | Paladin-only; no source. |
| C40 | TargetDanger levels by affix list | S difficulty.md | none | scored: 2 s expected damage / life above chicken; three enchants named | SL none; SP different | UNKNOWN | SP score is the reusable idea; needs an A/B (not top 10). |
| C41 | Hell avoid affixes below clvl 75 | S planning number | none | no aura or affix skip list (inferred) | SL=SP none | REMOVE | U; also a clvl literal in Go. |
| C42 | death-weight avoid 3.0 | U | none | none | | REMOVE | U. |
| C43 | avoid champion groups below a level | U | none | none | | REMOVE | U. |
| C44 | immune pack skip | S | per-build immunity skip list (Hell Paladin magic, Druid fire early, Sorc cold builds) | per-build skip list | SL=SP shape | ADOPT-PRIOR-ART | Their per-build lists as data. |
| C45 | named monster rules (Finger Mage, Megademon6 ...) | U (megademon6 V) | none | non-unique dropped after 15 attacks | | UNKNOWN | Mostly U; SP's 15-attack drop is a different rule. |
| C46 | affix plan rules (LE spacing, Mana Burn) | V/R | none | LE skip for a teleporting Sorc with light resist < 75; MB/LE/FE within 10 = danger | partial | UNKNOWN | Needs a Hell-ish cell. |
| C48 | EntryGate (= B30) | S | | | | ADOPT-PRIOR-ART | As B30. |
| C49 | LevelGapOK margin 2/5/8, Hell 10 | R/U | none | none | SL=SP none | REMOVE | U; Sorceress deaths had a negative gap (S register C), so the gap did not predict them. |
| C50 | Mana Burn watch (leave on empty pool) | R | none | MB within 10 = danger | | REMOVE | U, Hell only. |
| C51 | Hell drink literals 40 / 60, antidotes 2 | R | same lines in every difficulty | same lines | SL=SP | ADOPT-PRIOR-ART | Their one ladder (C04/C05). |
| C53 | recoveryKitGate: Blood Moor/Cold Plains only, trip cap 2 | V G1 spirals | none (empty-belt trip) | none | SL=SP | ADOPT-PRIOR-ART | Not under their rule; 254 kitgate trips in 2722 (V) are its cost. P5. |
| C54 | gearGate risk model | V naked spiral | autoequip | buys starter gear | | KEEP | As B40. |
| C55 | trip on 2 healing; budget 3 / 10 min; 300 gold | U / V budget card | empty belt, clvl 3+, gold > 500, tome | empty column, gold > 1000, clvl > 2 | SL!=SP on gold (500 vs 1000) | ADOPT-PRIOR-ART | SL trigger. P5. |
| C56 | stale-pack area close 10 min | U "a guess" | none | none | | REMOVE | Knob says guess. |
| C57 | minFieldBeltPct 0 (off) | U | | | | KEEP | Off. |
| C60 | spiral ban 4 deaths / 15 min | V shape (G1), numbers user SOFTGATE | none (a death ends the game) | none | SL=SP none | UNKNOWN | Covers the in-field spiral they cannot have (they always restart in town); 34 bans in 2722 (V). Test ban off vs on. |
| C61 | repeat-site ban 30 min, escalating | V G1 + user plan-v2 10.2 | none | none | | KEEP | User-approved death rule; flag for the user. |
| C62 | pause at 8 deaths per hour | U | none | none | | UNKNOWN | Product safety for an unattended idle game; no source either way. |
| C63 | areaIdleSec 60 | V soak idle | | | | KEEP | Measured. |
| C64 | in-field corpse run, retries | V Paladin 2601 nine deaths | Kolbot start-up corpse pick (S, engine) | next game: click the corpse within 20 tiles or in town for 30 s | SL~SP | ADOPT-PRIOR-ART | Their "next game, from town" pick-up; our measured case was a failure of the in-field run. |
| C65 | hardcore: no corpse run, no gold sweep | V ADR | hardcore stops | profile remade | agree | KEEP | ADR rule. |
| C66 | zoneDial | U | | | | UNKNOWN | Board model (A40). |
| C67 | merc revive cap 2/h, stop at 3 deaths/h | U | revive whenever dead in chores (gold rule in engine, U) | revive when gold > 500 + 150 x clvl x sqrt(clvl-1) and > price | SL!=SP | ADOPT-PRIOR-ART | Cap fires 25-142 per run (V); SP formula is concrete. |
| C68 | merc potion 75, leave gap 5 s | S Kolbot | merc potion 75 | 75 | all agree | KEEP | Agrees. |
| C69 | boss rows: Andariel chicken 10/12, retreat 40-50 | V CHEATED | chicken 10 | 10 | chicken agrees | KEEP | Chicken 10 is already their value; other numbers UNKNOWN inside the row. |
| C70 | caster minMaxLife 100 (= A02) | V stall | none | none | | ADOPT-PRIOR-ART | As A02. |
| C71 | route guards (pointer) | | | | | KEEP | Pointer to A20-A26. |
| C72 | Andariel lines (pointer) | | | | | KEEP | Pointer to B08/B09. |
| C-HC | data/modevars/hardcore.json: chicken 45, crowd portal 80, potions 4 ... | S inferred | chicken 60, health 90, rejuv 65, mana 75, no life town trip | chicken 45, health 90, rejuv 65, mana 75, town trip off | SL!=SP on chicken (60 vs 45); ours = SP | ADOPT-PRIOR-ART | Their potion lines; chicken: SL 60 if SL is the source of truth (flag). Shape (mode as data) already matches the one-system rule. |

### 1.4 Register D: town, economy, gear, respec, points, merc, meta

| id | ours | origin | SL | SP | agree | verdict | reason (strength) |
|---|---|---|---|---|---|---|---|
| D1 | strict skill hold | owner 2026-12-07 | Save 0 (no reserve); order by table | first unmet entry; `satisfy` lets later entries start, so default holds (inferred) | SP ~ us | KEEP | User decision; cured a measured off-table spend (seed 2710, V). |
| D2 | stat floor before the table (Sorc Str 12, gear needs, cap 40) | U/V G1 attempt 7 | no stat gate by item requirement | no stat reserve; table order | SL=SP none | ADOPT-PRIOR-ART | Table-exact; the G1 case is a gear-policy artifact (bot could not wear armor), not their rule. |
| D3 | game rule + prerequisite auto-buy | V / U | prerequisites bought early in the table | missing prerequisites taken first | all agree | KEEP | Game rule; both auto-buy. |
| D4 | quest-tagged points | V | | | | KEEP | Game fact plus a fixed order bug. |
| D5 | start skill free level | V | | | | KEEP | Game fact. |
| D6 | the build table is the gate | mixed | SL tables | SP tables | | ADOPT-PRIOR-ART | SL tables as default (user source of truth); see P1 for the Sorceress arms. |
| D7 | respec steps data (1 of 70 enabled) | S | first respec at Pal 19, Druid 24, Ama 25, Necro 26, Sorc 28, Asn 30, Barb 32; second at a named final item | Pal 19, Sorc/Necro/Druid 26, Ama/Barb 30, Asn 32; final at named gear | SL!=SP on 5 of 7 classes | KEEP | Data stays; follow SL levels (flag the SP split). |
| D8 | respec.driver 0 (dark) | U lab reason | respec at the level, needs Den | same | SL=SP | ADOPT-PRIOR-ART | Their central mechanism; dark only for lack of an earned run. P10. |
| D9 | gold respec price model (no reader) | placeholder | free respec only | free only (inferred) | SL=SP | REMOVE | Unwired, and both use the free respec. |
| D10 | points desk, Auto-spend | U product | n/a | n/a | | KEEP | Product; measured runs force auto. |
| D11 | gear milestones by clvl | U | final gear scored 100 000 | final respec on named gear | | UNKNOWN | Endgame only. |
| M1 | repair modes unlock | user | | | | KEEP | Meta, not a gameplay gate. |
| M2 | Gear Sets at clvl 15 | U | | | | KEEP | Meta UI. |
| M3 | info unlocks | U | | | | KEEP | Meta. |
| M4 | vault capacity | user/U | | | | KEEP | Meta. |
| M5 | Pacts | U | | | | KEEP | Meta, opt-in. |
| M6 | ladder runewords off | user ADR 0024 | | | | KEEP | Vanilla baseline (user). |
| M7 | identify policy cain-free | U | Cain or tome identify in chores | Cain or tome; Sorc field ID until Cain | | KEEP | Product policy; measured runs force it. |
| G1 | player decides equipment (product); bot decides in measured runs | user 2026-11-10 | autoequip by tier | autoequip by tier | SL=SP != us (product) | KEEP | User decision; flag: every prior-art gate presumes autoequip (section 2). |
| G2 | equip margin x1.10 + 1 | U | equip when the tier beats the worn one | same | SL=SP | ADOPT-PRIOR-ART | No margin in either; ours U. |
| G3 | hand score weights | U | DynamicTiers weights, resist headroom | DynamicTiers, hardcore weights doubled on some resists | SL~SP | ADOPT-PRIOR-ART | G4 implements the idea. |
| G4 | leveler.gearScore 0 (opt-in) | S idea | resist-capped tier score | tier score | SL=SP | ADOPT-PRIOR-ART | slgear arm B 3 of 3 kills vs 2 counted (n small, UNDECIDED, S). Already on in the -b rows. |
| G5 | usable test | V | engine canEquip | | | KEEP | Game rule. |
| G6 | bad-swap memory | V soaks | | | | KEEP | Measured. |
| G7 | broken item scores 0 | V defence collapse | | | | KEEP | Measured. |
| G8 | vendor gear limits; nothing below clvl 15 | U / V loop | autoequip includes shop | Den prep buys bows, crossbows, belts under clvl 10 with 500 gold | both buy early | UNKNOWN | Our clvl 15 cap cured a measured loop (unwearable armor, V), which G5 now handles; needs an arm. |
| G9 | gear tier fixtures | V | | | | KEEP | Fixture. |
| G10 | resist floors 20/25 (= B31) | U | | | | ADOPT-PRIOR-ART | As B31. |
| G11 | GearGate (= C54) | V | | | | KEEP | As C54. |
| T1 | keep line 300 + 50 x clvl, goldFloor 2000 | U snapshot | stash all gold above clvl x 100 | stash at clvl x 1000 | SL!=SP (10x) | ADOPT-PRIOR-ART | SL (clvl x 100) as source of truth; flag the split. |
| T2 | potions before the first TP scroll | V xpgap economics | tome bought in chores before potions; trips need a tome | no potion buy without a tome | SL=SP: tome first; != us | ADOPT-PRIOR-ART | Ours has an economics measurement (62 % of gold to scrolls), not a death; their tome-first is the precondition of their trip rule. Test inside P5. |
| T3 | trip triggers (2 healing, 50 % column ...) | U | empty belt | empty column | | ADOPT-PRIOR-ART | As C55 (goldfloor: 83 % of trips spent under 30 gold, V register D). |
| T4 | tripMinSpend off | V failed A/B | | | | REMOVE | Proven false (our own A/B); stays off. |
| T5 | mpCap off | V failed A/B | SL buys MP from clvl 2 | | | REMOVE | Proven false; stays off. |
| T6 | repair always | user 2026-12-06 | Normal: always | at or below 40 % if gold covers | SL = us | KEEP | User and SL agree. |
| T7 | supply priority table | user Q5 | | | | UNKNOWN | Shadow-only in the default. |
| T8 | excursion minimums (road 4 healing ...) | U | empty belt | empty column | | ADOPT-PRIOR-ART | As A21. |
| T9 | tome target, scroll keep, rejuv cap 3 | V | tome every pass | rejuv buffer 4 | | KEEP | Measured causes. |
| T10 | sell rules, low gems | S SME | low gold: pick any item worth 10 gold per cell and sell | broke: gold pickit | | ADOPT-PRIOR-ART | SL low-gold loot for the poor hero (the A15 income answer). |
| T11 | identify on demand | S | Cain/tome in chores | Sorc field ID until Cain | | UNKNOWN | Income question, cheap later. |
| T12 | belt purchase clvl 10, column rules | S / V | belt layout per class by clvl | hp, mp, mp, rejuv | | ADOPT-PRIOR-ART | SL layout as data; column rules (V) stay inside it. |
| T13 | merc reserve | V hero14 | | | | KEEP | Measured. |
| T14 | UI retries and timings | V | | | | KEEP | Mechanics. |
| T15 | holdEngaged | V engagefix | | | | KEEP | Measured. |
| R1 | free Rogue first, no paid Act 1 hire | user | first hire in Act 2 | first hire in Act 2 | all agree | KEEP | User and both sources. |
| R2 | revive economics (= C67) | U | | | | ADOPT-PRIOR-ART | As C67. |
| R3 | rehireRatio (dark, unwired) | U | strip the old merc and replace | floor raised to the wanted merc's cost | | UNKNOWN | Unwired. |
| R4 | Act 2 hire, aura per class, gold mult | S user/SME | Prayer temp merc, floor 10 000 | Defiance temp merc, floor ((clvl-1)^2/2) x 7.5 | SL!=SP | ADOPT-PRIOR-ART | SP floor (ours U); aura choice stays ours (Defiance = SP). |
| R5 | merc.goldFarmMaxLevel 17 reroute | WIP commit | none | none | | REMOVE | U; its stated reason ("equals boss.andarielMinLevel") is stale (that knob defaults to 0, the row floor is 11; V docs/knobs.md). |
| R6 | merc gear swap 10 %, potion 75 | U/S | merc tier separate | | | KEEP | Policy (G1); potion 75 agrees. |
| R7 | merc enabled, leave gap 5 s | user | | | | KEEP | User, Kolbot-derived. |
| L1 | tidy | U | | | | KEEP | Mechanical. |
| L2 | trip at 80 % pack | U | | | | UNKNOWN | No source read for pack-full trips. |
| L3 | rejuv cap, belt column kind, charm cells | V | | | | KEEP | Measured/game. |

## 2. Rules they rely on (what an adopted gate presumes)

Adopting one of their numbers without these supports would fail differently. Two of our standing rules collide with them and are named per family: GATES NEVER DEPEND ON DROPS (fixed kits per level; user rule) and HARDCORE AND SOFTCORE ARE ONE SYSTEM with per-mode variables as data only (user rule; `data/modevars/hardcore.json` is the shape).

1. No road, boss or act floors (A01/A02, A04-A12, A23/A24, B01, B07, B09, B25):
   - Their XP comes from the ORDER of an every-game script list (SL: den, bloodraven, tristram, countess, pits, andariel ...; SP inserts Cave, Bishibosh, Treehead, Smith, Jail, Bone Ash with level windows). Level is a by-product of order, not a wait. Ours is an idle area chooser (levelplan, farmband): removing a floor only works if the chooser keeps feeding XP; else the hero walks in earlier and weaker than in theirs. U whether our chooser produces their clvl at their step.
   - A failed script costs a game, not a hero: 5 tries, then the next script, again next game, chicken = leave the game at 10 %, 400 s minimum game. Our continuous session plus area bans (C60/C61) behaves differently after a death.
   - Autoequip from drops and the shop at every chore pass (both). Our product default is player-decides (G1); measured runs force bot-decides, and our gates may not depend on drops: an adopted "no floor" must be proven on the fixed-kit, earned arm, not on lucky drops.
   - Build tables with early vitality (SL Paladin vit 80 first; SL Sorceress energy first, vit 15/20/25/40 interleaved). The faithful SL Sorceress has 51 life at clvl 12 (V sorc-b-slow): SL survives that with no life gate because a death costs a game, not because it has life.
2. Potion and chicken ladder (C01, C04, C05, C10, C11, C16, C51, C-HC):
   - Potions are plentiful: restock every chore pass with a column refilled when two short, per-class pack buffers (SL Sorc 2 healing / 10 mana at clvl 1), potion pickup filtered by difficulty, low-gold junk selling. Drinking at 75-80 % burns more potions: without their income rules (T10, A15) our poor hero empties the belt faster.
   - The 35 % town trip needs a TP tome (both); SP buys no potion without one. Our potions-first order (T2) leaves a clvl 1-4 hero with no tome, so the trip line would not exist for it.
   - Chicken 10 means leave the game and restart in town; ours already leaves the game (V register C C01). Hardcore: SL 60 vs SP 45; per the one-system rule the value lives in modevars only.
3. Kit and trip triggers (A16, A21, B02, C53, C55, T3, T8, T2):
   - Trigger "no healing potion left in the belt" only from clvl 3 with gold above 500 (SL) / 1000 (SP) and a tome; below that they keep fighting. The poor hero's answer is income (low-gold loot, Countess and other repeat farms), not an area restriction. Without T10's low-gold loot rule a pure trigger swap reproduces our Questy poverty (A15).
   - "Fixed kits per level" for gates: the prior-art trip rule is a refill rule, compatible with a fixed kit as the refill target; the gate itself disappears.
4. Andariel at 11 (B09):
   - SP's list before Andariel runs Den (at 8 or 12+), Bishibosh, Blood Raven, Tristram, Treehead, Countess, Smith, Pits, Jail, Bone Ash: the hero arrives with whatever those gave. Walkers follow five fixed points and kill Dark Shamans first; antidote (and thawing) trip at the door when resist < 75; abort inside the script below clvl 12; no merc, life or potion check; a failed kill is retried next game.
   - Our board is an auto-start word; a player's tap is never held (V register B). Lowering 18 to 11 changes only unattended starts; with our retreat rows (B21) on for the Paladin.
5. Den first at clvl 1 (A19): SL relies on Den's whole-level clear at clvl 1 with the starter kit and on leaving Den at once when Corpsefire cannot be hurt; SP relies on the opposite (wait until clvl 8 and 1000 gold). Our kit-less Den death (offline 2026-10-29, S) is under our kit flow.
6. Difficulty cap and resists (B30, B31, B43): their gate runs between games with a difficulty file and the Baal kill; the overlevel override (cap + 2 / + 5) is what prevents the hold our B31 can cause.
7. Respec driver on (D8): needs Den done, the free respec unused, a quit-and-restart after the respec (SP), belt cleared and the next table loaded (SL).
8. Merc (A36, C30, C67, R2, R4): both revive or re-hire from chores every visit and trip to town when the merc dies (SL); SP's affordability formula grows with clvl. Our free-Rogue-first rule (R1) agrees.

## 3. Phase 2: the first 10 changes, ordered by expected benefit x cheapness

Common to all: runs are Earned only with zero writes after the start (`writes after start: 0`); a seed set is registered in `data/seeds/heldout.d/` BEFORE the first run; offline checks first: `d2scenario validate` (with `expect_label`, labelpredict), `go run ./cmd/reachcheck` for any life row, the admission differential for any admission change. Snapshots: the split saves of the earned runs exist on the Mac lab host (`den`, `blood_raven`, `cain`, `countess` per seed; Paladin 2620-2627 on `-b`, Sorceress 2720/2721 `-sorc-a`, 2722 `-sorc-b` `cain` only; V earned-snapshots-2026-12-08) and become `pre.from_save` corpus keys; no `before-andariel` split exists yet. Heavy runs only in the 23:00-07:00 EST window with the capacity check.

| # | gate ids | change | hypothesis | scenario rows, seeds | metric | offline checks now | snapshot to make it fast | risk |
|---|---|---|---|---|---|---|---|---|
| P1 | A02 caster, C70; D6 Sorceress | caster `minMaxLife` 100 removed (prior art: none) | the faithful SL Sorceress reaches Andariel without the 1800-min stall and with no extra road deaths | `level.fresh-andariel-sorc-b` (faithful `sololeveling_sorceress_leveling`) seeds 2720-2727 (registered, `earned13.json`, V) with the floor off; against `level.fresh-andariel-sorc-c` (our `sorceress_leveling_vitfirst`) seeds 2730-2737 with today's floor. The sorc-c seeds are NOT registered on main (V grep of data/seeds/heldout.d): register first | road refusals, game min to clvl 17 and to the kill, deaths in areas 10 and 5, kill yes/no | reachcheck (caster flags of sorc-b disappear), validate expect_label Earned, admission differential | `den` / `blood_raven` split of 2722 or 2720 (clvl 6-9) via `pre.from_save` | a 50-life Sorceress dies to Vile Hunters/Treehead; that is exactly the "proven false" run, so it decides |
| P2 | A01, A02 melee | melee floor 7 / 180 removed | the Paladin enters Dark Wood earlier with no extra deaths | `level.fresh-andariel-a` and `-b`, seeds 2600-2605 (slgear, V) | as P1, plus first-entry clvl | reachcheck (31 melee flags drop to 0), differential | `blood_raven` split of Paladin 2620-2627 | low: Paladin tables reach 121-157 life at clvl 7 (V admission-melee-floor) |
| P3 | B09 (A31) | act gate Andariel to SP: refuse under 11, script abort under 12 | an earned Paladin and Sorceress kill her at the level the plan reaches without extra deaths | from the `countess` split (Paladin clvl 14-15, seeds 2620-2627; Sorceress 2720/2721 clvl 14/16), auto-start on, no taps | kill rate, deaths, chickens per attempt, minutes to kill | validate expect_label; arena machinery for mechanics only | `countess` split exists (V) | real: CHEATED arena had 4/8 at clvl 14 alone (S); NEEDS USER GO (owner rows) |
| P4 | C01, C02, C04, C05, C10, C11, C51 | chicken 10, drink 75, rejuv 40 (Sorc 50), mana 55 (Sorc 65), potion before chicken | fewer deaths and fewer chicken exits per kill at equal gold | A/A then A/B, n = 8 per arm, an arena Andariel cell for mechanics plus one earned row from the `countess` split; both classes | deaths per seed, chicken exits per kill, potions bought per hour | knob range of `combat.chickenPct` must allow 10 (today 15..45, V) | `countess` split | potion burn without income (section 2.2); a chicken at 10 may die on a burst |
| P5 | A16, A21, A22, B02, C53, C55, T2, T3, T8 | trip on "no healing potion in the belt" from clvl 3, gold > 500, tome owned; tome before potions; low-gold junk sale (T10) | fewer town loops, no deadlock, no more deaths | `level.fresh-andariel-a/-b` seeds 2600-2605, plus the potionloop reproduction row (register A) | trips per 100 game min, deadlock count, deaths, gold at 30 game min | none exists for trip rules (needs a Go change and a unit test first) | `den` split | Go change, largest diff; the poor-hero spiral (A15) returns if T10 is left out |
| P6 | A19, B39 | Den floors to SL clvl 1 (knobs `campaign.denMinLevel*` range 1..12, V) | Den at clvl 1-2 costs no deaths and gives the skill point early | `level.fresh-andariel-a` and `-sorc-b`, 60 game min cap, seeds 2600-2605 / 2720-2725 | deaths in Den, game min to Den done | validate | none needed (fresh start is fast) | knob-only, cheapest; SP says the opposite, so the run settles the SL/SP split |
| P7 | A23, A24, B07 | Forgotten Tower floors removed; kit kept | Countess killed at the plan's clvl without extra deaths | from `cain` split, Paladin and Sorceress, 6 seeds | deaths in cellars 3-5, Countess kill | validate | `cain` split | moderate (one G1 incident with an empty belt) |
| P8 | A25, A26, B04, B05, B06 | Smith and Imbue to SP clvl 7 (Barracks 11 needs user go) | Tools of the Trade done earlier; no extra deaths on the Barracks walk | from `blood_raven` or `cain` split, 6 seeds per class | deaths on the walk, quest done, minutes | validate | existing splits | G1 deaths at clvl 12 were on this walk (under our kit, S) |
| P9 | A38 | drop staff <- radament; mirror the SL/SP Act 2 order | Act 2 does not stall on Radament | `level.fresh-act2` seed 2800 (registered) | quest order in the log, stalls | questboard loader test; pending.json check | none | low (data only) |
| P10 | D8, D7 | `respec.driver` 1 for the SL `*_start` tables (Paladin at clvl 19) | the earned Paladin respecs once and still kills Andariel with no spiral | `level.fresh-andariel-b` seeds 2620-2627 from the `countess` split | respec done yes/no, deaths after the respec, kill | `docs/respec-driver.md` offline tests | `countess` split (clvl 14-15, below 19) | the chore never ran on an earned hero (register D) |

Not in the top 10, later: B30/B31/B43 difficulty cap and resists (not reachable before Nightmare), C40 danger score (design work), C60/C61 bans (user rule), A41/B28 autoStart (user), the Act 2 floor removals (A04-A12) which ride P9's Act 2 row once Act 1 changes land.

## 4. Where the registers disagree (with each other, with the data, or with this brief)

1. Two homes for Act 2 floors: `admission.json` vs `act2plan.json` (V): Claw Viper Temple entry 18/20 vs 21; Duriel caster life 220 (admission) vs 150 (act2plan duriel row, register A S); druid life only in act2plan.
2. Den: knobs 3/5 (A19), board legacyFloor 1/2/3 (A39), `NoKitMinLevel` 5 (B39/B47): three numbers for one quest.
3. Smith walk: gate 8 (B04), Barracks 11 (B05/A25), Imbue 20 (B06/A26).
4. Countess: 13, 14, 15, 16 (B07).
5. Andariel: floor 11/10 (B08) vs act gate 18 (B09). The actgates.json `tags.level` text says "the auto-start takes the low end of that range (15-17 Paladin, 16-18 Sorceress)", but the class rows read 18 (V file): the tag no longer describes the value.
6. Radament 16 (campaign) vs 14/16/17 (board); Summoner 24 vs 28 (B27).
7. Resists: `resistgate.go` NM 20 / Hell 25 (B31, G10) vs `readiness.json` `minResist` nm 10 / hell 30 (B29, A40): contradictory values for the same question.
8. Three death counters with different numbers: task Policy MaxDeaths 3 / 90 min (A42), goals MaxDeaths 5 (B42), `bot.pauseDeathsPerHour` 8 (C62).
9. Duplicate ids across registers (same gate, two ids): A18=C21, A19=B39, A20=B38, A23/A24=B07, A25=B05, A26=B06, A28=B50, A29=B01/B02, A30=B08, A31=B09, A35=B36, A02 and A04-A12=B37, A34=B33, A32=B34, B30=C48, B31=G10, C54=G11 (and B40 overlaps), C67=R2, C70=A02, A21=T8 (numbers), C55=T3 (`town.tripMinHPPotions` in both), A40=B29 (dials). The table judges each once and points the duplicate to it.
10. R5 justifies `merc.goldFarmMaxLevel` 17 as "equals boss.andarielMinLevel"; that knob defaults to 0 (row value used, floor 11) per docs/knobs.md (V): stale reason.
11. C01 quotes an SME "Kolbot 30" chicken; both reads give 10 (SL and SP). C04 quotes "Kolbot drinks at 75": matches SL.
12. Register B says the shop sells no antidote before clvl 16 (B10). U: not checked against the game tables in this pass.
13. Sorceress label: register C reads the Sorceress logs as Unverified while the Paladin runs are Earned (V ledger, reason not read); the levelfresh notes say only the gearScore arm can read Earned. Sorceress numbers in section 1 are therefore S at best.
14. The `level.fresh-andariel-sorc-c` notes (levelfresh.json, V) still say "arm B (sorc-c) = trigger.build sololeveling_sorceress_leveling" while its `trigger.build` is `sorceress_leveling_vitfirst`: copied note, stale. And its seeds 2730-2737 are not in `data/seeds/heldout.d` on main (V grep).
15. Prior art against itself: Den (SL 1 vs SP 8), stash line (clvl x 100 vs x 1000), first respec level on 5 of 7 classes, hardcore chicken (60 vs 45), merc aura in Normal (Prayer vs Defiance) and gold floor (10 000 vs formula), drink line (75 vs 80), rejuvenation (40/50 vs 50). Where they split I followed SL (the user's source of truth for builds); a user may prefer SP for gates.
16. A meta point the directive raises: the faithful SL Sorceress (user's source of truth) cannot meet our caster floor until clvl 17 (V 2722), and 14 of 39 REAL reach flags are SL/guide tables failing the melee 180 row (reachtest-triage, S). Our floors contradict the user's own source-of-truth builds, not only the prior-art bots.

## 5. What I could not verify

- Every SL and SP cell is S: taken from the two prior-art reads, which mark their own NOT READ files (SL: cube and runeword overrides, 21 final build files, most class configs; SP: class attack overrides, most per-script routes, six class configs). A "none" there can hide a rule in an unread file.
- SL engine behaviour (Kolbot `AutoSkill`, `Town.needMerc`, `RepairPercent`, corpse pick-up at start) is S in the SL read itself.
- SP `satisfy` semantics (D1 row) are inferred.
- Repo values I checked myself (V): admission.json road rows, act2plan Claw Viper entry 21, actgates.json Andariel rows and tag text, `combat.chickenPct` 25 range 15..45, `combat.drinkLifePct` 55, `combat.drinkManaPct` 25, `campaign.denMinLevel*` 3/5 range 1..12, `merc.goldFarmMaxLevel` 17, `boss.andarielMinLevel` 0, `respec.driver` 0, seeds 2720-2727 registered and 2730-2737 not, the sorc-c row's build and note. Everything else in "ours" and "origin" is S from the registers.
- No run, no log read beyond the registers; the earned-run copies under the cache were not opened (register C counted them).
