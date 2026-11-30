# Offline build catalog: schema

One file per class, `docs/research/build-catalog/<class>.json`, class in `amazon assassin barbarian druid necromancer paladin sorceress`. Each file is a JSON array of build entries. Validate with `python3 -I tools/buildcatalog/check.py`; `--index` regenerates `INDEX.md`, `--check-index` verifies it is current.

Rules: sources are full written guides or official pages (no forum posts, no videos); no private host names; summaries in your own words (skill orders, stat numbers and gear names are facts, prose is not copied).

## Keys (all required unless marked optional)

| key | type / values |
|---|---|
| `id` | kebab slug, unique across the catalog, starts with `<class>-` |
| `class` | one of the seven classes, must match the file name |
| `name` | string |
| `aliases` | list of strings |
| `summary` | string, at most 300 chars |
| `roles` | list of: leveling, farm, boss, mf, clear, pvp, hardcore, uber |
| `versions` | list of: classic_1_14d, d2r, both_same |
| `difficulty_focus` | list of: normal, nightmare, hell |
| `tags` | list from the closed vocabulary below |
| `leveling_viability` | integer 1-5: how well it levels a fresh hero in Normal without gear or respec |
| `bot_suitability` | `{score: 1-5, notes: string}` |
| `gear_dependence` | low, medium, high |
| `respec` | none, one, multiple |
| `online_clvl` | integer |
| `leveling_path` | list of `{clvl_from, clvl_to, skills: [string], note}` |
| `endgame_allocation` | optional, object skill -> integer points |
| `stats` | object with `strength`, `dexterity`, `vitality`, `energy` guidance strings |
| `key_gear` | list of strings |
| `runewords` | list of `{name, ladder_only: bool|null}`; `ladder_only` null when unchecked or when the sources disagree |
| `mercenary` | string |
| `strengths`, `weaknesses` | lists of strings |
| `blocked_skills_needed` | list of `'<Skill>: blocked'`, `'<Skill>: no driver'` or `'<Skill>: prerequisite <Skill>'`; skill names as in `data/capabilities/capabilities.json`; lists every skill the build needs that our d2d cannot run, INCLUDING prerequisite points (Holy Shield needs Charge); empty list when none |
| `sources` | list (at least 1) of `{name, url, type: official|fullguide|wiki, accessed: 'YYYY-MM-DD', version: classic|d2r|both}` |
| `confidence` | SRC, CONSENSUS, DISAGREE, UNVERIFIED |
| `notes` | optional string |

## Derived tags (kept consistent across classes)

`early-online` when `online_clvl` is 24 or lower, else `late-online` (exactly one of the two); `teleport` for every Sorceress and for any build with Enigma in its runewords or key gear; `ammo-needed` when the tags have `bow` or `throwing`; `throwing` whenever `javelin` and `ranged` both appear; a melee, throwing, bow or martial-arts build has at least one damage tag (`physical`, `fire`, `cold`, `lightning`, `poison`, `magic`).

## Closed tag vocabulary

melee, ranged, caster, summoner, trap, aura, curse, shapeshift, throwing, spear, bow, javelin, martial-arts, two-hand, dual-wield, shield, fire, cold, lightning, poison, magic, physical, bone, teleport, kiting, tanky, glass-cannon, no-respec, budget, early-online, late-online, mana-hungry, ammo-needed

Unknown tags, keys or enum values fail the check; extra keys are rejected.
