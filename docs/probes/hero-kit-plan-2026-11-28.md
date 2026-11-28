# Hero kits for the dark ledger, 2026-11-28 (reviewer, branch agent/herokit)

> status: current. Plan only: nothing was built, flipped, cloned or written to a sandbox; sandbox logs and folders were read read-only. Consumer: the coordinator's dark-queue work and the owner idea of 2026-11-28 (cloned or wholesale-created heroes in sandboxes). Nothing here is verified live.

Tags: V = read in the repo or run today (how is named), S = another doc says so, I = inferred, U = unverified.

Sources (V): `python3 -I tools/darklaunch/report.py` (17 open rows, 0 overdue, 5 by design), `python3 tools/flip/flip.py status`, `data/darklaunch/*.json` (43 files), docs/probes/ledger-review-2026-11-28.md, graduations-2026-11-28.md, evidence-logs-2026-11-28.md, autoalloc-lab-2026-11-28.md, lab-night-results-2026-11-28c.md, dark-queue-final-2026-11-27.md, test-characters.md, docs/ops/save-backups.md, docs/process/proving-ground.md, `tools/ab/prep/main.go`, the ops tool `tools/play-sandbox/new.sh`, and the last `tick` and `minute` lines plus the save and backup folders of the five play sandboxes (read with `docker exec ... grep/ls` at about 11:10 EST).

## 1. Verdict in five lines

1. Three kits are worth building, and only ONE of them is cheap and clean: a played clone of the clvl 19 Paladin. It is the only kit whose results count as behaviour evidence.
2. Of 30 rows that still wait for evidence, kits help 14: they can close 3 (`bot.cubeJobs`, `bot.checkpointEnable`, `bot.portalGuard`), unblock 11, and do nothing for 16.
3. The main blocker of the ledger is not heroes. 12 of the 30 rows wait for code, a scenario fix, a fork change or an owner word first (section 4, column "first blocker"). A kit built before that is an idle sandbox.
4. Wholesale creation already exists and is in daily use: it is the Proving Ground `pre` block and `tools/ab/prep` (V). The new part of the owner idea is only "put that save into a long-running play sandbox". That is worth it for exactly two things: Act 2 state and Nightmare eligibility, which no played hero will reach in 14 days (I, section 2).
5. One correction to the brief: `cmd/d2cheat` is the tool of the Wine path. The sandboxes run the managed d2d, whose image has no lab verbs (V test-characters.md, Doofer row). A created sandbox hero is therefore made on a LAB slot with ledgered lab verbs, saved, and its save set is copied into a fresh volume. No sandbox ever gets a write tool; `writes after start: 0` holds by construction.

## 2. What the sandboxes have today (V unless tagged)

| sandbox (hero) | class, table | clvl | where | gold pack / stash | merc | deaths | save backups (valid sets) | cost now |
|---|---|---|---|---|---|---|---|---|
| `d2play-20261108` (Doofer) | Paladin, `paladin-normal30-v2` | 19 | Act 1, Cave Level 2, levelling to 20 | 1,557 / 268,123 | alive, level 18 | 0 in the window | 8 | 0.43 core, 1.26 GiB, 220 MB volume |
| `d2play-20261125q` (Questy, fresh today) | Paladin, same table | 8 | Act 1, Cold Plains | 615 / 278 | U | 0 | 0 (no `savebackups` sets: I, the container runs an image older than card savesafe) | 0.38 core, 0.86 GiB |
| `d2play-20261128-sorc` (Sorbox) | Sorceress, `sorceress_normal30` | 6 | Act 1, town | 660 / 1,380 | none (gold farm for the hire) | 1 | 12 | 0.26 core, 0.71 GiB, 172 MB |
| `d2play-20261128-necro` (Necbox) | Necromancer, `necromancer_summoner_normal30` | 7 | Act 1, Cold Plains | 580 / 0 | none | 1 | 12 | 0.28 core, 0.76 GiB, 171 MB |
| `d2play-20261128-pal2` (Palbox) | Paladin, same table as Doofer | 6 | Act 1, Blood Moor | 50 / 0 | none | 0 | 11 | 0.37 core, 0.74 GiB, 92 MB |

Worker host at the same moment: 16 cores, load 4 to 14, 30 GiB memory available, 134 GB free on the system disk (93 percent used). A sandbox is capped at 2 cores and 3 GiB (`new.sh` defaults) and uses about a third of a core and under 1.3 GiB. So capacity is NOT the limit for three more sandboxes (about 1.2 cores, 3 GiB, under 1 GB disk); `tools/capacity.sh --add 1` still has to say yes per kit.

