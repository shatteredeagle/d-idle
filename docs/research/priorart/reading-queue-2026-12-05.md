# Prior art reading queue (2026-12-05)

> status: current. The unread High and Medium rows of `REGISTER.md`, in the order that helps the current problems. This page does not read them: each row names the questions and the files for the agent that takes it. Card `priorartaudit` (TASK-2000). Row ids are the register's.

Rules for a reader (full text in `docs/process/prior-art-sweep.md`):
- Read the real files, not the README. Tag every claim V (file and line, or URL fetched), S or U. Target 1.14d; mark D2R-only facts.
- Paraphrase only. Kolbot-family code has no licence (all rights reserved by default); SoloLeveling and SoloPlay are GPL-3.0 and still stay out of the tree. Decompiled game code never goes into notes (`docs/process/gamecode-guard.md`).
- Write one note under `docs/research/priorart/<slug>.md` and end it with the register row changes you propose (new read status, owner, new rows found). Do not edit the register in a reading card.
- A row is not closed until the real scripts were read.
- Reddit: curl to the Arctic Shift API only. Maxroll and Phrozen Keep: the headless browser on the worker host if curl is blocked.

## Order of work, by problem

### 1. Andariel kill rate (Paladin, Sorceress, Necromancer)

| order | row | card | questions | files |
|---|---|---|---|---|
| 1 | P004 SoloLeveling (agent `sololeveling` is reading it) | in progress | Per class and level band: skill order, attack skill, area list, gear and potion rules, how it fights Andariel and what clvl and kit it wants first | `isid0re/SoloLeveling` per-class scripts and config |
| 2 | P007 boss scripts | TASK-2004 | Where does the hero stand, which skill opens, when does it back off, what potion and life line does each script use for Andariel (Normal, poison, her escorts), Blood Raven, the Countess, Summoner, Duriel? Do they check immunities and merc state first? | kolbot `libs/scripts/Andariel.js`, `Mephisto.js`, `Duriel.js`, `Countess.js`, `Summoner.js`, `Radament.js`; SoloPlay `libs/SoloPlay/Scripts/andariel.js` (already read), `bloodraven.js`, `summoner.js`, `radament.js`, `mephisto.js` |
| 3 | P001 kolbot class attack files | TASK-2005 | Necromancer: which curse first (Amplify Damage, Decrepify, Lower Resist), when does it raise skeletons, golem or Corpse Explosion, how far does it stand? Barbarian, Druid, Amazon, Assassin: the attack and retreat pair, the immune fallback, the positioning step | `d2bs/kolbot/libs/core/Attacks/Necromancer.js`, `Barbarian.js`, `Druid.js`, `Amazon.js`, `Assassin.js`, `libs/config/Necromancer.js` |
| 4 | P005 SoloPlay per-class builds | TASK-2002 | Sorceress and Necromancer to clvl 30: point order, stat targets, attack slot per level band, merc, potions carried, the clvl at which it first fights Andariel | `libs/SoloPlay/BuildFiles/sorceress/*`, `necromancer/*`, `Config/Sorceress.js`, `Config/Necromancer.js`, `Functions/ClassAttackOverrides/NecromancerAttacks.js`, `Functions/AutoBuildOverrides.js` |
| 5 | P026 Reddit | none (Medium) | What do players say kills a clvl 8 to 14 caster or paladin at Andariel, and what do they swap (potions, merc, charms, a Cold Plains grind first)? | Arctic Shift: r/diablo2 and r/D2R, search Andariel, "andy", "Normal Andariel", "paladin cant kill" |
| 6 | P038 speedrun | none (Medium) | Speedrun positions and kill order for Andariel and Blood Raven at low level | speedrun.com Diablo II pages, diablobytes walkthrough |

### 2. Crowd handling and retreat

| order | row | card | questions | files |
|---|---|---|---|---|
| 1 | P002 SoloPlay issues | TASK-2006 | Which fights kill the leveling bot (corpse pickup, packs at exits, ranged hits), and what did the author change? Which fixes are in the leveling code and not in kolbot core? | `gh issue list -R blizzhackers/kolbot-SoloPlay --state all --limit 300`, with the fix commits |
| 2 | P001 (above) | TASK-2005 | Dodge, step-back and crowd rules per class | same files |
| 3 | P034 Blizzhackers forum | none (Medium) | Which threads describe pack handling, merc deaths, "tele-stomp" and chicken tuning for 1.14d | blizzhackers.discourse.group, search chicken, dodge, merc |
| 4 | P003 Phrozen Keep | TASK-2008 | Monster aggro range, hit recovery and flee rules that explain why packs break a hero | KB index and the monster AI threads |

