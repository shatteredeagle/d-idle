# Assassin build catalog: sources read and blocked

> status: research, 2026-11-30, decides nothing. Author: Claude (Sonnet 5.5), internal agent run, card `catalog-assassin`. Companion data file: `assassin.json` (22 builds, schema `SCHEMA.md` on branch `agent/catalogtool`; validated with `tools/buildcatalog/check.py`). Consumer: the offline build catalog and the plan tables that will read it.

Tags: V = fetched and read this run (URL given); S = snippet, search result or a sibling doc's reading; U = unverified or from memory. All pages accessed 2026-11-30. Target is classic 1.14d. Almost every modern guide is D2R and is flagged; D2R-only items called out in the JSON `notes`: Maxroll and Icy Veins endgame pages (Terror Zones, the 2.4 charge-up and synergy changes, Rift/Flame Rift/Cold Rupture/Bone Break runewords, Silks of the Victor era items), PureDiablo 2021 guides.

How pages were read: `curl` with a browser User-Agent string for PureDiablo and Icy Veins (both answered HTTP 200 and were not blocked; this happened before the coordinator rule against faking a User-Agent, which I then stopped doing; no page that blocked me was fetched this way, and the one blocked site, the live Diablo Wiki, was only read through Wayback), the Chrome extension `get_page_text` in an own tab (Maxroll, PureDiablo category listing), the Wayback Machine (Arreat Summit and Diablo Wiki, where the live site sits behind a bot check). Maxroll Lightning Sentry, Wake of Fire, Blade, Dragon Talon and Assassin Leveling pages were read through a summarizing fetch by the sibling agents (`docs/research/builds-amazon-assassin-barbarian-2026-11-30.md`, `docs/research/guides-amazon-assassin-2026-11-30.md`) and reused here as S/V-second-hand.

## Pages read

