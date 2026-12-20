# Act 2 code against SoloLeveling, per quest (2026-12-20)

> status: audit, read-only (lens 2 of the Act 2 audit). No code changed, no run, no game. Owner rule (docs/decisions.md, 2026-12-08 "Progression gates follow proven prior art ... until a measured failure in our own lab proves a gate wrong"; 2026-12-17 standing line on SoloLeveling alignment). Kolbot-family code is GPL-3: ideas only, nothing is copied; behaviour below is restated in our words.

Tags: **V** read in the source at the cited file:line (prior art at commit e938a70 of the SoloLeveling clone, paths under `libs/SoloLeveling/`; ours at origin/main cfa3fa89d). **S** secondary: stated by an existing doc of ours, not re-read in the game. **U** unverified, inference or guess.

Measured records used (all lab runs on a CHEATED setup unless named, so mechanics only, never gate evidence): `docs/probes/act2-cube-amulet-triage-2026-12-13.md`, `act2-summoner-2026-12-13.md`, `act2-duriel-2026-12-13.md`, `act2-maggot-2026-12-14.md`, `act2-rerun-2026-12-14.md`, `act2-sorccube-2026-12-13.md`. There is NO earned (zero setup writes) Act 2 run that finished a quest in these records: `act2-earned-m4-2026-12-10.md` and `m4-act2-status-2026-12-10.md` show both M4 earned runs parked in Act 1 (V, never reached Act 2). So no Act 2 level, potion or resist gate of ours rests on an earned measurement.

## 0. Summary in plain words

1. SoloLeveling has NO character-level, potion, resist or life gate on any Act 2 quest script. Its predicate for cube, radament, amulet, staff, summoner and duriel is only "Act 2 reachable and the quest not done" (V `Functions/Globals.js:261-309`). The one level term in Act 2 is the tomb XP farm, Normal and clvl under 24 (V `Globals.js:297-301`). Every one of our Act 2 level floors (14, 16, 18, 20, 24, 28) and the board `legacyFloor` table is our own number, tagged U in its own file.
2. SoloLeveling retries a failed quest script up to 5 times in a row, with no parking (V `bots/SoloLeveling.js:57-61`; the amulet and staff are also fetched up to 5 times each from `Quest.preReqs`, V `Functions/Quest.js:9-39`). We park the chunk (`questboard.go` parkedBoss, boss-area ban 600 s, and the arrival "crowd-abandon" rule), which the stored runs show turning into multi-hour stalls.
3. Script ORDER: SoloLeveling runs cube, radament, amulet, summoner, tombs, ancienttunnels, staff, duriel (V `Globals.js:17`). Our board offers radament first and locks the Staff chain behind it (V `data/questboard/act2.json`, `requires: radament`), with a knob (`quests.staffNeedsRadament`) to remove the lock. SoloLeveling has no such lock (V `Globals.js:267-284`).
4. Duriel prep: SoloLeveling buys 8 Thawing potions and drinks them at the door town trip, every time (V `Scripts/duriel.js:26-27`). We have no Thawing step: the Duriel encounter row is a disabled stub (V `internal/boss/encounters.json`, "boss": "Duriel", `"enabled": false`) and no code under `internal/bot`, `internal/task` or `internal/boss` buys it (grep, V). That is the one place we are plainly BELOW the prior art, not above it.
5. Summoner floor 28 is the biggest invented gate: SoloLeveling runs the Summoner with no level term, and with Teleport skips its pad walk (V `Scripts/summoner.js:9`); our clvl 28 comes from "SME 2026-11-23, EXP" (U, `act2.go:383`). The Summoner is also NOT optional for Duriel in practice: the Canyon of the Magi has no outdoor neighbour and opens by the Summoner's red portal then its waypoint (V `internal/nav/act2hints.go` header comment, from lab 2026-11-23); SoloLeveling does the same (V `summoner.js:107-121`). Our `requires: summoner` on seven_tombs is therefore right, but the board labels it `kind: optional`.

## 1. Script order and global rules

