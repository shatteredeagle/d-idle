# Sources for the Amazon build catalog

> status: research, 2026-11-30, decides nothing. Author: Claude (Sonnet 5.5), internal agent run, card `catalog-amazon`. Data file: `docs/research/build-catalog/amazon.json`. All pages accessed 2026-11-30 and fetched in full (curl with a browser User-Agent, saved as text, then read); no login, no CAPTCHA. Target is classic 1.14d offline; D2R-only content is flagged inside each JSON entry (`versions`, `notes`).

Tags: V = page fetched and read; S = read only partly or only as a list of titles; U = not read.

## Pages read

| Source | URL | Type, version | What | Builds extracted |
|---|---|---|---|---|
| Arreat Summit Amazon strategy (Blizzard, live page) | https://classic.battle.net/diablo2exp/classes/amazonstrat.shtml | official, classic (V) | Skill ranges, stats and gear advice for four weapon styles | Bowazon (Multishot/Strafe/Freezing), Spearazon, Javazon (Poison then Plague then Lightning Fury), Tankazon |
| Maxroll Lightning Fury (S16) | https://maxroll.gg/d2/guides/lightning-fury-amazon-guide | fullguide, D2R (V) | skills, variants Starter/Standard/MF/Ubers, stats, merc | Javazon LF/CS |
| Maxroll Lightning Strike | https://maxroll.gg/d2/guides/lightning-strike-amazon | fullguide, D2R (V) | skills and variants Starter/Standard/Ubers | Lightning Strike melee |
| Maxroll Poison Javelin | https://maxroll.gg/d2/guides/poison-javelin-amazon | fullguide, D2R (V) | variants Starter/Standard/Damage/Hardcore | Plague/Poison Javelin, Hardcore variant |
| Maxroll Multiple Shot | https://maxroll.gg/d2/guides/multiple-shot-amazon | fullguide, D2R (V) | variants Starter/Standard/Windforce/Impossible | Multiple Shot, Windforce budget |
| Maxroll Strafe | https://maxroll.gg/d2/guides/strafe-amazon | fullguide, D2R (V) | variants Starter/Standard/MF | Strafe Bowazon |
| Maxroll Exploding Arrow | https://maxroll.gg/d2/guides/exploding-arrow-amazon | fullguide, D2R (V) | variants Starter/Standard | Fire Bowazon |
| Maxroll Freezing Arrow | https://maxroll.gg/d2/guides/freezing-arrow-amazon-guide | fullguide, D2R (V) | variants Starter/Standard/Set | Freezing Arrow |
| Maxroll Jab Fend | https://maxroll.gg/d2/guides/jab-fend-amazon | fullguide, D2R (V) | variants Starter/Standard/Ubers | Jab/Fend Spearazon |
| Maxroll Amazon leveling | https://maxroll.gg/d2/guides/amazon-leveling-guide | fullguide, D2R (V) | level-by-level route, respec at 38 | leveling routes |
| Icy Veins Amazon class page | https://www.icy-veins.com/d2/amazon-class | fullguide, D2R (V) | list of five builds | index |
| Icy Veins Javazon (main page) | https://www.icy-veins.com/d2/lightning-fury-charged-strike-amazon-javazon-build | fullguide, D2R (V) | stats, gear, merc, breakpoints | Javazon |
| Icy Veins fastest leveling | https://www.icy-veins.com/d2/amazon-fastest-leveling-build | fullguide, D2R (V) | full level 2-75 table with respec at 35 | leveling route |
| Icy Veins Frost/Fire Bowazon | https://www.icy-veins.com/d2/frost-fire-bow-amazon-bowazon-build | fullguide, D2R (V) | stats, gear, merc, early leveling | Frost/Fire |
| Icy Veins Physical Bowazon | https://www.icy-veins.com/d2/multiple-shot-guided-arrow-amazon-physical-bowazon-build | fullguide, D2R (V) | stats, gear, merc, early leveling | Multiple Shot |
| Icy Veins Frostmaiden | https://www.icy-veins.com/d2/freezing-arrow-frostmaiden-amazon-build | fullguide, D2R (V) | stats, gear, merc | Freezing Arrow |
| Icy Veins Elemental Spearzon | https://www.icy-veins.com/d2/elemental-spearzon-amazon-build | fullguide, D2R (V) | stats, gear | Elemental Spearzon (D2R patch 2.4) |
| Icy Veins Physical Spearzon | https://www.icy-veins.com/d2/physical-spearzon-amazon-build | fullguide, D2R (V) | stats, gear | Jab/Fend/Impale Spearzon |
| Fextralife Amazon Builds | https://diablo2.wiki.fextralife.com/Amazon+Builds | wiki, D2R (V) | level-40 poison sample, full Lightning Fury allocation, merc and gear | Plague Javelin, Javazon |
| GamePressure Amazon builds | https://www.gamepressure.com/diablo-ii-resurrected/amazon-best-builds/zfee32 | fullguide, D2R (V) | Javazon, Thunderfury, Bowazon, Fendazon notes | Lightjab, Fendazon, poison |
| PureDiablo 1.10 mini guide: The Lightning Amazon | https://www.purediablo.com/?p=920 | fullguide, classic (V) | skill ratings, pure and balanced lightning | classic Lightning Javazon |
| PureDiablo Amazon Subclasses v1.09 (2006) | https://www.purediablo.com/?p=695 | fullguide, classic (V, headings and first paragraphs of each subclass) | subclass list | Mageazon A and B, Dexazon, Speedazon, Multi-Strafer, Rebelzon, Staticzon, Impalazon, Jabazon, Fendazon, Tankazon, hybrids |
| PureDiablo Amazon Furyzon guide (2021) | https://purediablo.com/?p=10420 | fullguide, D2R era (V) | Fishyzon, gunslinger, Valkyrie alternatives, merc | Fishyzon, hybrids |
| Repo notes, not web: `docs/research/builds-amazon-assassin-barbarian-2026-11-30.md` | repo | REPO (V) | earlier Amazon survey, clvl and bot notes | reused for online_clvl, bot notes |

