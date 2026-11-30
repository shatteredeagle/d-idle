# Necromancer build catalog: sources

> status: research, 2026-11-30. Docs only. Author: Claude (d2lod-bot research agent, internal run, branch `agent/catalog-necromancer`). Data: `docs/research/build-catalog/necromancer.json` (23 entries). Consumer: the build catalog loader card (`catalogtool`) and the Necromancer picker notes.

Tags: V = page fetched and read in full (or the named sections) on 2026-11-30; S = snippet or search summary only; U = unverified or from memory. Target is classic 1.14d; D2R-only facts are flagged in each entry's `notes`. Fetched with plain `curl` and a browser User-Agent (no browser extension needed).

## Pages read

| Id | URL | Tag | What | Builds extracted |
|---|---|---|---|---|
| MX-BS | https://maxroll.gg/d2/guides/bone-spear-necromancer | V | Season 16 endgame guide: skills, Starter/Standard/Hardcore variants, stats, merc | bone-spear-prison, starter-bone-spear-budget, hardcore-bone-armor-block |
| MX-SU | https://maxroll.gg/d2/guides/summoner-necromancer-guide | V | Season 16 Summoner: Starter/Standard/Damage-Ubers/Hardcore | summoner-skeleton-ce, summoner-uber-damage, hardcore |
| MX-PN | https://maxroll.gg/d2/guides/poison-nova-necromancer | V | Season 16 Poison Nova: Starter/Standard/Magic Find | poison-nova-ce, poison-nova-pit-mf |
| MX-CE | https://maxroll.gg/d2/guides/corpse-explosion-necromancer | V | Season 11 (archived) Mercenary Corpse Explosion MF build | corpse-explosion-mercenary-mf |
| MX-LV | https://maxroll.gg/d2/guides/necromancer-leveling | V | Leveling (Teeth to Bone Spear, Countess runes, boss trick) | teeth-bone-spear-leveler, iron-maiden-boss-leveler |
| IV-BO | https://www.icy-veins.com/d2/bone-necromancer-build | V | Bone Necromancer skills, gear, merc, early leveling | bone-spear-prison, leveler |
| IV-SU | https://www.icy-veins.com/d2/summoner-necromancer-build | V | Summoner skills, gear, breakpoints, merc, early leveling | summoner-skeleton-ce, fishymancer |
| IV-SK | https://www.icy-veins.com/d2/summoner-necromancer-build-skills | V | Summoner skill discussion (optional skills) | summoner, fishymancer |
| IV-PO | https://www.icy-veins.com/d2/poison-necromancer-build | V | Poison Necromancer skills, gear, respec at clvl 30 | poison-nova-ce |
| IV-LV | https://www.icy-veins.com/d2/necromancer-fastest-leveling-build | V | clvl-by-clvl Bone leveling table | teeth-bone-spear-leveler |
| AS | https://classic.battle.net/diablo2exp/classes/necromancerstrat.shtml | V | Blizzard Arreat Summit class strategy (summons, curses, CE, Bone Spear) | context for all; golem and curse claims |
| PD-FI | https://www.purediablo.com/strategy/necromancer-fishymancer-build-guide | V | Fishymancer starter guide (2021, v1.13+) | fishymancer |
| PD-EN | https://www.purediablo.com/strategy/diablo-2-guide-encyclopedia-necromantica | V | Encyclopedia Necromantica (1.10 era): bone, poison, summoner, themed builds | poison-revive-skeleton, poison-curse-attract-ce, poison-armor-wall-prison, poison-dagger-melee, poison-skeleton-hybrid, overlord-golem-summoner, max-summons-revive-army, lord-of-mages, bowmancer-themed, mojomancer-curse, bone-summon-hybrid-revive |
| PD-BS | https://www.purediablo.com/strategy/bone-summon-v-2-0 | V | Bone/Summon Necromancer v2.0 (2006) | bone-summon-hybrid-revive |
| PD-CM | https://www.purediablo.com/?p=1059 | V | Commandomancer (melee with auras, 1.10 era) | commandomancer-melee-aura |
| AL-BM | https://almarsguides.com/Computer/Games/Diablo2/Builds/Necromancer/Builds/PoisonandBone/Bonemancer/ | V | Bonemancer build (skills, gear, merc notes) | bone-spear-prison, bone-summon-hybrid-revive |
| AL-30 | https://almarsguides.com/Computer/Games/Diablo2/Builds/Necromancer/Builds/PoisonandBone/Levels1-30/ | V | Bone Necromancer clvl 1-30 plan | leveler, iron-maiden-boss-leveler |
| AL-ST | https://www.almarsguides.com/Computer/Games/Diablo2/Builds/Necromancer/StartingOut | V | Starting guide (Teeth, Summoner AFK leveling) | leveler |
| GL-GO | https://gameslikefinder.com/article/diablo-2-best-golem/ | V | Golem comparison; unlock levels (secondary fan site) | overlord-golem-summoner |
| D2RW | https://d2runewizard.com/guides | V | Guide index only; no Necromancer builds | none |
| IV-HOME | https://www.icy-veins.com/d2/necromancer-class-and-builds | V | Class page; lists three builds (Bone, Poison, Summoner) | confirmed the full set Icy Veins offers |