| aspect | SoloLeveling | ours | difference / flag |
|---|---|---|---|
| Act 2 order | cube, radament, amulet, summoner, tombs, ancienttunnels, staff, duriel (V `Globals.js:17`) | campaign: merc, radament, cube, viper, shaft, staff, arcane, summoner, duriel, hop (V `internal/task/act2_campaign.go:18-33`); board: radament first, staff chain after it, summoner before seven_tombs (V `data/questboard/act2.json`) | order differs (cube first vs radament first; staff pieces before Summoner vs after). Ours = OUR invention, no measured failure for the order itself. FLAG |
| predicate per script | one clause: Act 2 reachable and not done (V `Globals.js:261-309`) | clvl floor + risk "readiness" margin + admission floors (level, life, kit) + `legacyFloor` | extra gates are ours. FLAG each below |
| retry | up to 5 calls per script in a row, then next script (V `bots/SoloLeveling.js:57-61`) | step retry in the task executor, then park; parked boss area is kept out of leveling picks (S `questboard.go:213-240`) | different; park loops are measured (see section 8) |
| between scripts | `Town.townTasks()` first: heal, identify, buy potions, repair, revive merc, hire merc (V `Functions/TownOverrides.js:28-60`) | town chores on need, `StepChores` inserted on a Resource fault (V `act2.go:401`) | similar spirit; ours fires only on a fault |
| tomb XP farm | Normal and clvl under 24: clear each of the 7 tombs in turn with a town trip after each (V `Scripts/tombs.js:11-44`, `Globals.js:297`) | `act2plan.json` slices for open fields, tombs gated by admission row `act2_tombs` minLevel 24/26 and life 220/150 (V `admission.json:19`) | SoloLeveling farms tombs UNDER 24; we forbid tombs under 24. Opposite direction. FLAG, no measured failure |

## 2. Radament

| | SoloLeveling | ours |
|---|---|---|
| route | waypoint Sewers 2 (48) (activate on first visit), exit to Sewers 3 (49), walk to preset object 355, kill Radament, pick up, talk to Atma, `unfinishedQuests` reads the skill book (V `Scripts/radament.js:12-31`, `TownOverrides.js:559-590`) | Atma talk (optional), waypoint 48, travel to 49, kill (8 min budget), pick Book, read, open Horadric Scroll chest, home, Atma reward, then Cain reads the scroll (V `internal/task/act2.go:208-234`; boss script `internal/boss/act2.go:66-79`) |
| level gate | none | task gate clvl 14 (`act2.go:225`); campaign 16 (`act2_campaign.go:21`, "his monster level, V"); admission `act2_sewers` melee 14 / caster 16, life 120/130 (`admission.json:12`, U "needs seed set"); boss script MinLevel 16/45/70 (`boss/act2.go:74`, comment says "UNVERIFIED/WRONG BASIS") |
| potions / merc / TP | town chores before the script, merc watch on, no extra | `kit` healing 2 portal 1 (admission row) |
| retry | 5 calls (V) | kill budget 8 min then step fault; no repeat cap found (U) |
| Cain scroll | not done at all in the script (V: no Cain call in radament.js; `cainID` only identifies, `TownOverrides.js:155`) | extra Cain talk step (`act2.go:220`), U that it matters |

Differences that are OUR invention without a measured failure (FLAG): all four gates (14, 16, 14/16 life 120/130, 16 boss floor); the Cain step; the Staff lock on Radament (section 3). Measured: drill.act2.radament.stepexec Sorceress GREEN 3/3 (V `act2-rerun-2026-12-14.md`, CHEATED), so the step code works; the gate numbers are untested. The boss script itself flags the 16/45/70 floors as a wrong basis.

## 3. Cube (Horadric Cube)

