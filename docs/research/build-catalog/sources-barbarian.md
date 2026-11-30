# Barbarian build catalog: sources

> status: current (card catalog-barbarian, 2026-11-30). Feeds `barbarian.json` in this directory. Docs only, nothing verified live. Access date of every row below is 2026-11-30 unless marked "reused".

Method: pages read in the claude-in-chrome extension (own tab, read-only, no logins), plus two earlier research notes in this repo for pages not re-fetched. D2R-only content is flagged in the JSON as `versions: ["d2r"]` or in notes.

## Pages read

| Source | URL | What | Builds extracted |
|---|---|---|---|
| Maxroll build list | https://maxroll.gg/d2/build-guides | list of Barbarian pages (Season 16) | page inventory |
| Maxroll Werewolf | https://maxroll.gg/d2/guides/werewolf-barbarian | full text, gear tabs not extracted | werewolf |
| Maxroll Leap Attack | https://maxroll.gg/d2/guides/leap-attack-barbarian-guide | full text, gear tabs not extracted | leap-attack |
| Maxroll Berserk | https://maxroll.gg/d2/guides/berserk-barbarian | full text | berserk-pit-zerker |
| Maxroll Gold Find | https://maxroll.gg/d2/guides/gold-find-barbarian | full text | gold-find |
| Maxroll Whirlwind, Frenzy, War Cry, Double Throw, Barbarian Leveling | `.../whirlwind-barbarian-guide`, `frenzy-barbarian`, `war-cry-barbarian`, `double-throw-barbarian-guide`, `barbarian-leveling` | REUSED from docs/research/builds-amazon-assassin-barbarian-2026-11-30.md and guides-paladin-barbarian-2026-11-30.md, not re-fetched | whirlwind, frenzy, war-cry-singer, double-throw, singer-leveling |
| Icy Veins class page | https://www.icy-veins.com/d2/barbarian-class-and-builds | build list (six builds plus leveling) | inventory |
| Icy Veins Berserk | https://www.icy-veins.com/d2/berserk-barbarian-build | full | berserk-pit-zerker |
| Icy Veins Frenzy | https://www.icy-veins.com/d2/frenzy-barbarian-build | full | frenzy |
| Icy Veins Throw | https://www.icy-veins.com/d2/throw-barbarian-build | full | double-throw |
| Icy Veins Gold Find | https://www.icy-veins.com/d2/gold-find-barbarian-build | full | gold-find |
| Icy Veins Whirlwind | https://www.icy-veins.com/d2/whirlwind-barbarian-build | full | whirlwind |
| Icy Veins War Cry (Singer) | https://www.icy-veins.com/d2/war-cry-barbarian-singer-build | full | war-cry-singer |
| Icy Veins Fastest Leveling | https://www.icy-veins.com/d2/barbarian-fastest-leveling-build | full level table 2-75 | singer-leveling |
| Arreat Summit Barbarian | https://classic.battle.net/diablo2exp/classes/barbarian.shtml | starting stats (Str 30, Dex 20, Vit 25, Ene 10), per-level gains | stats basis |
| Arreat Summit Strategy | https://classic.battle.net/diablo2exp/classes/barbarianstrat.shtml | warcry stacking rules, Battle Command first | frenzy, buffs |
| PureDiablo category | https://www.purediablo.com/strategycats/barbarian (pages 1, 2) | 15 guides listed | inventory |
| PD Wolfbarb | https://www.purediablo.com/strategy/wolfbarb-guide | full | werewolf |
| PD Berserk/Concentrate/Whirlwind | https://www.purediablo.com/strategy/diablo-2-barbarian-guide-berserk-concentrate-whirlwind | full | two-hander-war-cry-starter, concentrate, whirlwind |
| PD Throw Barb | https://www.purediablo.com/strategy/diablo-2-barbarian-throw-barb-guide | skill distribution section only | double-throw |
| PD Ash's Frenzy | https://www.purediablo.com/strategy/ashs-comprehensive-guide-to-frenzy | intro, skills, stats only | frenzy |
| PD Concentrate Barbarian | https://www.purediablo.com/strategy/concentrate-barbarian | intro only (59k chars, rest unread) | concentrate (UNVERIFIED) |
| PD Vitabarb | https://www.purediablo.com/strategy/diablo-2-guide-vitabarb | intro, attributes, skills | vitabarb-frenzy-hc |
| PD 1.10 HC Berserker | https://www.purediablo.com/strategy/diablo-2-guide-1-10-hc-barbarian-berserker-guide | build summary only | hc-berserker |
| PD WW Barbarian | https://www.purediablo.com/strategy/diablo-2-guide-ww-barb | intro only | whirlwind (context) |
| PD Iron Man | https://www.purediablo.com/strategy/diablo-2-guide-iron-man-barbarian | intro, must-have skills | iron-man (UNVERIFIED) |
| PD Magical Barbarians | https://www.purediablo.com/strategy/the-magical-barbarians | table of contents and intro | magibarb (UNVERIFIED) |
| PD Barbarian IK v1.1 | https://www.purediablo.com/strategy/diablo-2-guide-barbarian-ik-guide-v1-1 | intro and weapon | immortal-king-ww (UNVERIFIED) |
| Diablo Wiki Category:Barbarian | https://diablo2.diablowiki.net/Category:Barbarian | skill and FAQ pages only | none (no builds) |

## Listed but not read

- PD Magic Find Immortal King Barbarian, PD Iron Berserker Guide v1.00 (1.10 era): out of context budget; the HC Berserker summary covers the Berserker line.
- Maxroll gear, farming and hardcore tabs of every build: not extracted by the page-text tool.

## Not found or blocked

- Almar's Guides: `/diablo2/guides/barbarian` returns 404 and the class listing exposed no Barbarian links in the extension.
- d2runewizard guides list (`/guides`): no Barbarian entries returned by the link scan.
- Icy Veins singer slug guesses (`war-cry-barbarian-build`, `singer-barbarian-build`): 404; the real slug is `war-cry-barbarian-singer-build`.
- Diablo Wiki `Category:Barbarian_Builds`: empty category.
- No page was bot-walled for this class; no CAPTCHA was met and no fake browser header was used.

## Access rule

User rule 2026-11-30: do not spoof User-Agents to bypass blocks; read pages with the Chrome extension or a normal fetch only. Any earlier fetch that used a browser User-Agent is disclosed above and stays as written.
