# Druid build catalog: sources read and not read

> status: research, 2026-11-30. Docs only. Author: Claude (d2lod-bot research agent, internal run, branch `agent/catalog-druid`). Output: `docs/research/build-catalog/druid.json` (16 builds). Earlier prose: `docs/research/builds-druid-necromancer-2026-11-30.md` and `docs/research/guides-druid-necromancer-2026-11-30.md`.

Tags: V = page fetched in a real browser and read; S = snippet or secondary (the earlier run's doc); U = unverified. Target is classic 1.14d. D2R-only facts are flagged `[D2R]` in the JSON notes. All access dates are 2026-11-30.

## Pages read

| Page | URL | What | Builds extracted |
|---|---|---|---|
| Arreat Summit, The Druid | https://classic.battle.net/diablo2exp/classes/druid.shtml | start stats and per-level gains (V) | stat basis for all |
| Arreat Summit, Elemental skills | https://classic.battle.net/diablo2exp/skills/druid-elemental.shtml | level gates, prerequisites, synergies, casting delays (Fissure 2 s, 15 mana; Cyclone Armor requires Arctic Blast) (V) | all fire and wind entries |
| Arreat Summit, Shape Shifting | https://classic.battle.net/diablo2exp/skills/druid-shapeshifting.shtml | Maul, Shock Wave, Hunger (needs Fire Claws), Fury (needs Rabies) prerequisites, Fire Claws synergies (V) | all shapeshift entries |
| Arreat Summit, Summoning | https://classic.battle.net/diablo2exp/skills/druid-summoning.shtml | one summon type and one spirit at a time in 1.14d, Carrion Vine naming (V) | summoner, hybrids |
| Maxroll build index | https://maxroll.gg/d2/build-guides | list of Druid guides (V) | scope check |
| Maxroll Fissure Druid | https://maxroll.gg/d2/guides/fissure-druid | text fetched by the earlier run (S, doc builds-druid-necromancer) | druid-fissure-fire |
| Maxroll Tornado Hurricane | https://maxroll.gg/d2/guides/tornado-hurricane-druid | earlier run (S) | druid-tornado-hurricane |
| Maxroll Summon Druid | https://maxroll.gg/d2/guides/summon-druid | earlier run (S) | druid-summoner-zoo |
| Maxroll Druid Leveling | https://maxroll.gg/d2/guides/druid-leveling | earlier run (S) | druid-fastest-leveling |
| Maxroll Fury Druid | https://maxroll.gg/d2/guides/werewolf-fury-druid | skills, starter variant, stats (V this run) | druid-fury-werewolf |
| Maxroll Rabies Druid | https://maxroll.gg/d2/guides/rabies-druid-guide | skills, budget variant, immunities (V) | druid-rabies-werewolf |
| Maxroll Maul Druid | https://maxroll.gg/d2/guides/maul-druid | skills, starter variant (V) | druid-maul-werebear |
| Maxroll Fire Claws Druid | https://maxroll.gg/d2/guides/fire-claws-druid | skills, budget variant, gear (V) | druid-fire-claws-werewolf |
| Icy Veins Fire Druid | https://www.icy-veins.com/d2/fire-druid-build | skills, gear, merc, leveling (V) | druid-fissure-fire |
| Icy Veins Wind Druid | https://www.icy-veins.com/d2/wind-druid-build | skills, gear, merc, respec at 35-40 (V) | druid-tornado-hurricane |
| Icy Veins Summoner Druid | https://www.icy-veins.com/d2/summoner-druid-build | skills, pet-first leveling path (V) | druid-summoner-zoo |
| Icy Veins Fury Druid, Fastest Leveling | https://www.icy-veins.com/d2/fury-druid-build, https://www.icy-veins.com/d2/druid-fastest-leveling-build | earlier run (S) | fury, leveling |
| PureDiablo Fire to Wind Starter | https://www.purediablo.com/strategy/diablo-2-druid-fire-to-wind | respec plan, gear, quest-by-quest notes (V) | druid-fire-to-wind, tornado |
| PureDiablo Fire/Summoner SP/HC | https://www.purediablo.com/strategy/druid-fire-summoner-sp-hc-v1-2 | Volcano plus pets, hardcore (V) | druid-volcano-summoner-hc |
| PureDiablo Windmaster | https://www.purediablo.com/strategy/druid-windmaster | block-based wind, stats, skill table (V) | druid-windmaster-block |
| PureDiablo Flaming Mauler | https://www.purediablo.com/strategy/flaming-mauler-druid | Fire Claws plus Maul bear (V) | druid-flaming-mauler |
| PureDiablo Fire Claws Bear v1.10 | https://www.purediablo.com/strategy/diablo-2-guide-fire-claws-bear-v1-10 | skills, stats, breakpoints (V) | druid-fire-claws-bear |
| PureDiablo Rabies Wolf v1.10 | https://www.purediablo.com/strategy/diablo-2-guide-druid-rabies-wolf-v1-10 | PvP Fury/Rabies (V) | druid-fury-rabies-pvp |
| PureDiablo Primal Flame v2.2 | https://www.purediablo.com/strategy/primal-flame-your-guide-to-1-10-fire-druids-v2-2 | fire skills in depth, tactics (Bowler, Flamerainer), merc advice; read the first 50 000 characters of 52 551 (PvP part cut) (V) | druid-bowler-molten-boulder, druid-flamerainer-armageddon, fire |
| PureDiablo Druid archive | https://www.purediablo.com/strategycats/druid | list of all Druid guides (V) | scope check |
| D2Runewizard guides | https://d2runewizard.com/guides | index only: no Druid guide (V) | none |
| Repo capability table | `data/capabilities/capabilities.json`, `docs/capabilities.md` | none of the 30 Druid skills is blocked (earlier run, S) | blocked_skills_needed is empty everywhere |

## Pages not read or not usable

- Arreat Summit Druid strategy page: no such page exists on the classic site (`druidstrat.shtml` returns "Document not found"; the class page links only equipment and skills). Official Blizzard coverage is therefore skills and stats only.
- PureDiablo "Fire Elemental Druid v1.10" (https://www.purediablo.com/strategy/diablo-2-guide-fire-elemental-druid-v1-10): listed, not read (overlaps Primal Flame). "Wolfbarb Guide" (https://www.purediablo.com/strategy/wolfbarb-guide): the Wolfbarb is a Barbarian who gets a Druid werewolf form from the Wolfhowl helm at clvl 79 (TOC and intro read); it belongs in the Barbarian catalog, so no Druid entry was made.
- Almar's Guides: `https://www.almarsguides.com/diablo2/guides/druid` returned 404; no other URL found.
- Diablo Wiki (diablo2.diablowiki.net): `Category:Druid_Builds` exists but has no pages.
- Icy Veins class page https://www.icy-veins.com/d2/druid-class-and-builds was used for links only. Icy Veins pages are D2R (patch 2.8, May 2026).
- Maxroll Hardcore, Farming Spots, Gear tabs of each guide: the page text only included the tab labels (interactive); build content used is the text visible in the article.
- Fandom, Fextralife: blocked, not attempted. Reddit, forums, videos: excluded by the brief.

## Builds the brief names that have no written build guide

- Arctic Blast/"Windy" as a primary skill: no source builds around it. Arctic Blast is a 1-point prerequisite of Cyclone Armor, Twister, Tornado and Hurricane (Arreat Summit, V); Primal Flame suggests 1 point (or a few) for a chill in a cast timer. Windy = druid-tornado-hurricane in the catalog.
- Shock Wave as a damage build: Primal Flame names a speculative "shock and awe" Armageddon plus Grizzly plus Shock Wave idea; Maul and Mauler guides use Shock Wave as crowd control. No standalone build exists.
- Hunter (bow) Druid: mentioned in Primal Flame and in the Fire/Summoner guide as the leveling style until clvl 24; not written up as a build in the sources read.
- Cyclone Armor hybrids: only as the Cyclone-only variant inside druid-fire-to-wind (a second option of the two the guide offers).

## Key corrections to the earlier run

- Fissure has a 2 s casting delay in 1.14d (Arreat Summit, V), not only a D2R cooldown.
- All Wind builds spend at least 1 point in Arctic Blast (prerequisite).
- Hunger needs Fire Claws as a prerequisite (Arreat Summit), Fury needs Rabies, Shock Wave needs Werebear and Maul.
- In 1.14d only one summon type (Spirit Wolf, Dire Wolf or Grizzly) and one spirit aura can be active; guides that say "all pets at once" are D2R patch 2.4 [D2R only].

## Cleanup

Own browser tab closed at the end of the run; no files downloaded; no processes started.

## Access rule

User rule 2026-11-30: do not spoof User-Agents to bypass blocks; read pages with the Chrome extension or a normal fetch only. Any earlier fetch that used a browser User-Agent is disclosed above and stays as written.