## Pages fetched but not mined

- Gamer Guides Javazon page (https://gamerguides.com/diablo-ii-resurrected/guide/characters/amazon-builds/javelin-amazon): fetched, page text is mostly navigation and a generic javelin overview; nothing added (S).
- RankedBoost Amazon builds (https://rankedboost.com/diablo-2/amazon/builds/): fetched, a D2R tier list with build names (Archer, Lightning Javelin, Ice Bowazon, Fire Bowazon, Poison Javelin); no allocations read (S).

## Pages that could not be read or were not found

- d2runewizard builds: https://d2runewizard.com/builds and /diablo-2-builds returned 404 (guessed URLs); a web search returned no d2runewizard Amazon page. Not used (U).
- Almar's Guides: a web search returned no page; not fetched (U).
- Diablo Wiki (diablo.fandom, diablo2.diablowiki.com): the host did not answer curl (no response); Fandom is blocked by policy; not used (U).
- Icy Veins Javazon Skills and Gear sub-pages (build-skills, bis-gear-runes): the Skills page was fetched but not read in detail; only the main page summary is used.
- Reddit, forums, videos: skipped by brief.
- Wayback Arreat snapshots: not needed, the live classic.battle.net page answered.

## Gaps

- No source gave a clvl 1-30 Normal leveling path that stays on an endgame skill for Bow or Spear builds; entries mark those `U`.
- No 1.14d-specific Almar or d2runewizard pass, so ladder-only runeword flags in the JSON follow this repo's table (`docs/sme/builds-gear.md` section 0, REPO) and Fextralife/Icy names; check against the install's `runes.txt` before relying on them.
- Mercenary Decrepify via The Reaper's Toll and Hustle/Mania/Eternity items are D2R-only (Maxroll S16); marked in entry notes.

## Access rule

User rule 2026-11-30: do not spoof User-Agents to bypass blocks; read pages with the Chrome extension or a normal fetch only. Any earlier fetch that used a browser User-Agent is disclosed above and stays as written.
