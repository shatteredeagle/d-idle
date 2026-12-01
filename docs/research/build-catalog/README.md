# Offline build catalog: how to read it

> status: research data, decides nothing. Keys and rules: SCHEMA.md. Generated overview: INDEX.md (`python3 -I tools/buildcatalog/check.py --index`).

One JSON array per class (`<class>.json`) plus `sources-<class>.md` (pages read, pages blocked, how they were read). Entries are written from public guides in our own words. Everything here is game knowledge from written sources: nothing was run in the game, so treat it as S (secondary) until a card verifies a build live.

## Reading an entry

- `roles`: what the build is for (leveling, farm, boss, mf, clear, pvp, hardcore, uber).
- `tags`: closed vocabulary in SCHEMA.md. `early-online` means `online_clvl` is 24 or lower; `late-online` means higher. `teleport` includes Enigma teleport.
- `leveling_viability` 1 to 5: how well the build levels a fresh hero in Normal without gear or respec (1 = painful, 3 = playable with care, 5 = smooth from clvl 1).
- `bot_suitability.score` 1 to 5: how well our bot could run it (1 = needs skills or tricks we cannot do, 3 = workable with new drivers, 5 = simple rotation on supported skills); `notes` says why.
- `blocked_skills_needed`: skills the build needs that our d2d cannot run, prerequisite points included (`Holy Shield: prerequisite Charge`). A non-empty list caps the bot score in practice.
- `confidence`: SRC (one source), CONSENSUS (several agree), DISAGREE (sources conflict, see `notes`), UNVERIFIED.
- `runewords[].ladder_only` is null when unchecked or when classes disagreed; do not use it for decisions.

## Querying

```
python3 -I -c "
import json
d = json.load(open('docs/research/build-catalog/paladin.json'))
for e in d:
    if 'leveling' in e['roles'] and not e['blocked_skills_needed']:
        print(e['id'], e['leveling_viability'], e['bot_suitability']['score'])"
```

All classes at once, best bot candidates first:

```
python3 -I -c "
import glob, json
rows = [e for p in glob.glob('docs/research/build-catalog/[a-z]*.json') if 'sources' not in p for e in json.load(open(p))]
rows = [e for e in rows if 'melee' in e['tags'] and e['gear_dependence'] == 'low']
for e in sorted(rows, key=lambda e: -e['bot_suitability']['score'])[:10]:
    print(e['bot_suitability']['score'], e['id'], e['blocked_skills_needed'])"
```

With jq: `jq -r '.[] | select(.tags | index("budget")) | .id' docs/research/build-catalog/amazon.json`.

## Sources rule

Full written guides, official pages and wikis only: no forum posts, no videos. Every entry lists its pages with the access date. Pages are read with the Chrome extension or a normal fetch; user rule 2026-11-30: never spoof a User-Agent to get past a block. Blocked pages are listed in `sources-<class>.md` as not read.

## Adding a build

1. Append an entry to `<class>.json` (id starts with `<class>-`, keys exactly as in SCHEMA.md).
2. Add its pages to `sources-<class>.md`.
3. Run `python3 -I tools/buildcatalog/check.py`, then `--index`, then `--check-index`, then `python3 -I -m unittest discover -s tools/buildcatalog`.
4. Look every needed skill up in `data/capabilities/capabilities.json` and fill `blocked_skills_needed`.

## Known gaps

- Skills missing from `data/capabilities/capabilities.json` are not flagged in `blocked_skills_needed`: the Assassin traps (Fire Blast, Shock Web, Wake of Fire, Phoenix Strike, Dragon Flight), Burst of Speed, the free-text skill names with annotations in Assassin `leveling_path` (for example "Fire Blast (10)"), and Weapon Mastery.
- `necromancer-poison-dagger-melee` carries both `tanky` and `glass-cannon`; left as the researcher wrote it.
- Druid skill-name aliases used to match the table are secondary knowledge, not verified: Poison Creeper = Plague Poppy, Carrion Vine = Cycle of Life, Solar Creeper = Vines, Summon Dire Wolf = Summon Fenris, Fissure = Eruption, Werewolf/Werebear = Wearwolf/Wearbear, Lycanthropy = Shape Shifting.
- `blocked_skills_needed` is read from the table only (a skill is flagged when its row is blocked or has driver none, or a prerequisite is); the table itself is partly secondary.