| | SoloLeveling | ours |
|---|---|---|
| route | waypoint Halls of the Dead 2 (57), exit to Halls 3 (60), preset chest 354, hold the spot 30 yards for 3 s (`securePosition`), open the chest, pick the cube, stash it (V `Scripts/cube.js:12-25`) | `a2fetch(QCube, 57, 60, "", "Horadric Cube chest", ...)`: waypoint, travel with stall recovery (teleport hop then clear), open-and-take, home (V `act2.go:237-251, 280-282`) |
| gate | none; it is the FIRST Act 2 script, Act 2 reachable is enough (V `Globals.js:261`). Kolbot-SoloPlay holds a Sorceress back to clvl 18 for Teleport (S `docs/research/priorart/sololeveling-act2-5-paths-2026-12-07.md` row 1; not SoloLeveling) | clvl 16 (`act2.go:281`, `act2_campaign.go:23`); admission `act2_halls_of_the_dead` melee 20 / caster 22, life 160/90 (`admission.json:13`) |
| guard handling | clear the arrival area first (securePosition) | optional guard step absent for the cube; the arrival "crowd" rule (`internal/combat/arrival.go`, admission.json "arrival" crowdN 14, V `admission.json:42`) abandons the walk |
| order | before Radament | after Radament, as a chunk of the staff quest |

Measured (V): drill.act2.cube RED on 12-12 because the arrival crowd rule fired in Halls of the Dead 2 ("crowd-abandon crowd 17", then the area skipped 600 s); last GREEN 11-25, BEFORE the rule (V `act2-cube-amulet-triage-2026-12-13.md`). Sorceress cube GREEN after the knob and the `wpHub` fix (V `act2-sorccube-2026-12-13.md`, `act2-rerun-2026-12-14.md`). So the crowd rule IS a measured source of failure here, and it is OUR addition (docs: act2temple, 2026-11-26). Level 16 and the admission 20/22 floors are not measured (FLAG: the admission floor 20/22 is stricter than the task floor 16, so the effective floor is the higher number, U which one the live bot applies).

## 4. Amulet of the Viper (Tainted Sun)

| | SoloLeveling | ours |
|---|---|---|
| route | waypoint Lost City (44), exits through Valley of Snakes to Claw Viper Temple 1 then 2 (45, 58, 61), cast precast twice, for non-sorceress or low-level sorceress four fixed temple waypoints to a point beside the altar, open object 149 (altar), pick, Drognan, stash (V `Scripts/amulet.js:12-35`) | `a2fetch(QViper, 44, 61, "Fangskin", "taintedsunaltar", ...)`: waypoint 44, travel to 61, optional Fangskin kill (6 min), open altar, pick (V `act2.go:286-288`) |
| gate | `!me.amulet && !me.staff && !staffquest` (V `Globals.js:279`); no level | clvl 18 (`act2.go:287`, campaign), admission `act2_claw_viper_temple` melee 18 / caster 20, life 180/100 (`admission.json:14`) |
| Fangskin | not hunted; reaches the altar by fixed points | explicit boss kill step, optional |
| Drognan | talks to Drognan after pickup | no Drognan step in the viper nodes (U whether the game needs it; Quest word read by the pack proxy) |

Measured (V): drill.act2.amulet Paladin RED 0/3 on 11-25 BEFORE the arrival rule (hero died in the temple), and since 11-26 the arrival rule bounces it ("crowd-abandon crowd 20", `act2-cube-amulet-triage-2026-12-13.md`); the Sorceress was GREEN with the knob (V `act2-rerun-2026-12-14.md`). The temple crowd (19 to 21 hostiles within 12 s, V `admission.json:42` evidence_ref) is a measured fact about the area; our reaction to it (abandon the walk, ban the area 600 s) is ours. SoloLeveling's four fixed temple waypoints are the SL answer to the same crowd and we have no equivalent. FLAG: `Fangskin` kill (ours) vs fixed path (theirs), no measured preference.

## 5. Staff of Kings (shaft) and the staff assembly

| | SoloLeveling | ours |
|---|---|---|
| route | waypoint Far Oasis (43), exits 62, 63, 64 (Maggot Lair), preset chest 356, pick the shaft, stash (V `Scripts/staff.js:12-27`) | `a2fetch(QShaft, 43, 64, "", "Staff of Kings chest", ...)` (V `act2.go:291-293`) |
| gate | `!me.shaft && !me.staff && !staffquest` (V `Globals.js:273`) | clvl 18; admission `act2_maggot_lair` 20/22, life 160/90 |
| assemble | `Quest.cubeItems(91, 92, 521)`: town, chores, stash, empty the cube, put the three items, transmute, up to a 5 s loop (V `Quest.js:85-150`), invoked at the start of duriel.js (V `duriel.js:9`) | `staffAssembleStep`: town only, Cube capability, transmute shaft + amulet (V `act2.go:297-323`); gate clvl 20 for the Canyon (`act2.go:337`) |
| fetch retry | `Quest.preReqs` calls each fetch script up to 5 times (V `Quest.js:9-39`) | none; the chunk parks |

