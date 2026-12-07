# Nav template coverage: the per-template navigation proof

> status: current. Cards navtemplate (TASK-11300) and navtemplate2 (TASK-11742: presets 120/121, Act 3 renderer). Plan: [d2-level-generation-chunks-2026-12-07](research/d2-level-generation-chunks-2026-12-07.md) section 4, steps 1 to 5. Tool: `cmd/navtemplate`. Offline only; nothing verified live.
> Tags: V = shown by the run below (renderer checked against the d2d fork's generator), S = inferred, U = not shown.

## What it is

`navtemplate run` reads the level templates from the player's own MPQs at runtime (LvlPrest, LvlTypes, Levels, LvlMaze; every DS1 and its DT1s) and builds each template's walk grid: a subtile is blocked when its BlockWalk bit is set (the `internal/d2map` rule), cells join 8-connected without cutting a corner (the `cmd/navledger walk` rule). Nothing it reads is written to the repo: the tables below hold counts, level and def names, ids and pass/fail only. The d2d fork's `drlg-dump` (we run it, never copy it) is optional; with it the run also maps maze levels to their templates, checks the renderer against the generator, cross-checks whole generated maze levels, and samples outdoor levels.

```
D2_MPQ_DIR=<folder with the MPQs> D2_DRLG_DUMP=<fork build>/tools/drlg-dump/drlg-dump \
  go run ./cmd/navtemplate run -seeds 20 -calseeds 2 -genseeds 10 -outseeds 10 \
  -json /tmp/nt.json -failing /tmp/failing.json -md /tmp/nt.md -baseline data/navtemplate/failing.json
go run ./cmd/navtemplate check -current /tmp/failing.json     # CI mode: no game data, fails on a NEW failure
go run ./cmd/navtemplate show -def 289 -file 0               # one template as ASCII, terminal only
```

In the lab the MPQs are the d2d lab's data folder and `drlg-dump` comes from a build folder of the private fork (lab paths: the private ops repo). The committed baseline `data/navtemplate/failing.json` lists every non-pass outcome as `<kind>:<id>:<reason>` (ids only); `check` (and `run -baseline`) fails when a failure appears that the baseline does not list, and prints fixed ones. The run in this doc: 2026-12-07, about 6 minutes on the head box.

### Rendering rules (V: calibrated against drlg-dump, table "Renderer check")

- DS1 v4+ layers (walls with their orientation streams, floors); tile key (orientation, style bits 20..25, sequence bits 8..15); DT1 flags rows are stored bottom-up (index `(4-y)*5+x`).
- A def's DT1 list is its level type's files selected by Dt1Mask, then `Act1/Outdoors/Blank.dt1`, `Act1/Barracks/InvisWal.dt1` and `Act1/Barracks/Warp.dt1`, which the game appends to every room's list; each file's candidates come in reverse file order (the game builds its hash buckets by inserting at the front). A key with no tile of its own takes the list's first orientation 10 style 0 sequence 0 tile. (V: navtemplate2. Before this the renderer read the files in file order without the three appended ones, so the hidden style 49 marker walls of Mephisto's Durance and the Kurast temples took a blocking fallback from the Travincal walls; that was the whole Act 3 disagreement (10,667 subtiles, now 0; no DT1 flag was mis-read). The same fix took Act 2's dump-blocked-render-open count from 269 to 120 and Act 5's from 2,343 to 34, and Act 5's dump-open-render-blocked from 60 to 0.)
- A pickable tile is any candidate with rarity, else the first (the game's rarity roll). Worst case blocks a subtile when any pickable variant blocks it, best case only when all do.
- A cell without a visible floor (none, or the hidden style 30 sequence 0/1 FillBlanks floor) is blocked. A floor or wall word with bit 0x20000 blocks the whole cell (the Act 4 lava; without this rule the River of Flame renders as open lava). A key with no tile adds nothing (hidden marker walls).
- Orientation 3 also places orientation 4; orientations 10/11 with style 7 or less are warps (stairs, exits); 8/9 are door tiles. An Animate def places all frames of an animated key.
- Walk variants: worst with door tiles shut (pass), worst with doors open (door needed), best (collision differs).
- A preset level whose Levels.txt links all go by warp (Vis slots with a Warp, none with Warp -1: Arreat Summit, Nihlathak's Temple, the Kurast temples, Catacombs 4, Durance of Hate 3) has no border exit: only its warps are targets. A DS1 is one tile wider and taller than its level (drlg-dump level size = DS1 size - 1 for levels 26, 33, 102, 120, 121, 124, 131); the extra row and column are the neighbour's first tile, so edge runs stay on them for levels with border links.

## Answers to the open questions

1. **Do tile variants of one key differ in collision? Rarely, and never decisively (V).** Of the tile keys the templates use, 494 can roll more than one tile; 16 of those differ in a walk-blocking subtile (Act 1: 2, Act 2: 5, Act 3: 0, Act 4: 4, Act 5: 5), touching 92 templates. No template walk and no pair changes outcome between the best and the worst variant (reason "collision differs": 0). The worst case stays in the check because it costs nothing.
2. **Are openings at the same offset across a tileset? Yes for the ordinary maze tilesets, no for the shape-maker ones (V).** Cave, Crypt, Jail, Catacombs, Act 2 Sewer, Lair, Dungeon, Act 3 Sewer, Ice and Worldstone Keep have one opening shape per side (Tomb: N has 2). Barracks, the Harem and cellars, Mephisto's Durance, the Arcane Sanctuary, the Spider caves, the Act 5 temples and both lava tilesets have 2 to 5 shapes on some side. 37,064 of 38,197 link-compatible pairs (97 %) line up exactly; a shifted opening still joins when the floor behind it meets the other room's (all Barracks, Harem and Durance pairs pass).
3. **Does composition hold?** Every one of 700 generated maze levels (70 levels x 10 seeds, drlg-dump, all rooms up, doors open) joins all its warps (V). The split rooms (openings that join only through a neighbour) and the pair failures below therefore do not occur as sealed levels on those seeds.

## Findings by class

- **Door needed** (the executor opens doors, `clearObstacle`): 5 preset DS1 variants (Monastery Gate, Outer Cloister, Cathedral; the Kurast temples, Catacombs 4 and Durance of Hate 3 were edge runs of warp-only levels, now pass), 204 maze templates and 13,955 pairs of the Crypt, Barracks, Jail, Catacombs, Tomb, Lair and cellar tilesets. The Act 1 presets agree with the table's special gate and door rows (26 to 27, 33 to 32).
- **Split room**: 18 templates (Catacombs 3, Harem 1, Arcane 11, Spider 2, Act 3 Sewer 1): stairs or openings reach the rest only through a neighbour. Covered by the generator check above (S: only on the sampled seeds).
- **Presets 120 (Arreat Summit) and 121 (Nihlathak's Temple): a grid bug, not a missing mechanic (V, navtemplate2).** Both pass now. drlg-dump builds them as 20x28 and 22x27 tiles from 21x29 and 23x28 DS1s; the extra corner tile outside the level holds one lone floor tile (a hidden word, bit 31) that opened a 5x5 pocket on the N/E (120) and S/E (121) edge lines. The walk took that pocket for an edge exit and reported the warps, which join each other, as sealed. Both levels link only by warp (120: Ancients' Way and Worldstone Keep 1; 121: Halls of Anguish, entered by Anya's red portal), so they have no edge exit at all. No transition row was missing; act5.json is unchanged. Whether the Worldstone Keep warp waits on the Ancients is a quest gate, not a grid question (U, not checked here).
- **Opening missing / misaligned, sealed pairs**: only the shape-maker tilesets: Act 4 Lava (River of Flame: 25 templates, 577 pairs), Act 5 Lava (8, 32), the Arcane Sanctuary (1 template; 749 sealed and 69 misaligned pairs), the Spider caves (34 pairs) and the Act 5 temples (8 pairs). Their rooms are placed by fixed shapes (arms, bridges, lava fill), not by free link masks, so "every mask-compatible pair" overstates the joins that occur (S). The generator check passes on all their seeds.
- **Collision differs**: 0.

## Transition rows

Every walk row with a maze level at either end (164 rows) has template evidence (its tileset's template walks and pair checks, or a one-def maze walk for 61, 114, 116, 119). 6 rows join preset levels only (preset walks). 68 rows touch an outdoor level: no template evidence by design; they need the sampled corpus (step 4). 20 rows are portals or waypoints.

## Outdoor levels: sampling plan

Outdoor levels are not enumerable as maps. Their library is below (defs and DS1 files per act) and the drlg-dump sample shows 8x8 room counts per level. Plan (research doc step 4): drlg-dump K = 200 seeds per outdoor level per difficulty, walk every arrival to every exit and waypoint on the generated collision with the bot's planner; add targeted seeds for the rule paths (river with and without a bridge, cliff caves, the Den farthest, the Act 2 exit pairs, the Act 3 jungle cell graph). `navtemplate run -outseeds K` already produces the per-level dumps; the walk over them is the open step.

## What remains (U)

- Outdoor walk over the sampled corpus (above), and Nightmare and Hell layouts (drlg-dump ran on Normal).
- Door tiles are modelled as a whole blocked tile when shut; the real door unit is smaller (S).
- Town levels are walked (pass) but left out of the renderer check: drlg-dump's collision mode leaves most town rooms 0x01.
- Waypoints and boss spots are not targets yet (warps and border runs only).

## Result tables (generated by `navtemplate run` / `navtemplate report`)

### Renderer check against drlg-dump (interior subtiles, BlockWalk)

| act | levels | rooms | subtiles | agree | dump blocked, render open | dump open, render blocked | edge-tile disagreements |
|---|---|---|---|---|---|---|---|
| 1 | 30 | 4671 | 8818900 | 99.99 % | 396 | 0 | 887 |
| 2 | 28 | 6452 | 12981500 | 99.99 % | 120 | 0 | 634 |
| 3 | 19 | 2124 | 4152050 | 100.00 % | 0 | 0 | 0 |
| 4 | 1 | 3006 | 4809600 | 100.00 % | 0 | 0 | 150 |
| 5 | 22 | 11889 | 18943350 | 100.00 % | 34 | 0 | 106 |

### Coverage per act

Door needed: the walk joins only with door tiles open (the executor opens doors). Split room: the room's openings join only through its neighbours (the generator cross-check covers the composition). Fail: sealed pocket, opening missing or misaligned, collision differs.

| act | preset levels | preset DS1 variants | door needed | fail | maze tilesets | maze templates | door needed | split room | fail | room pairs | aligned | door needed | fail |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| 1 | 13 | 19 | 5 | 0 | 5 | 417 | 136 | 3 | 0 | 16098 | 15889 | 9439 | 0 |
| 2 | 4 | 5 | 0 | 0 | 7 | 327 | 68 | 12 | 1 | 11547 | 11339 | 4516 | 818 |
| 3 | 11 | 28 | 0 | 0 | 4 | 216 | 0 | 3 | 0 | 6067 | 5968 | 0 | 34 |
| 4 | 1 | 1 | 0 | 0 | 1 | 34 | 0 | 0 | 25 | 577 | 0 | 0 | 577 |
| 5 | 10 | 30 | 0 | 0 | 4 | 148 | 0 | 0 | 8 | 3908 | 3868 | 0 | 40 |
| all | 39 | 83 | 5 | 0 | 21 | 1142 | 204 | 18 | 34 | 38197 | 37064 | 13955 | 1469 |

### Preset levels (DrlgType 2)

| level | act | name | def | file | targets | result | detail | special row |
|---|---|---|---|---|---|---|---|---|
| 1 | 1 | Act 1 - Town | 1 | 0 | 1 | pass |  |  |
| 1 | 1 | Act 1 - Town | 1 | 1 | 1 | pass |  |  |
| 1 | 1 | Act 1 - Town | 1 | 2 | 1 | pass |  |  |
| 1 | 1 | Act 1 - Town | 1 | 3 | 1 | pass |  |  |
| 13 | 1 | Act 1 - Cave 2 Treasure | 104 | 0 | 1 | pass |  |  |
| 14 | 1 | Act 1 - Cave 3 Treasure | 105 | 0 | 1 | pass |  |  |
| 15 | 1 | Act 1 - Cave 4 Treasure | 106 | 0 | 1 | pass |  |  |
| 16 | 1 | Act 1 - Cave 5 Treasure | 107 | 0 | 1 | pass |  |  |
| 20 | 1 | Act 1 - Tower 2 | 164 | 0 | 2 | pass |  |  |
| 25 | 1 | Act 1 - Crypt 3 E | 159 | 0 | 2 | pass |  |  |
| 25 | 1 | Act 1 - Crypt 3 E | 159 | 1 | 2 | pass |  |  |
| 26 | 1 | Act 1 - Monastery | 165 | 0 | 2 | door needed | apart: N |  |
| 27 | 1 | Act 1 - Courtyard 1 | 166 | 0 | 3 | door needed | apart: N,S |  |
| 27 | 1 | Act 1 - Courtyard 1 | 166 | 1 | 3 | door needed | apart: N,W |  |
| 27 | 1 | Act 1 - Courtyard 1 | 166 | 2 | 4 | door needed | apart: E,N,S |  |
| 32 | 1 | Act 1 - Courtyard 2 | 256 | 0 | 4 | pass |  |  |
| 33 | 1 | Act 1 - Cathedral | 257 | 0 | 6 | door needed | apart: S |  |
| 37 | 1 | Act 1 - Catacombs 4 | 299 | 0 | 2 | pass |  |  |
| 38 | 1 | Act 1 - Tristram | 300 | 0 | 0 | pass |  |  |
| 40 | 2 | Act 2 - Town | 301 | 1 | 3 | pass |  |  |
| 40 | 2 | Act 2 - Town | 301 | 2 | 3 | pass |  |  |
| 50 | 2 | Act 2 - Harem | 353 | 0 | 3 | pass |  |  |
| 73 | 2 | Act 2 - Duriel's Lair | 481 | 0 | 0 | pass |  |  |
| 75 | 3 | Act 3 - Town | 529 | 0 | 1 | pass |  |  |
| 90 | 3 | Act 3 - Dungeon 1 Treasure | 703 | 0 | 2 | pass |  |  |
| 90 | 3 | Act 3 - Dungeon 1 Treasure | 703 | 1 | 2 | pass |  |  |
| 90 | 3 | Act 3 - Dungeon 1 Treasure | 703 | 2 | 2 | pass |  |  |
| 90 | 3 | Act 3 - Dungeon 1 Treasure | 703 | 3 | 2 | pass |  |  |
| 90 | 3 | Act 3 - Dungeon 1 Treasure | 703 | 4 | 2 | pass |  |  |
| 90 | 3 | Act 3 - Dungeon 1 Treasure | 703 | 5 | 2 | pass |  |  |
| 91 | 3 | Act 3 - Dungeon 2 Treasure | 704 | 0 | 2 | pass |  |  |
| 91 | 3 | Act 3 - Dungeon 2 Treasure | 704 | 1 | 2 | pass |  |  |
| 91 | 3 | Act 3 - Dungeon 2 Treasure | 704 | 2 | 2 | pass |  |  |
| 91 | 3 | Act 3 - Dungeon 2 Treasure | 704 | 3 | 2 | pass |  |  |
| 91 | 3 | Act 3 - Dungeon 2 Treasure | 704 | 4 | 2 | pass |  |  |
| 91 | 3 | Act 3 - Dungeon 2 Treasure | 704 | 5 | 2 | pass |  |  |
| 93 | 3 | Act 3 - Sewer 2 | 747 | 0 | 2 | pass |  |  |
| 94 | 3 | Act 3 - Temple 1 | 748 | 0 | 1 | pass |  |  |
| 94 | 3 | Act 3 - Temple 1 | 748 | 1 | 1 | pass |  |  |
| 94 | 3 | Act 3 - Temple 1 | 748 | 2 | 1 | pass |  |  |
| 95 | 3 | Act 3 - Temple 2 | 749 | 0 | 1 | pass |  |  |
| 95 | 3 | Act 3 - Temple 2 | 749 | 1 | 1 | pass |  |  |
| 96 | 3 | Act 3 - Temple 3 | 750 | 0 | 1 | pass |  |  |
| 96 | 3 | Act 3 - Temple 3 | 750 | 1 | 1 | pass |  |  |
| 97 | 3 | Act 3 - Temple 4 | 751 | 0 | 1 | pass |  |  |
| 97 | 3 | Act 3 - Temple 4 | 751 | 1 | 1 | pass |  |  |
| 98 | 3 | Act 3 - Temple 5 | 752 | 0 | 1 | pass |  |  |
| 98 | 3 | Act 3 - Temple 5 | 752 | 1 | 1 | pass |  |  |
| 99 | 3 | Act 3 - Temple 6 | 753 | 0 | 1 | pass |  |  |
| 99 | 3 | Act 3 - Temple 6 | 753 | 1 | 1 | pass |  |  |
| 102 | 3 | Act 3 - Mephisto 3 | 796 | 0 | 2 | pass |  |  |
| 103 | 4 | Act 4 - Town | 797 | 0 | 1 | pass |  |  |
| 109 | 5 | Act 5 - Town | 863 | 0 | 1 | pass |  |  |
| 120 | 5 | Act 5 - Mountain Top | 1089 | 0 | 2 | pass |  |  |
| 121 | 5 | Act 5 - Temple Entrance | 1088 | 0 | 2 | pass |  |  |
| 124 | 5 | Act 5 - Temple Boss | 864 | 0 | 2 | pass |  |  |
| 124 | 5 | Act 5 - Temple Boss | 864 | 1 | 2 | pass |  |  |
| 124 | 5 | Act 5 - Temple Boss | 864 | 2 | 2 | pass |  |  |
| 124 | 5 | Act 5 - Temple Boss | 864 | 3 | 2 | pass |  |  |
| 131 | 5 | Act 5 - Throne Room | 1086 | 0 | 2 | pass |  |  |
| 132 | 5 | Act 5 - World Stone | 1087 | 0 | 0 | pass |  |  |
| 136 | 5 | Act 5 - Pandemonium Finale | 1090 | 0 | 0 | pass |  |  |
| 61 | 2 | Act 2 - Tomb 3 Treasure (maze of one def) | 480 | 0 | 1 | pass |  |  |
| 114 | 5 | Act 5 - Ice Cave 1A (maze of one def) | 1038 | 0 | 2 | pass |  |  |
| 114 | 5 | Act 5 - Ice Cave 1A (maze of one def) | 1038 | 1 | 2 | pass |  |  |
| 114 | 5 | Act 5 - Ice Cave 1A (maze of one def) | 1038 | 2 | 2 | pass |  |  |
| 114 | 5 | Act 5 - Ice Cave 1A (maze of one def) | 1038 | 3 | 2 | pass |  |  |
| 114 | 5 | Act 5 - Ice Cave 1A (maze of one def) | 1039 | 0 | 2 | pass |  |  |
| 114 | 5 | Act 5 - Ice Cave 1A (maze of one def) | 1039 | 1 | 2 | pass |  |  |
| 114 | 5 | Act 5 - Ice Cave 1A (maze of one def) | 1039 | 2 | 2 | pass |  |  |
| 114 | 5 | Act 5 - Ice Cave 1A (maze of one def) | 1039 | 3 | 2 | pass |  |  |
| 116 | 5 | Act 5 - Ice Cave 2A (maze of one def) | 1040 | 0 | 2 | pass |  |  |
| 116 | 5 | Act 5 - Ice Cave 2A (maze of one def) | 1040 | 1 | 2 | pass |  |  |
| 116 | 5 | Act 5 - Ice Cave 2A (maze of one def) | 1040 | 2 | 2 | pass |  |  |
| 116 | 5 | Act 5 - Ice Cave 2A (maze of one def) | 1040 | 3 | 2 | pass |  |  |
| 116 | 5 | Act 5 - Ice Cave 2A (maze of one def) | 1040 | 4 | 2 | pass |  |  |
| 116 | 5 | Act 5 - Ice Cave 2A (maze of one def) | 1040 | 5 | 2 | pass |  |  |
| 119 | 5 | Act 5 - Ice Cave 3A (maze of one def) | 1041 | 0 | 2 | pass |  |  |
| 119 | 5 | Act 5 - Ice Cave 3A (maze of one def) | 1041 | 1 | 2 | pass |  |  |
| 119 | 5 | Act 5 - Ice Cave 3A (maze of one def) | 1041 | 2 | 2 | pass |  |  |
| 119 | 5 | Act 5 - Ice Cave 3A (maze of one def) | 1041 | 3 | 2 | pass |  |  |
| 119 | 5 | Act 5 - Ice Cave 3A (maze of one def) | 1041 | 4 | 2 | pass |  |  |
| 119 | 5 | Act 5 - Ice Cave 3A (maze of one def) | 1041 | 5 | 2 | pass |  |  |

### Maze tilesets (DrlgType 1)

| tileset | act | levels | defs | templates | template fail | pairs | aligned | pair fail | one order only | opening shapes per side | off size |
|---|---|---|---|---|---|---|---|---|---|---|---|
| Act 1 - Cave | 1 | 8 9 10 11 12 | 50 | 77 | 0 | 2048 | 2048 | 0 | 0 | W 1, E 1, S 1, N 1 | 0 |
| Act 1 - Crypt | 1 | 18 19 21 22 23 24 133 | 50 | 65 | door needed 22 | 1682 | 1682 | door needed 1146 | 0 | W 1, E 1, S 1, N 1 | 0 |
| Act 1 - Barracks | 1 | 28 | 38 | 83 | door needed 47 | 3528 | 3319 | door needed 3028 | 0 | W 2, E 2, S 2, N 1 | 0 |
| Act 1 - Jail | 1 | 29 30 31 | 50 | 96 | door needed 30 | 4232 | 4232 | door needed 2462 | 0 | W 1, E 1, S 1, N 1 | 0 |
| Act 1 - Catacombs | 1 | 34 35 36 | 41 | 96 | door needed 37, split room 3 | 4608 | 4608 | door needed 2803 | 0 | W 1, E 1, S 1, N 1 | 0 |
| Act 2 - Sewer | 2 | 47 48 49 65 | 51 | 67 | 0 | 1802 | 1802 | 0 | 0 | W 1, E 1, S 1, N 1 | 0 |
| Act 2 - Corrupt Harem | 2 | 51 | 4 | 8 | door needed 7, split room 1 | 32 | 16 | 0 | 0 | W 2, E 2, S 2, N 2 | 0 |
| Act 2 - Basement | 2 | 52 53 54 | 4 | 14 | door needed 8 | 98 | 48 | door needed 1 | 1 | W 2, E 2, S 2, N 2 | 0 |
| Act 2 - Tomb | 2 | 55 56 57 58 60 66 67 68 69 70 71 72 | 66 | 107 | door needed 38 | 4656 | 4607 | door needed 3503 | 0 | W 1, E 1, S 1, N 2 | 0 |
| Act 2 - Tomb Prev | 2 | 59 | 4 | 8 | door needed 4 | 72 | 72 | door needed 54 | 0 | W 1, E 1, S 1, N 1 | 0 |
| Act 2 - Lair | 2 | 62 63 64 | 28 | 70 | door needed 11 | 2965 | 2965 | door needed 958 | 0 | W 1, E 1, S 1, N 1 | 0 |
| Act 2 - Arcane | 2 | 74 | 19 | 53 | opening missing 1, split room 11 | 1922 | 1829 | opening misaligned 69, sealed pocket 749 | 24 | W 1, E 2, S 1, N 3 | 0 |
| Act 3 - Spider | 3 | 84 85 | 6 | 18 | split room 2 | 153 | 81 | opening misaligned 16, sealed pocket 18 | 0 | W 2, E 2, S 2, N 2 | 0 |
| Act 3 - Dungeon | 3 | 86 87 88 89 | 38 | 84 | 0 | 2888 | 2888 | 0 | 0 | W 1, E 1, S 1, N 1 | 0 |
| Act 3 - Sewer | 3 | 92 | 42 | 57 | split room 1 | 1568 | 1568 | 0 | 0 | W 1, E 1, S 1, N 1 | 0 |
| Act 3 - Mephisto | 3 | 100 101 | 42 | 57 | 0 | 1458 | 1431 | 0 | 0 | W 2, E 1, S 1, N 1 | 0 |
| Act 4 - Lava | 4 | 107 | 18 | 34 | opening missing 25 | 577 | 0 | opening misaligned 577 | 420 | W 2, E 1, S 1, N 5 | 0 |
| Act 5 - Ice | 5 | 113 115 118 | 35 | 65 | 0 | 1682 | 1682 | 0 | 0 | W 1, E 1, S 1, N 1 | 0 |
| Act 5 - Temple | 5 | 122 123 | 3 | 6 | 0 | 16 | 8 | opening misaligned 8 | 0 | W 2, E 1, S 1, N 2 | 0 |
| Act 5 - Lava | 5 | 125 126 127 135 | 6 | 12 | opening missing 8 | 32 | 0 | opening misaligned 32 | 16 | W 2, E 1, S 1, N 1 | 0 |
| Act 5 - Baal | 5 | 128 129 130 | 27 | 65 | 0 | 2178 | 2178 | 0 | 0 | W 1, E 1, S 1, N 1 | 0 |

### Generator cross-check (maze levels, drlg-dump, all rooms up, doors open)

| level | act | seeds | seeds with all warps joined | warps seen | first failing |
|---|---|---|---|---|---|
| 8 | 1 | 10 | 10 | 10 |  |
| 9 | 1 | 10 | 10 | 20 |  |
| 10 | 1 | 10 | 10 | 30 |  |
| 11 | 1 | 10 | 10 | 20 |  |
| 12 | 1 | 10 | 10 | 20 |  |
| 18 | 1 | 10 | 10 | 20 |  |
| 19 | 1 | 10 | 10 | 20 |  |
| 21 | 1 | 10 | 10 | 40 |  |
| 22 | 1 | 10 | 10 | 40 |  |
| 23 | 1 | 10 | 10 | 40 |  |
| 24 | 1 | 10 | 10 | 40 |  |
| 28 | 1 | 10 | 10 | 10 |  |
| 29 | 1 | 10 | 10 | 30 |  |
| 30 | 1 | 10 | 10 | 30 |  |
| 31 | 1 | 10 | 10 | 40 |  |
| 34 | 1 | 10 | 10 | 30 |  |
| 35 | 1 | 10 | 10 | 30 |  |
| 36 | 1 | 10 | 10 | 30 |  |
| 47 | 2 | 10 | 10 | 40 |  |
| 48 | 2 | 10 | 10 | 30 |  |
| 49 | 2 | 10 | 10 | 20 |  |
| 51 | 2 | 10 | 10 | 60 |  |
| 52 | 2 | 10 | 10 | 40 |  |
| 53 | 2 | 10 | 10 | 40 |  |
| 54 | 2 | 10 | 10 | 20 |  |
| 55 | 2 | 10 | 10 | 20 |  |
| 56 | 2 | 10 | 10 | 20 |  |
| 57 | 2 | 10 | 10 | 20 |  |
| 58 | 2 | 10 | 10 | 20 |  |
| 59 | 2 | 10 | 10 | 10 |  |
| 60 | 2 | 10 | 10 | 10 |  |
| 61 | 2 | 10 | 10 | 10 |  |
| 62 | 2 | 10 | 10 | 30 |  |
| 63 | 2 | 10 | 10 | 30 |  |
| 64 | 2 | 10 | 10 | 20 |  |
| 65 | 2 | 10 | 10 | 20 |  |
| 66 | 2 | 10 | 10 | 10 |  |
| 67 | 2 | 10 | 10 | 10 |  |
| 68 | 2 | 10 | 10 | 10 |  |
| 69 | 2 | 10 | 10 | 10 |  |
| 70 | 2 | 10 | 10 | 10 |  |
| 71 | 2 | 10 | 10 | 10 |  |
| 72 | 2 | 10 | 10 | 10 |  |
| 74 | 2 | 10 | 10 | 0 |  |
| 84 | 3 | 10 | 10 | 20 |  |
| 85 | 3 | 10 | 10 | 20 |  |
| 86 | 3 | 10 | 10 | 30 |  |
| 87 | 3 | 10 | 10 | 30 |  |
| 88 | 3 | 10 | 10 | 30 |  |
| 89 | 3 | 10 | 10 | 30 |  |
| 92 | 3 | 10 | 10 | 90 |  |
| 100 | 3 | 10 | 10 | 40 |  |
| 101 | 3 | 10 | 10 | 40 |  |
| 107 | 4 | 10 | 10 | 10 |  |
| 113 | 5 | 10 | 10 | 60 |  |
| 114 | 5 | 10 | 10 | 20 |  |
| 115 | 5 | 10 | 10 | 60 |  |
| 116 | 5 | 10 | 10 | 20 |  |
| 118 | 5 | 10 | 10 | 60 |  |
| 119 | 5 | 10 | 10 | 20 |  |
| 122 | 5 | 10 | 10 | 30 |  |
| 123 | 5 | 10 | 10 | 30 |  |
| 125 | 5 | 10 | 10 | 0 |  |
| 126 | 5 | 10 | 10 | 0 |  |
| 127 | 5 | 10 | 10 | 0 |  |
| 128 | 5 | 10 | 10 | 40 |  |
| 129 | 5 | 10 | 10 | 40 |  |
| 130 | 5 | 10 | 10 | 40 |  |
| 133 | 5 | 10 | 10 | 20 |  |
| 135 | 5 | 10 | 10 | 0 |  |

### Failing maze templates

Door-needed and split-room templates are counted in the tileset table; their ids are in data/navtemplate/failing.json.

| template (def/file) | act | tileset | reason | detail |
|---|---|---|---|---|
| 526/0 | 2 | Act 2 - Arcane | opening missing | side E |
| 838/0 | 4 | Act 4 - Lava | opening missing | side E |
| 838/1 | 4 | Act 4 - Lava | opening missing | side E |
| 839/0 | 4 | Act 4 - Lava | opening missing | side E |
| 839/1 | 4 | Act 4 - Lava | opening missing | side E |
| 840/0 | 4 | Act 4 - Lava | opening missing | side S |
| 840/1 | 4 | Act 4 - Lava | opening missing | side S |
| 841/0 | 4 | Act 4 - Lava | opening missing | side S |
| 841/1 | 4 | Act 4 - Lava | opening missing | side S |
| 842/0 | 4 | Act 4 - Lava | opening missing | side S |
| 842/1 | 4 | Act 4 - Lava | opening missing | side S |
| 843/0 | 4 | Act 4 - Lava | opening missing | side S |
| 843/1 | 4 | Act 4 - Lava | opening missing | side S |
| 846/0 | 4 | Act 4 - Lava | opening missing | side E |
| 846/1 | 4 | Act 4 - Lava | opening missing | side E |
| 847/0 | 4 | Act 4 - Lava | opening missing | side E |
| 847/1 | 4 | Act 4 - Lava | opening missing | side E |
| 848/0 | 4 | Act 4 - Lava | opening missing | side S |
| 848/1 | 4 | Act 4 - Lava | opening missing | side S |
| 849/0 | 4 | Act 4 - Lava | opening missing | side S |
| 849/1 | 4 | Act 4 - Lava | opening missing | side S |
| 850/0 | 4 | Act 4 - Lava | opening missing | side S |
| 850/1 | 4 | Act 4 - Lava | opening missing | side S |
| 851/0 | 4 | Act 4 - Lava | opening missing | side S |
| 851/1 | 4 | Act 4 - Lava | opening missing | side S |
| 854/0 | 4 | Act 4 - Lava | opening missing | side E |
| 1054/0 | 5 | Act 5 - Lava | opening missing | side S |
| 1054/1 | 5 | Act 5 - Lava | opening missing | side S |
| 1055/0 | 5 | Act 5 - Lava | opening missing | side E |
| 1055/1 | 5 | Act 5 - Lava | opening missing | side E |
| 1057/0 | 5 | Act 5 - Lava | opening missing | side E |
| 1057/1 | 5 | Act 5 - Lava | opening missing | side E |
| 1058/0 | 5 | Act 5 - Lava | opening missing | side S |
| 1058/1 | 5 | Act 5 - Lava | opening missing | side S |

### Failing pairs, by tileset and reason

| tileset | reason | pairs | example |
|---|---|---|---|
| Act 1 - Crypt | door needed | 1146 | EW:110/0>109/0 |
| Act 1 - Barracks | door needed | 3028 | EW:169/0>168/0 |
| Act 1 - Jail | door needed | 2462 | EW:207/0>210/2 |
| Act 1 - Catacombs | door needed | 2803 | EW:259/0>260/3 |
| Act 2 - Basement | door needed | 1 | EW:358/2>360/1 |
| Act 2 - Tomb | door needed | 3503 | EW:415/0>416/0 |
| Act 2 - Tomb Prev | door needed | 54 | EW:444/0>444/0 |
| Act 2 - Lair | door needed | 958 | EW:483/0>492/0 |
| Act 2 - Arcane | sealed pocket | 749 | EW:511/0>512/2 |
| Act 2 - Arcane | opening misaligned | 69 | EW:526/0>510/0 |
| Act 3 - Spider | opening misaligned | 16 | EW:660/0>661/1 |
| Act 3 - Spider | sealed pocket | 18 | EW:662/0>661/1 |
| Act 4 - Lava | opening misaligned | 577 | EW:838/0>837/0 |
| Act 5 - Temple | opening misaligned | 8 | EW:1042/0>1045/0 |
| Act 5 - Lava | opening misaligned | 32 | EW:1055/0>1056/0 |

### Tile variants and collision

| act | templates | tile keys used | keys with more than one pickable tile | of those, differ in a walk block | templates with such a key |
|---|---|---|---|---|---|
| 1 | 438 | 1556 | 154 | 2 | 35 |
| 2 | 324 | 1892 | 79 | 5 | 18 |
| 3 | 244 | 1127 | 57 | 0 | 0 |
| 4 | 41 | 940 | 42 | 4 | 26 |
| 5 | 186 | 2185 | 162 | 5 | 13 |

### Outdoor levels (DrlgType 3): library and sampling

Library per act (LvlPrest defs flagged Outdoors, no LevelId):

| act | outdoor defs | DS1 files |
|---|---|---|
| 1 | 56 | 109 |
| 2 | 52 | 98 |
| 3 | 129 | 271 |
| 4 | 65 | 189 |
| 5 | 144 | 207 |

Sampled levels (drlg-dump, 8x8 rooms: plain = random fill, preset = a template piece):

| level | act | name | seeds | rooms per seed | preset rooms per seed | plain-room share |
|---|---|---|---|---|---|---|
| 2 | 1 | Act 1 - Wilderness 1 | 10 | 82.0 | 53.8 | 34 % |
| 3 | 1 | Act 1 - Wilderness 2 | 10 | 95.7 | 61.4 | 36 % |
| 4 | 1 | Act 1 - Wilderness 3 | 10 | 91.7 | 59.0 | 36 % |
| 5 | 1 | Act 1 - Wilderness 4 | 10 | 90.8 | 64.2 | 29 % |
| 6 | 1 | Act 1 - Wilderness 5 | 10 | 94.1 | 65.2 | 31 % |
| 7 | 1 | Act 1 - Wilderness 6 | 10 | 96.1 | 53.3 | 45 % |
| 17 | 1 | Act 1 - Graveyard | 10 | 30.0 | 30.0 | 0 % |
| 39 | 1 | Act 1 - Moo Moo Farm | 10 | 87.2 | 62.6 | 28 % |
| 41 | 2 | Act 2 - Desert 1 | 10 | 93.2 | 62.6 | 33 % |
| 42 | 2 | Act 2 - Desert 2 | 10 | 95.3 | 78.8 | 17 % |
| 43 | 2 | Act 2 - Desert 3 | 10 | 95.2 | 77.4 | 19 % |
| 44 | 2 | Act 2 - Desert 4 | 10 | 94.8 | 82.6 | 13 % |
| 45 | 2 | Act 2 - Desert 5 | 10 | 16.0 | 16.0 | 0 % |
| 46 | 2 | Act 2 - Valley of the Kings | 10 | 97.4 | 67.0 | 31 % |
| 76 | 3 | Act 3 - Jungle 1 | 10 | 192.0 | 182.4 | 5 % |
| 77 | 3 | Act 3 - Jungle 2 | 10 | 192.0 | 172.8 | 10 % |
| 78 | 3 | Act 3 - Jungle 3 | 10 | 192.0 | 177.6 | 8 % |
| 79 | 3 | Act 3 - Kurast 1 | 10 | 80.0 | 80.0 | 0 % |
| 80 | 3 | Act 3 - Kurast 2 | 10 | 80.0 | 80.0 | 0 % |
| 81 | 3 | Act 3 - Kurast 3 | 10 | 80.0 | 80.0 | 0 % |
| 82 | 3 | Act 3 - Kurast 4 | 10 | 12.0 | 12.0 | 0 % |
| 83 | 3 | Act 3 - Travincal | 10 | 64.0 | 64.0 | 0 % |
| 104 | 4 | Act 4 - Mesa 1 | 10 | 76.1 | 75.7 | 1 % |
| 105 | 4 | Act 4 - Mesa 2 | 10 | 75.9 | 75.6 | 0 % |
| 106 | 4 | Act 4 - Mesa 3 | 10 | 74.9 | 74.6 | 0 % |
| 108 | 4 | Act 4 - Diablo 1 | 10 | 225.0 | 225.0 | 0 % |
| 110 | 5 | Act 5 - Siege 1 | 10 | 180.0 | 180.0 | 0 % |
| 111 | 5 | Act 5 - Barricade 1 | 10 | 160.0 | 133.0 | 17 % |
| 112 | 5 | Act 5 - Barricade 2 | 10 | 160.0 | 129.6 | 19 % |
| 117 | 5 | Act 5 - Barricade Snow | 10 | 160.0 | 139.2 | 13 % |
| 134 | 5 | Act 5 - Pandemonium 2 | 10 | 90.4 | 71.0 | 21 % |

### Transition rows against template evidence

Rows by class: maze 164, not a walk 20, outdoor 68, preset 6.

Maze rows with no template evidence: 0