Prior reuse: `docs/research/builds-druid-necromancer-2026-11-30.md` (clvl gates from `data/capabilities/capabilities.json`, S there; quest and respec notes) and `docs/research/guides-druid-necromancer-2026-11-30.md`. Skill gates and the "no Necromancer skill is blocked" fact were re-read from `data/capabilities/capabilities.json` (V; blocked skills are Lightning, Chain Lightning, Charge only).

## Pages not read or not useful

| Page | Why |
|---|---|
| Diablo Wiki (Fandom), Fextralife | Blocked for automated fetches (known; Fextralife listed only in search results, not read) |
| Diablo Wiki (diablowiki.net) | 403 on curl |
| rankedboost.com Necromancer builds | Fetched but a content-farm page with no usable build detail; no claim taken |
| PureDiablo forum threads, Reddit | Excluded by the brief |
| Almar's: separate Summoner, Poison pages | No such URLs found (404 on guesses); only Bonemancer, Levels 1-30 and the starting guide exist in the indexes seen |
| PureDiablo "Angst's Bone/Summon 1.10" and "Nightfish skelemancer" | Referenced by PD-EN and PD-FI but not fetched; claims are marked U or SRC through the Encyclopedia only |
| Windows Central, PCGamesN, GameRant, Dexerto, Progameguides, dbltap | Seen in search results (S); beginner roundups, not fetched, no claim taken |
| Path of Diablo 2 builds (odealo) | Not classic 1.14d (PD2 mod); excluded |
| Arreat Summit skill pages for golems and curses | URLs answer 200 but are generic; not used |

## Gaps and open questions

- Fire Golem tank builds: no full written build guide was found; only golem unlock levels and one-line suggestions (GL-GO, AS, PD-EN). The `overlord-golem-summoner` entry is a sketch and marked DISAGREE and U on allocation.
- Whether 1.14d Poison Nova or Corpse Explosion re-hit under d2d (a nova-shape watch item) is not checked here.
- The 1.14d Normal mercenary choice for any build, and Eruption-style cooldown questions, remain open; no source gives a Normal-only plan.
- Guides assume three respecs (D2R Token of Absolution); 1.14d has one (Den of Evil reward). Entries with `respec` "one" spend that single respec, and several (Bone Spear, Poison Nova) also expect a clvl 28-30 respec, which fits one.

## Access rule

User rule 2026-11-30: do not spoof User-Agents to bypass blocks; read pages with the Chrome extension or a normal fetch only. Any earlier fetch that used a browser User-Agent is disclosed above and stays as written.