### 3. Boss gating

| order | row | card | questions | files |
|---|---|---|---|---|
| 1 | P007 (above) | TASK-2004 | What does each script require before it starts (preReq, skipIf, shouldRun, clvl, life, potions, TP tome)? | scripts above, plus `libs/SoloPlay/Tools/SoloIndex.js` (read) |
| 2 | P008 Koolo routes | TASK-2007 | Per act steps and bail-outs in Go | `internal/run/leveling_act1.go` to `leveling_act5.go`, `leveling.go` of `dulingzhi/koolo` |
| 3 | P005 (above) | TASK-2002 | The respec levels and difficulty gates beyond the Paladin (Sorceress 26, Necromancer 26 and so on), with their resist and level checks | `Functions/Globals.js`, `CharInfo` level caps |

### 4. Respec and gear scoring

| order | row | card | questions | files |
|---|---|---|---|---|
| 1 | P006 SoloPlay gear scoring | TASK-2003 | Per slot and per class: stat weights, tier numbers in the NTIP tier files, charm and merc weights, rules that keep sockets and runewords, how it breaks ties | `libs/SoloPlay/Functions/DynamicTiers.js`, `CharmEquip.js`, `NTIPOverrides.js`, the per-build tier `.nip` files |
| 2 | P025 BetweenWalls portal | none (Medium) | Do its skill damage and synergy formulas agree with our skill tables for each class to clvl 30? | the repo's skill data files |
| 3 | P024 blizzhackers documentation | none (Medium) | Config options and defaults: Gambling, Cubing, CharacterConfig, PlugY. Anything in them we have no knob for? | `kolbot/CharacterConfig.md`, `GamblingSystem.md`, `Cubing.md`, `PlugY.md` |
| 4 | P029 bhdocs SoloPlay build pages | none (Medium) | Per class build pages: their promises of pace and gear hand-offs | https://bhdocs.github.io/SoloPlay/ |

### 5. Navigation and town chores

| order | row | card | questions | files |
|---|---|---|---|---|
| 1 | P024 (above) | none | Town chores order and options in the manager docs | as above |
| 2 | P030 D2NG boss bots | none (Medium) | Stand points and kill order for Mephisto, Pindle, Baal under a clientless 1.09d bot; what it does when the pack is large | `jcageman/Diablo2Clientless1.09` bot classes |
| 3 | P028 D2NT scripts | none (Medium) | Anything in the NT scripts that is a leveling route or town routine kolbot lacks | `h3fang/scripts` |
| 4 | P013 Koolo core (V) | none | Already read; reread only the town and stash modules if a card asks | `internal/action`, `internal/run` |

### 6. Monster fidelity

| order | row | card | questions | files |
|---|---|---|---|---|
| 1 | P009 codex behaviour checks | TASK-2009 | Format of a check, how many are Normal Act 1 monster or skill behaviours, licence and content limits, and which ten could run against our fork now | `Nugwa628/d2-114d-codex` `traces/checks/`, `tools/trace-recorder` |
| 2 | P003 Phrozen Keep | TASK-2008 | Monster AI, aggro, hit recovery, missile and skill formula write-ups for 1.14d that contradict or complete our tables | KB categories on mechanics and monsters |
| 3 | P015 d2-recon and P016 codex specs (V) | none | Already read for AI and hit; a second pass belongs to the fidelity cards, not here | see `docs/research/act1-monster-fidelity-2026-12-04.md` |

## Medium rows still unread or thin

N: P024, P025, P026. M: P027 (d2bsng simulator page), P028. S: P029 to P040 (bhdocs pages, D2NG, d2-qolbot, drop calc, save libs, Blizzhackers forum, Wowhead, d2runewizard, Blizzard forum, speedrun, d2info, PlugY). None of these blocks a current problem; the monthly sweep picks them up in turn.

## Top ten to read next

1. P004 SoloLeveling (in progress). 2. P007 boss scripts (TASK-2004). 3. P001 kolbot class attack files (TASK-2005). 4. P005 SoloPlay per-class builds (TASK-2002). 5. P006 gear scoring (TASK-2003). 6. P008 Koolo Paladin and act routes (TASK-2007). 7. P002 SoloPlay issues (TASK-2006). 8. P003 Phrozen Keep (TASK-2008). 9. P009 codex checks (TASK-2009). 10. P026 Reddit via Arctic Shift (no card yet, folded into the monthly sweep, TASK-2001).
