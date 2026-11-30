# Sorceress build catalog: sources read

> status: research, 2026-11-30, docs only. Author: Claude (Sonnet 5.5), internal agent run, card `catalog-sorceress`. Output: `sorceress.json` (27 entries, schema `SCHEMA.md` on branch `agent/catalogtool`, validated with `tools/buildcatalog/check.py` from that branch). All pages accessed 2026-11-30. Target is classic 1.14d; almost every modern guide is Diablo II Resurrected (D2R, Season 16 patch notes); the `versions` field of each entry says which.

Access method: Maxroll through the headless browser helper on the worker host (page text only; the gear and planner tabs are not in the text, so key gear for Maxroll entries is thin and tagged by what the text names); Icy Veins and Diablo Wiki through the Chrome extension in an own tab; PureDiablo, d2runewizard, Arreat Summit and d2tomb through plain HTTP. Disclosure: for those plain-HTTP fetches I first sent a browser-style User-Agent string with curl; afterwards I re-tested the same pages with the default client and all returned 200 with the same content, so nothing was behind a block, but the header was unnecessary and was not used further after the coordinator's rule. Nothing was logged in, no CAPTCHA touched.

Claim tags used in the entries: `SRC` one guide, `CONSENSUS` two or more, `DISAGREE`, `UNVERIFIED`. Skill order and numbers are facts from the guides; the summaries are my own wording.

## Pages read, with builds extracted

| Source | URL | Content | Entries |
|---|---|---|---|
| Maxroll build index | https://maxroll.gg/d2/build-guides | list of the Sorceress guides (13) | index only |
| Maxroll Blizzard | https://maxroll.gg/d2/guides/blizzard-sorceress | skill order, pros/cons, merc | blizzard |
| Maxroll Frozen Orb | https://maxroll.gg/d2/guides/frozen-orb-sorceress | skill order | frozen-orb |
| Maxroll Frozen Orb Meteor | https://maxroll.gg/d2/guides/frozen-orb-meteor-sorceress | skill order | meteorb |
| Maxroll Fire Ball Meteor | https://maxroll.gg/d2/guides/meteor-sorceress | skill order | fireball-meteor |
| Maxroll Fire Wall | https://maxroll.gg/d2/guides/fire-wall-sorceress-guide | skill order | fire-wall |
| Maxroll Hydra | https://maxroll.gg/d2/guides/hydra-sorceress | skill order | hydra |
| Maxroll Lightning | https://maxroll.gg/d2/guides/lightning-sorceress | skill order | lightning |
| Maxroll Nova | https://maxroll.gg/d2/guides/nova-sorceress-guide | skill order, variants | nova |
| Maxroll Frost Nova | https://maxroll.gg/d2/guides/frost-nova-sorceress | skill order | frost-nova |
| Maxroll Enchant | https://maxroll.gg/d2/guides/enchant-sorceress | skill order | enchant-demon-machine |
| Maxroll Zeal | https://maxroll.gg/d2/guides/zeal-sorceress | skill order, Passion/Dreams | zeal |
| Maxroll Werebear | https://maxroll.gg/d2/guides/werebear-sorceress | skill order, Beast | werebear |
| Maxroll Leveling | https://maxroll.gg/d2/guides/sorceress-leveling | per-clvl table (D2R) | leveling-nova-to-cold |
| Icy Veins class hub | https://www.icy-veins.com/d2/sorceress-class-and-builds | list of six builds plus fast leveling | index only |
| Icy Veins Bear | https://www.icy-veins.com/d2/bear-sorceress-build | skills, gear, early leveling | werebear |
| Icy Veins Hydra Orb | https://www.icy-veins.com/d2/hydra-orb-sorceress-build | skills, gear | hydra-orb |
| Icy Veins Blizzard Orb | https://www.icy-veins.com/d2/blizzard-frozen-orb-sorceress-build | skills, gear | blizzard-orb |
| Icy Veins Nova | https://www.icy-veins.com/d2/nova-sorceress-build | skills, gear | nova |
| Icy Veins Fireball | https://www.icy-veins.com/d2/fireball-sorceress-build | skills, early leveling | fireball-meteor |
| d2runewizard Blizzard | https://d2runewizard.com/guides/blizzard-sorc | gear tiers, leveling note | blizzard |
| d2runewizard Fortitude Nova | https://d2runewizard.com/guides/fortitude-nova-sorceress | build rationale | fortitude-nova |
| PureDiablo (classic v1.10 era) | https://www.purediablo.com/strategy/ plus slugs: blizzard-sorceress-guide, diablo-2-guide-sorceress-v1-10, diablo-2-guide-sorceress-v1-10-pvp, diablo-2-guide-blizzballer-v1-10, diablo-2-sorceress-guide-blizzball-meteorb (intro only), meteorb-sorceress-guide, diablo-2-guide-vegas-mf-sorceress, lightning-sorceress, diablo-2-guide-sorceress-charged-boltress, 200-fast-cast-charged-boltress-sorceress, chain-lighting-frozen-orb-sorceress-v1-0, blova-sorceress, mongojerrys-1-10-enchantress-guide, executress-sorceress, diablo-2-guide-melee-sorceress-guide-1-10, lower-kurast-running-sorceress, diablo-2-hardcore-sorceress-guide (pages 2, 3, 5) | classic written guides, skill splits and gear | blizzard, blizzard-pvp, blizzball, meteorb, lightning, charged-boltress, charged-bolt-200-fcr, chain-lightning-frozen-orb, blova, enchantress-party, executress, melee-werebear, blizzard-lower-kurast-runner, hardcore-static-field |
| PureDiablo category | https://www.purediablo.com/strategycats/sorceress | list of 19 guides across 2 pages | index |
| Arreat Summit (Blizzard, official) | https://classic.battle.net/diablo2exp/classes/sorceressstrat.shtml | general class advice, no builds; mentions Warmth, Static Field, Act 2 or 5 mercenaries | none |
| Diablo Wiki | https://diablo2.diablowiki.net/Category:Sorceress and `Category:Sorceress_Builds` | only skill pages; the Builds category is empty | none |
| d2tomb strategy | https://www.d2tomb.com/sor_strategy.shtml | user-submitted tips (about 1.09 era), loose skill advice | none (not a full guide) |
| PlanetDiablo archive | https://gamespy-archives.quaddicted.com/sites/www.planetdiablo.com/diablo2/characters/sorceress/strategy/quicktips/index.html | user tips | none |