Pace, the fact that drives everything below (V, I): Doofer was created on 2026-11-15 and is clvl 19 in Act 1 thirteen days later. The fresh class smoke of lab night c reached clvl 10 to 16 in 580 to 700 virtual minutes. No played hero will stand in Act 2 with the cube, or be Nightmare eligible, inside 14 days (I). Rows that need those states can only be reached by a created hero or a lab drill.

Two things the table shows that are not about kits:
- Three of the five heroes are Paladins on one table. Class coverage for behaviour evidence is thin: Sorceress and Necromancer are at clvl 6 to 7, the other four classes have no sandbox.
- Questy has no backup set. It cannot be a clone source until its image carries savesafe (section 6).

## 3. Provenance: what a kit may prove

Rules read (V): the PROVENANCE RULE of the private rules and the header rows of docs/probes/test-characters.md.

| class of hero | how made | may serve as |
|---|---|---|
| played | created normally, zero setup writes (all five sandboxes today) | any evidence |
| **played-clone** | byte copy of a validated backup set of a played hero plus its bot state, zero writes | any evidence, with two limits (below) |
| **cheated-mechanics** | any setup write (level, stats, items, gold, quest words, waypoints, placement) before the start; zero gameplay writes after | MECHANICS only: does it load, does the rule fire, does the chore produce the item, does the reader return the value. NEVER game behaviour, balance, parity, pace, survival or any tuning or design decision |

Limits of a played clone (I, my reading; the rule text does not mention clones, so the owner should confirm line 1):
1. A clone is NOT cheated: no value in it was written by a tool. It must still be recorded in test-characters.md (source hero, backup set time, date, "0 writes, clone").
2. Two clones of one hero are ONE hero for coverage claims ("ran clean on two sandboxes", "two classes"). Same gear, same build, same history. They are a paired comparison, not two samples.
3. A clone that later receives any setup write becomes cheated-mechanics from that moment.