Measured (V): shaft Sorceress RED 0/3 (Maggot Lair 62/63 bounce loop, 796 bounces, until the 60 min budget) on `act2-rerun-2026-12-14.md`; root cause a nav pocket-door bug, fixed in `internal/nav/exit.go` `openPocketDoor` (V `act2-maggot-2026-12-14.md`, offline test; live GREEN claimed there). Paladin shaft GREEN 3/3. Not a gate difference. The bounce-breaker "skip 63" (ours) made the loop endless because the step needed 64; SoloLeveling has no skip logic.

## 6. Summoner (and the Arcane Sanctuary)

| | SoloLeveling | ours |
|---|---|---|
| route | waypoint Arcane Sanctuary (74), precast, if the character has no Teleport skill walk the telepad layout (four fixed layouts by the preset position, V `Scripts/summoner.js:8-69`), walk to preset 357 offset (-3,-3), `Attack.clear(15, 0, 250)` (kills class 250), touch journal until the red portal to the Canyon (46) appears, take it, activate waypoint 46, leave by waypoint (V `summoner.js:71-122`) | board chunk `summoner`: waypoint 74, travel (with stall recovery), kill, journal, home, Atma "thanks" talk (V `act2.go:375-390`); boss script walks to the journal preset offset (-3,-3) (V `boss/act2.go:90-105`, same offset, S "prior-art 02") |
| Cellar / portal | not needed when using the waypoint (V `summoner.js:75-79`, uses waypoint 74 directly) | `arcane_sanctuary` chunk: Drognan, Jerhyn talks (optional), Cellar waypoint 52, Palace Cellar 3, portal object (V `act2.go:356-371`); `requires` is act1_done |
| gate | none (V `Globals.js:291`) | clvl 28 without Teleport, "SME 2026-11-23, EXP" (`act2.go:383`, U); board legacyFloor 28/28/29 (V `act2.json`); admission `act2_arcane_sanctuary` 20/22, life 220/150; campaign 24 (`act2_campaign.go:29-30`); boss MinLevel 24/50/70 |
| pads | pad walk by layout | `nav.GoTo` uses a pad hop when a seam walk is stuck (S `act2-summoner-2026-12-13.md`, fix 3); whether the full pad route exists is U |
| journal / failure | journal clicked in a loop until the portal exists, retry once on a failed walk, return false on a failed kill (V `summoner.js:84-114`) | optional journal step; step budget 12 min |

Measured (V, CHEATED, mechanics): Paladin and Sorceress `drill.act2.summoner.stepexec` GREEN 3/3 after the fixes of 12-13 (Teleport mana kit, `gotoAnchor` re-issue, pad on stuck walk). Before them RED 0/3 for nav reasons (Teleport mana 4/35, 120 s walk cap, diagonal seams), not for level reasons. No record measures the clvl 28 gate; it is SME judgment. FLAG, strongest flag in this doc: the summoner floor is 28 but Duriel's is 24, and the Summoner is a prerequisite of Duriel on our board (`requires: summoner`), so a hero cannot do Duriel at 24 through the board without clearing a 28-floor quest first; SoloLeveling has no such inversion. The ordering of floors inside our chain is incoherent (U, but arithmetic).

## 7. Duriel and the Seven Tombs