Read through earlier research notes (not re-fetched here): `docs/research/builds-sorceress-paladin-2026-11-30.md`, `docs/research/sorc-guides-2026-11-30.md`.

## Pages not read, and why

- Icy Veins Blizzard, Lightning, Enchantress, Meteorb (Meteor/Frozen Orb) build pages and the Fastest Leveling page: not opened this run (budget); covered by the Maxroll equivalents and the earlier note. Headless access to Icy Veins is behind a security check, so it was done in the Chrome extension only.
- Fextralife, Fandom, Reddit, YouTube and Maxroll's community planner: excluded by the brief.
- Almar's Guides: the Diablo 2 index lists farming, quests, crafting and misc guides only; no Sorceress build guide found.
- Diablo Wiki: no Sorceress builds exist (see table).
- Rankedboost: a skill reference page only, not a build guide.
- Maxroll "see more results" (older entries beyond the first 70 on the index): not expanded.
- Maxroll gear tabs and skill-planner tabs: not present in the fetched text.

## Open questions

- Which item makes the Melee Werebear Enchantress (1.10 guide) a Werebear: not stated in the part read (UNVERIFIED).
- Ladder-only flags use the repo's `docs/sme/builds-gear.md` section 0 list (Spirit, Insight, Fortitude, Infinity, Dream and others flagged; Beast, Enigma, Heart of the Oak, Stealth, Lore, Ancients' Pledge not); Passion and Leaf were not in it, so they are `null`.
- bot_suitability scores and leveling_viability are my judgement from capabilities.json drivers (Lightning and Chain Lightning blocked; Fire Wall, Hydra, Enchant, Frozen Orb, Telekinesis, Inferno, Blaze have no delivery driver) and the guides' level gates.

## Access rule

User rule 2026-11-30: do not spoof User-Agents to bypass blocks; read pages with the Chrome extension or a normal fetch only. Any earlier fetch that used a browser User-Agent is disclosed above and stays as written.