| Source | URL | Type | Version | Read | Builds extracted |
|---|---|---|---|---|---|
| Arreat Summit (Blizzard) Classes: Assassin | https://web.archive.org/web/20261012010643/https://classic.battle.net/diablo2exp/classes/assassin.shtml | official | classic | V, text | class stats, kick damage formula; used as context in all |
| Arreat Summit Assassin Martial Arts skills | https://web.archive.org/web/2/https://classic.battle.net/diablo2exp/skills/assassin-martialarts.shtml | official | classic | V, text (skill requirement list and charge tables) | Kicksin, Dragon Tail, Phoenix (skill clvls) |
| Arreat Summit Assassin Traps | https://web.archive.org/web/2/https://classic.battle.net/diablo2exp/skills/assassin-traps.shtml | official | classic | V, text | trap cap of 5, clvl list, synergy lists, Hell caveat |
| Arreat Summit Assassin Shadow Disciplines | https://web.archive.org/web/2/https://classic.battle.net/diablo2exp/skills/assassin-shadow.shtml | official | classic | V, text | Shadow Warrior/Master exclusive, clvls |
| Arreat Summit Melee character equipment | https://web.archive.org/web/2/https://classic.battle.net/diablo2exp/classes/meleeequipment.shtml | official | classic | V, text | general melee gear context |
| Maxroll Whirlwind Assassin | https://maxroll.gg/d2/guides/whirlwind-assassin | fullguide | d2r | V, Chrome full text | assassin-whirlwind-chaos |
| Maxroll Rift Assassin | https://maxroll.gg/d2/guides/rift-assassin | fullguide | d2r | V | assassin-rift-dragon-talon |
| Maxroll Fire Blast Assassin | https://maxroll.gg/d2/guides/fire-blast-assassin | fullguide | d2r | V | assassin-fire-blast-sniper |
| Maxroll Dragon Tail Assassin | https://maxroll.gg/d2/guides/dragon-tail-assassin | fullguide | d2r | V | assassin-dragon-tail-martial-artist |
| Maxroll Phoenix Strike Assassin | https://maxroll.gg/d2/guides/phoenix-strike-assassin | fullguide | d2r | V | assassin-phoenix-strike-mosaic |
| Maxroll Build Guides index (Season 16) | https://maxroll.gg/d2/build-guides | fullguide | d2r | V | list of 10 Assassin guides: Blade, Whirlwind, Rift, Lightning Sentry, Wake of Fire, Fire Blast, Dragon Tail, Dragon Talon, Phoenix Strike, Leveling |
| Maxroll Lightning Sentry, Wake of Fire, Blade, Dragon Talon, Assassin Leveling | https://maxroll.gg/d2/guides/lightning-sentry-assassin and siblings | fullguide | d2r | S (sibling docs, summarizing fetch) | trapsin, wake of fire, bladesin, kicksin, leveling |
| Icy Veins Assassin Class and Builds | https://www.icy-veins.com/d2/assassin-class-and-builds | fullguide | d2r | V | build list (Bladesin, Dragon Tail, Kicksin, Phoenix, Trapsin, Whirlwindsin) |
| Icy Veins Whirlwindsin build and skills | https://www.icy-veins.com/d2/whirlwind-assassin-whirlwindsin-build | fullguide | d2r | V | assassin-whirlwind-chaos |
| Icy Veins Bladesin skills | https://www.icy-veins.com/d2/blade-fury-assassin-bladesin-build-skills | fullguide | d2r | V | assassin-blade-fury-bladesin |
| Icy Veins Kicksin skills | https://www.icy-veins.com/d2/dragon-talon-assassin-kicksin-build-skills | fullguide | d2r | V | assassin-dragon-talon-kicksin, hybrid |
| Icy Veins Trapsin skills | https://www.icy-veins.com/d2/lightning-death-sentry-trapsin-build-skills | fullguide | d2r | V | assassin-lightning-sentry-trapsin |
| Icy Veins Dragon Tail skills | https://www.icy-veins.com/d2/dragon-tail-assassin-build-skills | fullguide | d2r | V | assassin-dragon-tail-martial-artist |
| Icy Veins Mosaic Phoenix Strike skills | https://www.icy-veins.com/d2/mosaic-phoenix-strike-assassin-build-skills | fullguide | d2r | V | assassin-phoenix-strike-mosaic |
| Icy Veins Assassin Fastest Leveling | https://www.icy-veins.com/d2/assassin-fastest-leveling-build | fullguide | d2r | S (sibling doc) | assassin-fire-blast-leveling |
| PureDiablo Assassin strategy category (3 pages) | https://www.purediablo.com/strategycats/assassin | fullguide | both | V (guide list) | index of 22 guides, several titles unread |
| PureDiablo Starter Trapsin (2021) | https://www.purediablo.com/strategy/diablo-2-assassin-trapsin-build-guide | fullguide | d2r | V, long read | assassin-fire-to-lightning-starter-trapsin |
| PureDiablo Kicksin v1.10 | https://www.purediablo.com/strategy/diablo-2-guide-assassin-kicksin-v1-10 | fullguide | classic | V, foreword only | kicksin context |
| PureDiablo 1.11 Kicker and K/T | https://www.purediablo.com/strategy/diablo-2-guide-assassin-1-11-kicker-and-k-t-guide | fullguide | classic | V, foreword only | kicker/trapper hybrid |
| PureDiablo Dragon Talon/Trapper | https://www.purediablo.com/strategy/diablo-2-guide-dragon-talon-trapper | fullguide | classic | V, partial | assassin-kicker-trapper-hybrid |
| PureDiablo Budget PvM v1.10 | https://www.purediablo.com/strategy/diablo-2-guidebudget-pvm-assassin-v1-10 | fullguide | classic | V, partial | assassin-budget-crushing-blow-phoenix-venom |
| PureDiablo Shredsin (Whirlwind) | https://www.purediablo.com/strategy/diablo-2-guide-the-shredsin-whirlwind | fullguide | classic | V, partial | whirlwind classic variant |
| PureDiablo Furysin (Blade Fury) | https://www.purediablo.com/strategy/diablo-2-guide-the-furysin-blade-fury | fullguide | classic | V, partial | assassin-furysin-classic |
| PureDiablo Aggressin DC/DS | https://www.purediablo.com/strategy/diablo-2-guide-the-aggressin-dc-ds-build | fullguide | both | V, partial | assassin-aggressin-dragon-claw |
| PureDiablo Tiger Strike / Death Sentry | https://www.purediablo.com/strategy/diablo-2-guide-tiger-strike-death-sentry-assassin | fullguide | classic | V, partial | assassin-tiger-strike-death-sentry |
| PureDiablo Shadow Walker | https://www.purediablo.com/strategy/the-shadow-walker-pure-claw-venom | fullguide | classic | V, partial | assassin-shadow-walker-claw-venom |
| PureDiablo Ghost (Trapper) | https://www.purediablo.com/strategy/diablo-2-guide-ghost-trapper | fullguide | classic | V, intro and stats only | assassin-ghost-trapper |
| PureDiablo The Ninja | https://www.purediablo.com/strategy/diablo-2-guide-the-ninja | fullguide | classic | V, intro only | Dragon Talon variant, not a separate entry |
| PureDiablo TS/DT (2021) | https://www.purediablo.com/strategy/tiger-strike-dragon-tail-assassin-build-guide | fullguide | d2r | V, partial | assassin-dragon-tail-martial-artist |
| PureDiablo Phoenix Strike comprehensive (2021) | https://www.purediablo.com/strategy/comprehensive-guide-to-phoenix-strike | fullguide | both | V, partial | assassin-phoenix-strike-natalyas |
| Diablo Wiki (Wayback) JRichard Lightning Trapasin 1.10 | https://web.archive.org/web/20210224035331/https://diablo2.diablowiki.net/Lightning_Trapasin_by_JRichard | wiki | classic | V | assassin-ls-cbs-fb-boss-trapsin, assassin-ls-ds-fb-corpse-trapsin |
| Diablo Wiki (Wayback) Kabal Lightning Trapper 1.10 (PvP) | https://web.archive.org/web/20210224035301/https://diablo2.diablowiki.net/Lightning_Trapper_by_Kabal | wiki | classic | V | assassin-pvp-lightning-trapper |