| | SoloLeveling | ours |
|---|---|---|
| prep | `Quest.preReqs` (fetch amulet and shaft up to 5 tries each), `cubeItems` to make the staff, town tasks, precast (V `Scripts/duriel.js:8-20`) | campaign order places the staff before (`act2.go:328-340`); board splits Staff and Seven Tombs (V `act2.go:407-409`) |
| walk to the right tomb | waypoint 46, exit chosen by `getRoom().correcttomb` (the engine tells it) (V `duriel.js:21`) | tomb scan over areas 66..72 by object 152, budget 10 min, "a tomb scan walks up to seven tomb levels" (V `act2.go:333, 416`) |
| clear and place | walk to preset 152, `securePosition` radius 30 for 3 s (clear around the orifice, extended in Hell), place the staff (V `duriel.js:22-24`, `Quest.js:120-170`) | place step; combat in the tomb is the general fight; thin potion kit kills the hero before the orifice (V `act2-duriel-2026-12-13.md`, run 20261213-151808, "died in tomb 66") |
| potions at the door | go home, `Town.doChores`, BUY 8 Thawing and drink, portal back, wait for the lair door object (V `duriel.js:25-34`) | `ready`: clvl 24 (waived under `TryActive`), `w.Potions >= 4` (`minPotions`, `steps.go:161`), else StepChores (V `act2.go:396-403`); no Thawing purchase, encounter row disabled |
| kill | `Attack.kill("Duriel")` | boss script: kite between two points, step away from cold aura, NoPotionLowLife 35, 15 min, kite range 8 (V `boss/act2.go:118-133`), aura reach 7 "U" (comment) |
| after | Tyrael talk through a hardcoded walk, then Jerhyn, then change act (V `duriel.js:43-53`, `Quest.js:172-210`) | Tyrael talk step, home, Jerhyn, Meshif (V `act2.go:418-445`) |
| gate | none (V `Globals.js:303`) | clvl 24 (U `act2.go:397`); caster admission 26; life 220 (melee) / 220 (caster) in `act2_duriel_lair` (S necro SME delta) |

Measured (V, CHEATED): Duriel killed in 2 of 4 judged Paladin runs and 3 of 3 Sorceress runs (`act2-duriel-2026-12-13.md`); the failures were before the fight (Lut Gholein stall, tomb scan 140 s still, Tyrael not listed after the kill on one binary), never the level gate. The hero in those runs had 6000 life (CHEATED kit), so the fight says nothing about clvl 24 or life 220. The cold-aura step-away and kite are measured fixes of our own (`durielaura`, 2026-12-12) with no SoloLeveling counterpart; SoloLeveling relies on Thawing potions instead. FLAG: no Thawing, no reconciliation of the two approaches; the disabled encounter stub is the place for it.

## 8. Gates and cross-cutting behaviour

| item | SoloLeveling | ours | flag |
|---|---|---|---|
| potions | belt hp, mp, mp, rv (V `config/Sorceress.SoloLeveling.js:111`); UseHP 90/75, UseMercHP 75 (V lines 105-108), buys potions in `townTasks` (V `TownOverrides.js:40`) | `kit` healing 2 portal 1 in admission rows (I, "same as the admission road rows"); Duriel Ready needs 4 potions | numbers ours, no measurement; FLAG minor |
| resist | no Act 2 resist gate; resist is read only to leave a difficulty (V `Globals.js:420-460`) | none in Act 2 either (V `leveler/resistgate.go` is for Nightmare/Hell entry) | aligned |
| merc | hire at Act 2 Greiz: a temporary Prayer merc in Normal, replace at the wanted difficulty, requires gold 10000 Normal (V `Mercenary.js:51-130`); Merc watch on, UseMercHP 75 | hire Defiance by default, from clvl 12 (`act2plan.json` hireFromClvl 12), `HireMerc` after price check, stand-in drill (V `act2.go:450-487`; `act2plan.json`) | aura and price rule differ; the aura choice is a build detail; hire gold floor (ours: the real price, theirs: 10000) differs, no measured failure for either |
| town portal | town trips by TownCheck (tome of town portal), `Town.goToTown()` between scripts (V `Sorceress...js:68`, `bots/SoloLeveling.js:41`) | portal source needed for the town-portal hop (S `act2-duriel-2026-12-13.md`) | aligned in spirit |
| chicken / retreat | LifeChicken 60 for hardcore, 10 for softcore (playertype) (V `Sorceress...js:98`) | boss retreat rows per encounter, Duriel stub disabled | not compared |
| arrival crowd | none | `crowdN 14 / radius 8 / 60 s / 100%` bounce (V `admission.json:42`) | OUR invention with a measured failure on cube and amulet (section 3 and 4) |
| waypoint use | `Pather.getWP` / `useWaypoint` everywhere, Canyon waypoint activated from the summoner portal (V) | waypoint steps plus `wpHub` fallback, `townHopForWaypoint` (S goal.go:1563-1592) | fixes of ours for measured stalls, fine |