The split used per row in section 4:
- **mechanics** criteria: "drill green", "scenario green", "the read finds the object", "census matches the fork read", "the line shows". The lab already closes such criteria on cheated heroes (V: the five `points.autoalloc-*` runs are all `pre.hero_profile banked`, and the owner go followed). A created hero can CLOSE these.
- **behaviour** criteria: "24 h watch with no hard breach", "invariants do not rise", "no stuck regressions", "A/B passes", "shadow agrees over a night", anything about deaths, yield, pace or a threshold. A created hero can only UNBLOCK these (show the feature runs, so a played hero's later window means something); it cannot close them.
- One documented exception exists and should not be widened: the survival and zone A/B runs use clvl 12 prepared heroes as "relative A/B only" (V test-characters.md, SaHero rows). That is a tuning decision taken on cheated heroes by an explicit harness design. A sandbox kit is not that harness.

## 4. Every row: state needed, who can supply it, verdict

Rows judged: the 17 open rows and the 13 rows that are `enabled` or on trial with criteria not met (`farmReset` is met and left out). Kit ids are defined in section 5. "close" = the kit can satisfy the criteria text; "unblock" = it can show the feature running, the criteria still need something else; "no help" = more heroes change nothing.

### 4.1 Open rows (17)

| row | criteria ask for | hero state needed | have it today? | first blocker | clone / created / lab only | kit, effect |
|---|---|---|---|---|---|---|
| `bot.cubeJobs` | mechanics (one gem and one rune upgrade) | any class, Horadric Cube owned (Act 2), 3 equal gems and 3 equal runes in the stash, 15 min | no (no hero has the cube) | no scenario, no success log line (V ledger review 3.2) | created or lab scenario; a clone cannot (no cube) | K2, **close** after the log line exists. A lab scenario `town.cube-upgrade` closes it as well and is cheaper: prefer the scenario, use K2 for the "live" word of the criteria |
| `loot.rulesEngine` | behaviour (replay no worse on recorded drops) + owner go | any hero that sees drops, a night of `loot shadow:` lines | yes, all five | replay tool not built; owner go | none needed | **no help**. More heroes add drop variety only; Doofer's 25k kills are already more drops than anyone has reviewed |
| `bot.zoneModel` | behaviour (A/B harness passes) | the harness's own prepared pairs, per class | n/a | measured FAIL for the Sorceress, card zonek (TASK-1135) | lab only | **no help**. A sandbox hero, cloned or created, is not a harness pair. A played Sorceress clone at clvl 12+ would be a useful sanity read later, not a criterion |
| `input.planner` | mechanics (live skill-select drill, 2 classes) | two classes with at least two bound skills, 10 min each | yes (Doofer, Sorbox, Necbox) | the two `input.*` scenarios have no recorded run | lab scenario, then any sandbox | K1 unblock (a window on the clone instead of on Doofer); not needed to close |
| `bot.arbiterShadow` | behaviour (outcome rule on replays; family on a sandbox, 24 h) | any played hero, 24 h | yes | one lab rerun after the filler fix; unwatched window | played only | K1 **unblock**: a clean, single-purpose window. A created hero cannot close a 24 h watch |
| `agency.planner` | mode 1 log only; mode 2 owner go, then scenario, then 24 h watch (behaviour) | any played hero that fights, 2 h for mode 1 | yes | nobody flipped mode 1; owner go for mode 2 | played | K1 unblock (paired: Doofer off, clone mode 1). Not needed |
| `quests.layoutRead` | mechanics (objects found by the read in 3 areas) | hero able to enter Dark Wood, Stony Field, Tower Cellar 5; clvl 12 to 18; or a placed lab hero | Doofer yes | the three-area drill is not written; the sandbox image may lack `debug levelmap` (U, fork requests B1) | lab drill closes it; a clone gives the in-play read | K1 unblock, only if the image has the verb. Check `caps` before building for this row |
| `input.hotkeyMap` | mechanics (hotkey drill) after `input.planner` | as `input.planner` | yes | depends on `input.planner`; may never run on the fork (U) | lab | **no help** |
| `ui.managementFast` | mechanics (live check of equip, drop, stash from the viewer) | hero with spare gear in the pack and vault records, in town and in the field, 20 min, a person or an API driver | Doofer yes (real stock) | no recorded `manage.*` run | clone is ideal: the live check moves and drops real items | K1 **unblock, nearly close**: do the live check on the clone so a wrong drop costs nothing |
| `nav.warpRead` | mechanics (warp drill, 5 areas) | lab drill hero | n/a | TASK-1102 (`nav.barracks-return` red in every arm) | lab only | **no help** |
| `nav.fullGrid` | behaviour-like (A/B, no stuck regressions) | lab drill hero, 3 seeds | n/a | same, plus the hop 33-34 rise | lab only | **no help** |
| `agency.autoAlloc` | owner go; build-lock drill green (mechanics) | banked points; any class | drill green (V autoalloc-lab), on trial on three sandboxes | owner | none | **no help**: done but for the owner's close |
| `combat.minionRead` | mechanics (census equals the fork read) | Necromancer with skeletons (clvl 4+), Druid with a pet (clvl 6 Raven or 16 Oak Sage); 30 min | Necbox yes (clvl 7, tick facts `army=0`); Druid no | census assertion or log line not built | Necbox (played) once the code exists; Druid by lab scenario | **no help** from a kit. A Druid sandbox would be a sixth fresh hero, not a kit |
| `items.advisor` | SME review per class on a REAL stock (behaviour: advice quality) | per class, a played hero with a varied stock | Doofer only; the other classes have clvl 6 stocks | stock gatherer not wired | played only: a created stock is not "real", an SME verdict on it is a design decision on cheated data | K1 no gain over Doofer. **no help** for the other classes; time is the only supply |
| `combat.deliveryUpkeep` | mode 1 shadow night (behaviour) + scenario for Sorceress and Barbarian (mechanics) + 24 h watch | a buff-using hero per class: Sorceress clvl 6+ (Frozen Armor), Barbarian with shouts | Sorbox soon; Paladin runs mode 2 already | scenario `combat.buffs-stay-up` does not exist | lab scenario for the mechanics half; played for the watch | K2 unblock (a Sorceress with armour, Enchant and a full mana pool shows the upkeep lines the clvl 6 hero barely produces); cannot close |
| `bot.diffReadyV2` | mechanics (Baal word reads Done after the kill; ready line) + an owner-go verb + a WEEK on a sandbox with the hop by hand | Nightmare-eligible hero: Normal Baal killed, clvl about 40 | no, and not in 14 days | owner-go verb not built; fork support for Act 5 and for a second difficulty U | created only | K3 **unblock the mechanics half only**, see the warning in 5.3 |
| `bot.admission` | behaviour (a night of `admission shadow` lines reviewed, then 24 h on one sandbox) | any played hero entering fields; best: a weak one (kit floor, poverty judges fire at low level) | yes: Questy, Sorbox, Necbox, Palbox are exactly the heroes the judges talk about | review item 07 open | played | **no help**: the low-level sandboxes already are the right state |

### 4.2 Enabled or on trial, criteria not met (13)

| row | criteria ask for | hero state needed | have it today? | first blocker | kit, effect |
|---|---|---|---|---|---|
| `bot.checkpointEnable` | mechanics in play (cast healthy, retreat at low life, return after death) | hero farming an area of the checkpoint table (dungeons, Monastery), scrolls, clvl 15+ | Doofer has the level but farms outside the table (V evidence-logs section 1) | none: only the hero's objective | K1 **close**: point the clone at a table area (quest or farm objective by the operator, not a write) and watch for `checkpoint ... to=set`, a retreat and a return. Card ckptlive (TASK-990) |
| `bot.portalGuard` | drill R3 green, or a logged `mode=1` refusal that the hero survives | hero in a fight that goes wrong: low life, monsters adjacent | lab scenario shows `allowed` only | none | K1 **close** by time: a clvl 19 hero in the Monastery meets the case; U how soon. The lab scenario is the faster route to the refusal line |
| `combat.missileDodge` | behaviour of the rule (dodge against fire wall, lightning, hydra; no flail) | hero that meets those missiles: Act 2 onward, or Act 1 Gloam-like placement | no (Act 1 Paladins meet none) | card missilekind (TASK-1136): 0 evidence lines even beside Gloams | K2 **unblock** after TASK-1136; before it the kit shows nothing new |
| `combat.threatDodge` | same family | same; Fallen Shamans suffice | partly (lab green with `kill-shooter` only) | no `dodge` outcome seen yet | K2 unblock; K1 too (shamans in Act 1) |
| `combat.standOK` | drill with a standing Fallen | any Act 1 hero | yes | the scenario makes no stander (class b) | **no help** |
| `combat.deliveryExpect` | review of the mode 1 log, then a drill | Paladin with Zeal (have: 1727 demotions) | yes | nobody reviewed the log | **no help**. A K1 pair (expect 0 against 1) would show whether the demotion changes kills per minute, which is the real question (I) |
| `quests.stepExec` | four scenarios 2 of 3 green (mechanics), then a sandbox watch (behaviour) | hero that runs the ported steps: Cain chain (Act 1, clvl 8 to 15) and Act 2 steps (cube, staff, Summoner, Duriel) | Questy for Cain; nobody for Act 2 | fork: Tyrael's door (TASK-1126); Summoner red | K2 **unblock** the Act 2 half of the watch. It cannot close: Duriel stays blocked in the fork whatever hero stands there |
| `quests.boardSM` | restart drill green, scenario green | hero with a parked chunk | Questy, lab green | flaky wall-clock trigger | **no help** |
| `quests.refusalPark`, `quests.resumeAfterDeaths` | park and resume seen in play | weak hero refused at a quest gate, and one that dies | Questy, Necbox, Sorbox (1 death each) | time | **no help**: the weak fresh heroes are the right state |
| `bot.arbiterControl`, `bot.arbiterFamilies` | outcome rule; owner go per family; 24 h watch (behaviour) | any played hero, 24 h per family | yes | owner go per family; one window per sandbox | K1 unblock: one more window slot, and a pair (control on against off on the same hero) |
| `town.plan` (stage 5) | stage scenario set green | n/a | n/a | `town.plan.one-visit` red (TASK-1108) | **no help** |

### 4.3 No evidence needed

By design (5): `items.ladderRunewords`, `ladder.enabled`, `resource.gearDecisions`, `resource.pointsDecisions`, `town.identifyTome`. Closed, retired or graduated (8): `bot.mercReviveUnverified`, `invdesk.verbs`, `invdesk.instant`, `loot.vault`, `watch.paletteFeed`, `bot.tickLogSec`, `resource.skillCapPerLevel`, `bot.farmReset`. No kit.

Count: 30 judged. Kits close 3, unblock 11, no help 16.

## 5. The kits

| kit | hero | rows it closes | rows it unblocks | source | provenance class | cost | setup effort |
|---|---|---|---|---|---|---|---|
| **K1 Doofer-B** | Paladin clvl 19, Act 1, merc alive, 268k stash gold, real stock and vault | `bot.checkpointEnable`, `bot.portalGuard` | `ui.managementFast`, `bot.arbiterShadow`, `bot.arbiterControl`, `bot.arbiterFamilies`, `combat.threatDodge`, `quests.layoutRead` (if the image has the verb), `input.planner`, `agency.planner` | clone of a validated Doofer backup set | **played-clone** | about 0.4 core, 1.3 GiB, 0.25 GB | 45 to 60 min the first time (the clone step of `new.sh` does not exist), 10 min after |
| **K2 Act2-Sorc** | Sorceress clvl 24, played profile, Act 2 open, cube, gems and runes, Act 2 merc | `bot.cubeJobs` | `quests.stepExec` (Act 2 half), `combat.missileDodge`, `combat.deliveryUpkeep` | created on a lab slot, save set copied in | **cheated-mechanics** | about 0.3 core, 1 GiB, 0.2 GB | 2 to 3 h (kit definition, prep, the cross-build load check, the bot-state question of 5.2) |
| **K3 NM-gate** | Paladin clvl 40, Normal done but for Baal, standing before the Throne | none | `bot.diffReadyV2` (mechanics half) | created on a lab slot | **cheated-mechanics** | same | 3 to 5 h, and only after two fork questions are answered |

Rank by rows helped per sandbox: K1 10 (2 close), K2 4 (1 close), K3 1 (0 close). K1 is also the only one that produces evidence the graduation rule accepts.

Not a kit, but the same capacity would buy more: a fresh Druid or Barbarian sandbox (zero writes, `new.sh` as it is, 10 min). It serves `combat.minionRead` (Druid pets), `combat.deliveryUpkeep` (Barbarian shouts) and class coverage for every later behaviour watch. If only two more sandboxes are started, I would take K1 and a fresh Druid before K2 (opinion).

### 5.1 K1 Doofer-B (build first)

- Source: the newest set that `d2bot ops save check --char Doofer` marks `valid` under `/data/instances/main/state/savebackups/` of the first sandbox (8 sets today, V). Take the whole set of one `<unix>`: `.d2s`, `.key`, `.map`, `.ma0`, `.ma1`.
- Bot state to copy with it (from the same moment as far as possible; the source bot keeps running, so copy the `.bak` twin where one exists or accept a few minutes of skew and say so): `state/quests/Doofer.*` (board, points), `goals.json`, `state/tuning.json`, the vault store `/data/vaults/<hero>/`, `state/currency/`. Do NOT copy `deaths*.json`, `ledger.json`, `incidents/`, `logs/`: the clone starts its own record, so its counters are its own.
- Hero name stays `Doofer` inside the save (the name is in the file header and checksum; no rename tool exists, U). The container and alias carry the difference: `d2play-20261128-dooferb`, alias `dooferb` in `tools/flip/sandboxes.json`.
- Currency caution (U): the Ether wallet is copied with the state. If the wallet is ever reconciled across sandboxes, a clone doubles it. Either start the clone with an empty wallet or note it in the provenance line.
- Start: Act 1 town, as saved. Gear, gold, potions, quest state: as saved. Difficulty Normal. No write of any kind.
- Knobs: start as a PAIR with Doofer. Remove from the clone every trial Doofer carries (`combat.deliveryUpkeep`, `bot.diffReadyV2`, `items.advisor`, the `bot.zoneModel` override: finding 2 of the ledger review), keep the enabled bundle. Then one flip at a time through `flip.py dooferb ...`.
- First use: `bot.checkpointEnable` and `bot.portalGuard`: operator starts a Monastery-side objective (a quest start through `d2bot ops quest start`, which is a player order, not a write). Clean window: at least one `checkpoint from=none to=set`, one `checkpoint retreat`, one return after a death or a declared "no death occurred", zero ERROR lines, no hard invariant rise, 6 h. Expected time to the first cast: under 1 h once the hero is in a table area (I).
- Second use: `ui.managementFast` live check from the viewer (equip, drop, stash, recall), 20 min, on a hero whose items do not matter.
- Then the 24 h family watches of the arbiter rows, one family per window.
- Record: one line in docs/probes/test-characters.md ("clone of Doofer, backup set <unix>, 0 writes, played-clone").

### 5.2 K2 Act2-Sorc (build second, only after its blockers move)

- Made on a lab slot with the existing prep path, not in the sandbox: a kit definition in the Proving Ground `pre` vocabulary (V docs/process/proving-ground.md): `level` 24, `hero_profile` `played` (points by `sorceress_normal30`, main attack bound), `gold` 20,000, `stash` 50,000, `quests` (the Act 1 records set to done, Andariel included, so Act 2 is open), `waypoints` (Act 1 all, Lut Gholein, Sewers 2, Dry Hills), `items` (Horadric Cube; three chipped gems of one kind and three El runes in the stash; four belt rows of potions; a tome of each kind), `merc` (an Act 2 hireling id of hireling.txt), `start` Lut Gholein. Every verb is ledgered with a reason by the runner; `d2scenario setup <id> -class Sorceress -seed N` prints the exact lines before anything runs.
- Then `SaveExit`, `ops save check` on the result, and the same copy-in as K1 into a fresh volume. The sandbox image has no lab verbs, so `writes after start: 0`.
- Open risks, all U, check them in this order before spending the 2 to 3 h:
  1. Does a save written by the lab d2d build load in the sandbox image's d2d? Same fork line, different builds.
  2. The bot's own quest board (`state/quests/<hero>.quests.json`) does not exist for a created hero. Does the board rebuild "Act 1 done" from the quest words on first start, or does it offer the Den of Evil to a clvl 24 hero in Lut Gholein?
  3. The lab says a prepared Sorceress runs dry (663 `out of mana` lines, lab night c). A clvl 24 created Sorceress with shop gear may simply die in Act 2. That would be a finding about nothing (cheated hero), and it would also stop the kit from showing anything.
- Knobs there: `bot.cubeJobs` 1 first (15 min, clean window: the upgraded gem and rune codes in the stash, no gold spent, the success line that has to be added first). Then `combat.missileDodge` and `combat.threatDodge` after TASK-1136. `quests.stepExec` is already on.
- What it must never be used for: yield, deaths, zone choice, readiness thresholds, advice review, any "ran clean for N hours" claim. Tag the hero CHEATED/IMPOSSIBLE in test-characters.md.

### 5.3 K3 NM-gate (do not build yet)

- Needs first (U): that the fork plays Act 5 through the Worldstone, that it supports a second difficulty at all, and the owner-go verb of the row. Without the three, the hero has nothing to do. Ask the fork owner list (docs/design/fork-requests-2026-11-28.md has no Act 5 or difficulty line, V grep).
- A trap to avoid: setting the Baal quest word with `debug quest set` and then reading it back proves nothing. The row says the word POSITION is U; writing to the position we assume and reading the same position is circular. The only honest mechanics test is a hero that kills Baal through play and lets the game write the word. So the kit is "clvl 40, strong shop gear, placed at the Throne waypoint, Act 5 quests before Baal set", and the kill itself is played.
- Even then it closes nothing: the row asks for a week on a sandbox with the owner granting the hop, and the Nightmare rows are SME advice and the Hell rows placeholders. A created hero's Nightmare survival says nothing about those thresholds (behaviour, tuning).

## 6. Save and vault safety

1. Copy only from a backup set that `d2bot ops save check` marks `valid`, never from the live `<name>.d2s`: d2d writes it in place (docs/ops/save-backups.md) and a copy during a write is the 0 byte hero of this morning.
2. Take one whole set (one `<unix>`); a `.d2s` from one set with a `.ma0` from another is a new, untested combination.
3. Seed the new volume the way `new.sh` seeds `wizard.json`: a throwaway container with `--network none` and only the NEW volume mounted read-write; the source volume mounted read-only or read through `docker exec ... cat`. Never mount the source read-write.
4. Run `ops save check` in the new volume before the first start, and let the clone make its own first backup before any flip.
5. The vault store is plain files under `/data/vaults/`: copy it while the source bot is in the field (not during a town visit, when it is written), or take it from a stopped source. U whether the store has its own checksum; if not, compare the record count through `GET /api/vault` on both sides after the start.
6. Questy has zero backup sets today. Do not clone it until its image writes them; a stopped-container copy is the only safe alternative and costs the sandbox its uptime.
7. `new.sh` needs one addition for all of this: `--seed-from <container> --backup <unix>` (clone) and `--seed-save <dir>` (created). That is ops-repo work, about 45 min with a dry run, and the single piece of tooling every kit waits for.

## 7. Build order and time

| step | what | effort | gate |
|---|---|---|---|
| 1 | `new.sh` seed option, dry run, K1 volume, `ops save check`, start, provenance line, alias in `sandboxes.json` | 60 min | `capacity.sh --add 1`; owner confirms section 3 line 1 (a clone is not cheated) |
| 2 | K1 pair cleanup: strip Doofer's unwatched trials from the clone; close or re-flip the four stale windows on Doofer | 20 min | none |
| 3 | K1 use 1: checkpoint and portal guard window (6 h), then `ui.managementFast` live check (20 min) | 1 day elapsed | none |
| 4 | Fresh Druid sandbox (not a kit) | 10 min | capacity |
| 5 | K2 risk checks 1 and 2 on a lab slot with a throwaway save | 45 min | none |
| 6 | K2 build, cube window | 2 h | the cube success log line and scenario exist; checks of step 5 passed |
| 7 | K3 | 3 to 5 h | fork answers; owner-go verb; owner wants it |

## 8. What could graduate (estimate, I; "graduate" = criteria met and row closed or default moved)

| horizon | without kits | added by the kits |
|---|---|---|
| 3 days | `agency.autoAlloc` (owner close), `town.plan` stage 4 default, `bot.arbiterShadow` if the lab rerun is clean | `bot.checkpointEnable` (K1) |
| 7 days | `quests.layoutRead` (lab drill), `combat.minionRead` (code, then Necbox), `quests.boardSM`, `quests.refusalPark`, `quests.resumeAfterDeaths`, `nav.warpRead` and `nav.fullGrid` only if TASK-1102 lands | `bot.portalGuard` (K1), `ui.managementFast` (K1) |
| 14 days | `input.planner` (and the `input.hotkeyMap` decision), `bot.admission`, `agency.planner` mode 1 as a floor, `combat.deliveryUpkeep` if the scenario is written, `combat.standOK` if its scenario is fixed | `bot.cubeJobs` (K2), `bot.arbiterControl` and `bot.arbiterFamilies` sooner by one window slot (K1); `combat.missileDodge` and `combat.threatDodge` shown running (K2), which still needs a played hero or the drill to close |
| not in 14 days, kits or not | `bot.zoneModel`, `loot.rulesEngine`, `quests.stepExec` (fork), `bot.diffReadyV2`, `items.advisor` beyond the Paladin, `town.plan` stage 5 unless TASK-1108 lands | none |

So the kits move about five rows inside 14 days (three closed, two sooner), against roughly fourteen that code, scenarios and owner words move without any kit. Build K1; treat K2 as a half-day experiment behind its checks; leave K3.

## 9. Findings (ranked)

1. **high** (V section 2): no clone path exists. `new.sh` only creates level-1 heroes; the owner idea needs one seed option. Recommendation: step 1 of section 7 before anything else.
2. **high** (V `flip.py status`): Doofer carries four trials with no open window plus an off-ledger `bot.zoneModel` override. A clone made without cleaning that up copies the muddle. Recommendation: step 2.
3. **high** (I section 3): the provenance rule does not name clones. Until the owner says "a clone with zero writes is a played hero, and two clones are one sample", a graduation that cites the clone is open to challenge. Proposed text is section 3, limits 1 to 3 (not written into the rules file here).
4. **medium** (V 4.1, 4.2): 12 of 30 rows wait for code, a scenario or the fork first. Kits are being discussed as the bottleneck; they are not.
5. **medium** (V 5.3): a quest-word write followed by a read of the same word is circular evidence. Any kit or scenario that sets `pre.quests` and then asserts a reader of that record tests the reader's arithmetic, not the game's position.
6. **medium** (V section 2): Questy has no save backup after losing a hero this morning. Recommendation: move it to an image with savesafe.
7. **low** (U 5.2): whether the bot board accepts a created hero's quest words is unknown; it decides whether any created sandbox hero is usable past Act 1.

## 10. Dead ends and limits of this review

- Not run: no clone, no prep, no scenario. The effort figures are estimates.
- Not read: the full bot logs of the sandboxes (only the last `tick` and `minute` lines, the folders and `docker stats`), and lab night results a and b beyond what the ledger review cites.
- U throughout: cross-build save loading, the quest board on a created hero, Act 5 and difficulty support in the fork, a checksum on the vault store, a wallet reconciliation across sandboxes, whether the sandbox image has `debug levelmap`.