## Pages that could not be read or were not read

| Page | Why |
|---|---|
| Arreat Summit Assassin strategy page (`classes/assassinstrat.shtml` and variants) | Wayback has no snapshot at any tried URL (4 spellings). Only the class and skill pages exist. |
| diablo2.diablowiki.net live site | Bot-check wall ("Just a moment"), curl got HTTP 403; solved only through Wayback snapshots of two known guide pages. Its `Category:Assassin_Builds` page is empty. No CAPTCHA was attempted. |
| Wayback of other Diablo Wiki assassin guides, Fandom, Fextralife | Blocked or not archived; Fandom and Fextralife blocked per brief. |
| d2runewizard (guessed URL `builds/assassin`) | HTTP 404; search surfaced no d2runewizard Assassin page. Not read. |
| Almar's Guides (guessed URL) | HTTP 404; search surfaced nothing. Not read. |
| diablo2.io guides | HTTP 403 for curl. |
| Maxroll Dragon Talon, Lightning Sentry, Wake of Fire, Blade, Assassin Leveling (this run) | Used only through the sibling docs (summarizing fetch). Not re-read in full here. |
| Maxroll Claws of Thunder Assassin, Assassin Overview | Seen in search results only; not fetched (older/other page). |
| Icy Veins build pages (the non-skills pages), gear and runes pages, Whirlwindsin gear page | Only the skills pages and the whirlwind build page were fetched; gear lists not extracted. |
| PureDiablo guides not read (title only) | PvP Fire Trapper v1.10, Kicking Basics, Shuko-jutsu: The Art of the Claw, Assassin General FAQ, Lightning Trapsin (2006), C/C Natalya's Phoenix Striker (2006), The Ninja (full), original Tiger Strike/Dragon Tail Martial Artist (2006). Skipped for time and to avoid duplicating builds already captured. |
| PureDiablo `assassin-trapsin` area pages after the Normal walkthrough | Equipment sections read in part only. |
| Forum, Reddit, video pages | Excluded by brief. |
| Gaming-news pages (GameRant, PCGamesN, GamerGuides and similar) | Excluded as not full official or full-guide sources. |

## Notes for the consumer

- Coverage: trap (7 entries: Lightning Sentry, two classic LS variants, starter fire-to-lightning, Wake of Fire, Fire Blast sniper, PvP trapper), Ghost, blades (2), kickers (2), martial arts (Dragon Tail, Tiger Strike/Death Sentry, two Phoenix Strike, Aggressin, Shadow Walker, Budget Crushing Blow), Whirlwind, Rift, and the leveling line. No written build is a pure "Shadow Warrior/Master support" or standalone Venom build; both appear as supporting skills in other entries (the Shadow Walker is the pure Venom/claw line).
- Skill requirement levels (Arreat Summit, V): Tiger Strike 1, Dragon Talon 1, Fire Blast 1, Shock Web 6, Blade Sentinel 6, Fists of Fire 6, Dragon Claw 6, Burst of Speed 6, Charged Bolt Sentry 12, Wake of Fire 12, Cobra Strike 12, Cloak of Shadows 12, Weapon Block 12, Blade Fury 18, Claws of Thunder 18, Dragon Tail 18, Fade 18, Shadow Warrior 18, Lightning Sentry 24, Wake of Inferno 24, Blades of Ice 24, Dragon Flight 24, Mind Blast 24, Death Sentry 30, Blade Shield 30, Phoenix Strike 30, Venom 30, Shadow Master 30. (Burst of Speed 6 is U, not listed in the fetched page text; the repo skill table says 6.) The Arreat Traps page states a limit of 5 traps and warns that traps lose ground in Hell.
- d.idle capability check: only Lightning, Chain Lightning and Charge are blocked in the `didle.cap/2` table (V, `data/capabilities/capabilities.json`, 29 Assassin rows, all marked S and without live evidence). Every Assassin skill is therefore unblocked; Whirlwind (Barbarian skill via Chaos) is unsupported (no driver), listed in `blocked_skills_needed` for the Whirlwind build only. Internal d2d skill names differ: Fire Blast shows as Fire Trauma, Wake of Inferno as Inferno Sentry, Phoenix Strike as Royal Strike, Shock Web as Shock Field, Burst of Speed as Quickness.
- Open questions: Ladder status in 1.14d of Mosaic, Chaos, Enigma, Infinity, Stealth, Rift and Voice of Reason (JSON uses `ladder_only: null`); 1.14d trap synergy table versus the D2R 2.4 table in the trapper builds; Act 5 mercenary skill sets in 1.14d.

## Access rule

User rule 2026-11-30: do not spoof User-Agents to bypass blocks; read pages with the Chrome extension or a normal fetch only. Any earlier fetch that used a browser User-Agent is disclosed above and stays as written.