## 9. Ranked candidate cards (at most 6)

1. **act2sololevel-gates: drop the invented Act 2 level floors to SoloLeveling's (none) until an earned run fails.** Owns: `internal/task/act2.go`, `internal/task/act2_campaign.go`, `data/questboard/act2.json` (legacyFloor), `internal/plandata/admission.json` Act 2 rows. Why: sections 2 to 7: 14/16/18/20/24/28 are all U or "SME EXP"; SoloLeveling has none; the owner rule says follow prior art unless proven bad. Lane: bot. Risk: a hero walking into Sewers at clvl 8 dies; keep the life/kit floors as the safety, drop only the level floors, run it as a knob default-1 first (docs/process/dark-launch.md).
2. **act2summoner-floor: fix the Summoner 28 vs Duriel 24 inversion.** Owns: `internal/task/act2.go` (summonerNodes gate), `data/questboard/act2.json`. Why: section 6, the chain demands a higher level for the prerequisite than for the goal; SoloLeveling has no gate, our Summoner bare-spawn life is 82 (V `boss/act2.go:80-85` comment, decomp60), so 28 is unsupported. Cheapest card, one number.
3. **act2thawing: Duriel Thawing prep at the lair door (enable the Duriel encounter row).** Owns: `internal/boss/encounters.json` (Duriel row), `internal/boss/cure*.go`, `internal/town` purchase wiring if needed. Why: section 7, SoloLeveling buys 8 Thawing and drinks before the fight; we have a disabled stub and no purchase. This is data-first (build-flexibility rule: one row, class-independent). Lane: bot.
4. **act2retry5: retry a failed Act 2 quest script up to 5 times before parking, as SoloLeveling does.** Owns: `internal/bot/questboard.go` park policy for chunks with `risk: routine` on Act 2 ids only. Why: sections 1, 3 to 5: the measured stalls (cube bounce, shaft 63 bounce, amulet wander to the budget) all came from a park/skip without a retry-in-place; the SL pattern is retry the same script. Lane: bot. Needs a test on two builds.
5. **act2arrivalrow: scope the arrival crowd rule off for quest chunks in Act 2 (cube, amulet) and give amulet a fixed-path option.** Owns: `internal/combat/arrival.go`, `internal/plandata/admission.json` ("arrival"), `data/stepgrounds` rows already using `combat.arrivalRowOff`. Why: section 3 and 4: the rule is ours, measured to break cube and amulet (V `act2-cube-amulet-triage-2026-12-13.md`); SoloLeveling walks fixed points through the temple instead. Lane: bot, needs an earned run to judge.
6. **act2tombfarm: tomb farm direction.** Owns: `internal/plandata/act2plan.json`, `admission.json` row `act2_tombs`. Why: section 1: SoloLeveling farms tombs in Normal while clvl is under 24 (V `Globals.js:297`); we gate tombs at 24/26 and up, the opposite. Card should decide with the SME and one earned run which of the two is right; lowest priority.

Not carded (from this lens): the Cain talk after Radament (U, harmless), merc aura (build data), the Duriel kite and aura step-away (measured, ours is a fix). The lock of the Staff on Radament has a knob already (`quests.staffNeedsRadament`) and an earned treatment row (`level.fresh-act2-nostaffx`, `act2-earned-m4-2026-12-10.md`); that decision belongs to the owner after those runs, not to a new card.

## Not looked at

Kolbot-SoloPlay's per-script conditions beyond the summary in `docs/research/priorart/sololeveling-act2-5-paths-2026-12-07.md` (that doc covers them; only SoloLeveling lines were re-read here). Monster stats and the Nightmare/Hell rows of Act 2. The live bot's effective floor when task and admission floors disagree (the stricter wins in `internal/admit`, U not traced).
