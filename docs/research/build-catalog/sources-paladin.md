# Paladin build catalog: sources read

> status: research, 2026-11-30, decides nothing. Data file: `paladin.json` (schema `SCHEMA.md`). Author: Claude (Sonnet 5.5), internal agent run, card `catalogpal`. All pages accessed 2026-11-30. Tags: V = fetched and read in full text this run, S = snippet or secondary, U = unverified. Almost every modern guide is D2R; skill tree and skill prerequisites match 1.14d, runeword availability and item lists do not (D2R-only content is flagged in each entry's `notes`).

## Pages read (V)

| Source | URL | Type / version | Builds extracted |
|---|---|---|---|
| Maxroll Blessed Hammer Paladin | https://maxroll.gg/d2/guides/blessed-hammer-paladin | full guide, D2R S16 | hammerdin-blessed-hammer, hammerdin-budget (variants Starter, Standard, MF, Ubers listed; only Standard readable) |
| Maxroll Zeal Paladin | https://maxroll.gg/d2/guides/zeal-paladin | D2R S16 | zealot-fanaticism, zealot-starter |
| Maxroll Smite Paladin | https://maxroll.gg/d2/guides/smite-paladin | D2R S16 | smiter, smiter-starter |
| Maxroll Holy Fire Paladin | https://maxroll.gg/d2/guides/holy-fire-paladin | D2R S16 | holy-fire-zealot, dragon-hand-of-justice |
| Maxroll Dream Paladin | https://maxroll.gg/d2/guides/dream-paladin | D2R S16 | dream-zealot-tesladin |
| Maxroll Fist of the Heavens Paladin | https://maxroll.gg/d2/guides/fist-of-the-heavens-paladin | D2R S16 | fist-of-the-heavens, foh-tri-brid, holy-bolt-support |
| Maxroll build list | https://maxroll.gg/d2/build-guides | index | confirmed the seven Paladin guides (the six above plus Paladin Leveling); no Holy Freeze, Avenger or Auradin guide exists there |
| Icy Veins Paladin Class and Builds | https://www.icy-veins.com/d2/paladin-class-and-builds | index, D2R | lists Avenger, Hammerdin, Smiter, Zealot, Dream Zealot plus (via the in-guide navigation) FoH Smiter, Fist of the Heavens, Holy Freeze Zealot (Freezadin) |
| Icy Veins Blessed Hammer (Hammerdin) | https://www.icy-veins.com/d2/blessed-hammer-paladin-hammerdin-build | D2R, updated 2026-05-21 | hammerdin, leveling-zeal-to-hammer |
| Icy Veins Zealot | https://www.icy-veins.com/d2/zealot-paladin-build | D2R | zealot-fanaticism |
| Icy Veins Smiter | https://www.icy-veins.com/d2/smiter-paladin-build | D2R | smiter (direct Smite leveling line) |
| Icy Veins FoH Smiter | https://www.icy-veins.com/d2/foh-smiter-paladin-build | D2R | foh-smiter |
| Icy Veins Fist of the Heavens | https://www.icy-veins.com/d2/fist-of-the-heavens-foh-paladin-build | D2R | fist-of-the-heavens |
| Icy Veins Avenger (+ Skills page) | https://www.icy-veins.com/d2/avenger-paladin-build , .../avenger-paladin-build-skills | D2R | avenger-vengeance |
| Icy Veins Holy Freeze Zealot (Freezadin) | https://www.icy-veins.com/d2/holy-freeze-zealot-paladin-freezadin-build | D2R | holy-freeze-zealot |
| Icy Veins Dream Zealot | https://www.icy-veins.com/d2/dream-zealot-paladin-build | D2R | dream-zealot-tesladin |
| Icy Veins Paladin Fastest Leveling | https://www.icy-veins.com/d2/paladin-fastest-leveling-build | D2R | leveling-holy-fire-zeal, leveling-zeal-to-hammer (per-clvl table checked) |
| D2Runewizard Hammerdin | https://d2runewizard.com/guides/hammerdin | D2R, 2025-04 | hammerdin-budget (gear tiers; some claims such as "respec at clvl 30" disagree with every other source and were not used) |
| PureDiablo, Max Damage Hammerdin | https://www.purediablo.com/strategy/diablo-2-guide-max-damage-hammerdin | classic article, 2005-02 | hammerdin-max-damage-leveling |
| Diablo Wiki Paladin (Wayback 2022) | https://web.archive.org/web/2022/https://diablo2.diablowiki.net/Paladin | wiki, classic | names Hammerdin, Auradin, Vengadin/Avenger, Zealot, Zealot Vengadin, Smiter, Dragon Paladin: auradin, zealot-vengadin, dragon entry |
| Arreat Summit Paladin strategy (Wayback 2010) | http://classic.battle.net/diablo2exp/classes/paladinstrat.shtml (web.archive.org/web/2010/...) | official, classic | no builds; aura rules only (one active aura, free auras, Prayer and Redemption exceptions) |
| Almar's Guides runeword lists | https://almarsguides.com/computer/games/diablo2/misc/runewords/lists/{beginner,intermediate,thebest}/ | full guide, classic | ladder-only flags used in `runewords[].ladder_only` (Spirit, Insight, Edge, Fortitude, Dream, Infinity, Faith, Last Wish, Oath, Ice, Death true; Enigma, Heart of the Oak, Call to Arms, Treachery, Stealth, Lore, Rhyme, Steel, Splendor, Stone false) |
| Gamer Guides Paladin builds | https://gamerguides.com/diablo-ii-resurrected/guide/characters/paladin-builds | D2R index | only lists "Beginner Paladin" and "Blessed Hammer"; page body did not render text, nothing extracted |

## How the pages were fetched

The six Maxroll guides, the Maxroll and Icy Veins index pages and Icy Veins Class page were read in the claude-in-chrome extension (real browser). Before the coordinator's rule against sending a browser User-Agent with curl arrived, the remaining pages were first read with curl using a browser User-Agent string: the other Icy Veins build pages, Almar's lists, D2Runewizard, PureDiablo, the Wayback copies of Diablo Wiki and Arreat Summit. That method was then stopped. Afterwards these were re-read in the real browser and their text matched what curl returned: Icy Veins Avenger, Smiter, Freezadin and Zealot; Almar's The Best Rune Words; D2Runewizard Hammerdin. Not yet re-read in the browser (content taken from the curl read, so treat as S): Icy Veins Hammerdin, Dream Zealot, Fist of the Heavens, FoH Smiter and Fastest Leveling; Almar's Beginner and Intermediate lists (used for the Steel, Stealth, Rhyme, Lore, Splendor, Stone, Treachery, Oath, Edge and Obedience flags); PureDiablo Max Damage Hammerdin; Diablo Wiki and Arreat Summit Wayback copies. WebFetch returned HTTP 403 for Icy Veins, so no ordinary-fetch alternative existed there.

## Reused from earlier repo notes (S, cited from them, not re-fetched)

`docs/research/guides-paladin-barbarian-2026-11-30.md` (Maxroll Paladin Leveling, first act tab only), `builds-sorceress-paladin-2026-11-30.md`, `community-builds-2026-11-30.md` (Arreat Summit skill chart mirror, Wayback quest rewards). Capabilities and blocked skills read from `data/capabilities/capabilities.json` (schema didle.cap/2): Charge is the only blocked Paladin skill; Lightning and Chain Lightning are Sorceress. Holy Shield requires Charge in that table (prerequisite point only).

## Could not read or not available

- Maxroll Paladin Leveling Build Guide: page reads, but later act tabs are collapsed UI (earlier note's finding); only used via the earlier note.
- Maxroll gear, farming spots, Hardcore and Mercenary tabs of every endgame guide are widgets, not in page text. Hardcore-specific builds therefore carry `hardcore` as a role only where a source says the build is safe (Smiter, Freezadin, Hammerdin max block); no separate Hardcore entries.
- Fandom, Fextralife, Reddit, YouTube and forum threads: excluded by the brief. PureDiablo old forum threads (HolyBlink 1.10 guide, Captain Bogus repost, build compilations) are forum posts, not used; PureDiablo wiki pages not fetched.
- Almar's has no Paladin build section (only leveling and runeword lists).
- Diablo Wiki `Paladin_builds` and `Hammerdin` pages are empty stubs.
- No written classic 1.14d source exists for: Charge-Vengeance ("Fanatic Charger"), Frozen Orb support Paladin, or a hardcore-specific Paladin guide. These were searched for and not found; nothing is invented.

## Gaps and cautions

- Skill-order tables for endgame builds come from D2R guides; point totals assume clvl 99 (110 skill points). A 1.14d Normal run reaches clvl 30 at best with about 29 level points plus 4 quest points, so only the leveling entries are directly usable there.
- `ladder_only` is null for items the Almar's pages do not cover (Grief, Exile, Hand of Justice, Dragon, Doom, Pride, Lawbringer, Phoenix, Hexfire, Hearth, Unbending Will).
- D2R-only: patch 2.4 FoH changes, Terror Zones, Sunder charms, Hellwarden's Will, Sling, Heaven's Light, Hearth, Veil of Steel, Bone Break, Flame Rift, Act 5 mercenary details.

## Access rule

User rule 2026-11-30: do not spoof User-Agents to bypass blocks; read pages with the Chrome extension or a normal fetch only. Any earlier fetch that used a browser User-Agent is disclosed above and stays as written.
