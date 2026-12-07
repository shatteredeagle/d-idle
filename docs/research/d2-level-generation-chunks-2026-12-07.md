# D2 level generation: are levels built from pre-made chunks? (2026-12-07)

> status: research, docs only (card TASK-11070 levelgen). Classic LoD 1.14d. Consumer: the nav corpus / nav proof plan (docs/nav.md, docs/nav-transitions.md).

Owner hypothesis: levels are assembled from pre-made chunks sewn together, so nav could be proven per chunk and per chunk pair instead of by sampling random maps.

**Verdict: confirmed for maze and preset levels, partly for outdoor levels.** Every level is built only from LvlPrest DS1 templates (1,091 defs, 2,043 DS1 files) plus, outdoors, small LvlSub stamps and random 8x8 "plain" rooms. No template is ever mirrored or rotated. What is random is the choice of template, its file variant, where it goes, and the tile variants drawn inside it. Maze levels (68 of the 132 levels) are a finite set of room templates joined on a grid, and the joins are made by construction, so they can be enumerated. Outdoor levels (30) are not enumerable as whole maps, but their parts come from finite libraries. The cheaper and stronger proof tool already exists: d2d's DRLG port reproduces game.exe's maps for a given seed (emulator-diffed) and can dump collision offline.

Tags: **V** = checked in a primary source: the 1.14d tables taken from the local MPQ stack (counts only, nothing committed), the decomp notes of the d2d fork (`docs/research/re/drlg.md` in psi29a/d2decomped, read at fork commit cbd04ef7b, abbreviated *drlg.md* below), its emulator runs, or our own probes; each tag says which. **S** = secondary or inferred. **U** = unverified.

## Sources read

- **1.14d tables.** `Levels.txt`, `LvlMaze.txt`, `LvlPrest.txt`, `LvlTypes.txt` and `LvlSub.txt` were extracted with d2d's `mpq-cat` from the lab's MPQ stack into a scratch directory. The counts below come from a throwaway script. **V**
- **drlg.md.** This is game.exe 1.14d's DRLG, decompiled and named by function address. The generators were run in a unicorn emulator against d2d's port (`components/drlg/*`), section "Checking against game.exe". It is V where that table says *proven* or *diffed*, and V-read (decompile only) elsewhere.
- **Our own probes.**
  - `docs/probes/fid/fid-layout-act1.md`: all 34 Act 1 levels, d2d against game.exe; tiles, units and room seeds are equal for seeds 1..30. **V run**
  - `docs/probes/gridwhole-2026-11-22.md`: the arrival grid against the grid with all rooms up. The leftover differences are small patches; the Tower Cellar maze has 0 residue. **V run**
- **Independent prior art.**
  - IgorKonovalov/diablo-2-recompilation `docs/tables/LvlMaze.md`, `LvlPrest.md` and `findings/drlg/0006-maze.md` (local clone under the lab's prior-art directory). Its account of the maze generator, the Def by link mask and the special tables agrees with drlg.md. **V read**
  - jcageman/d2mapapi (https://github.com/jcageman/d2mapapi, fetched). It produces collision maps by running the game's own `D2Common.dll` on a map seed. **V**
  - d2mods.info LvlPrest guide (https://www.d2mods.info/forum/kb/viewarticle?a=357): "LevelId 0 if the ds1 is not a preset level". **S** (search snippet only)

## 1. How each kind of level is built

Levels.txt `DrlgType`, as dispatched by FUN_006424a0: 1 maze (FUN_00673b30), 2 preset (FUN_00668100), 3 outdoor (FUN_00675360) (V drlg.md). In 1.14d, ids 1..132 split into 68 maze, 34 preset and 30 outdoor levels (V table count).

All randomness comes from one seed tree: the map seed (kept in the save, d2s +0xAB) gives the act seed, and each level's seed is `{act seed low + level id, 666}`. A level's layout therefore depends only on the map seed and its id. Each room's seed is a step of the level seed (V drlg.md "Seeds"; our `docs/research/seed-study.md`).

### DrlgType 2: preset levels (one DS1 map)

| | |
|---|---|
| Levels | Towns 1, 40, 75, 103, 109; caves' treasure rooms 13..16; Tower 2 (20); Tower Cellar 5 (25); Monastery Gate 26; Outer Cloister 27; Inner Cloister 32; Cathedral 33; Catacombs 4 (37); Tristram 38; Harem 50; Duriel's Lair 73; Act 3 treasure rooms 90, 91; Sewers 2 (93); the six Kurast temples 94..99; Durance 3 (102); 120, 121, 124; Throne 131; Worldstone Chamber 132 (V Levels.txt) |
| How built | The first LvlPrest row with that LevelId supplies the def. One of its `Files` DS1 files is chosen by a roll on the level seed, then cut into 8x8 rooms when it is 13x13 or larger (V drlg.md "A preset level"). |
| Random | Only the file variant. Most rows have 1 file. Rows with more: Act 1 town 4 (its side is set by where the Blood Moor went), Courtyard 1 3 (set by the Act 1 layout), Lut Gholein 2, Countess cellar 2, treasure rooms 90 and 91 have 6, temples 94..99 have 2 or 3, Throne entrance (124) 4 (V LvlPrest). Some preset units stay only on a roll (chests, some MonPlace ids; V drlg.md "Preset units"). |
| Fixed | All geometry, walls, doors and warps of the chosen file. |
| Enumerable? | **Yes, completely.** About 50 DS1 files in all. |

### DrlgType 1: maze levels (rooms on a grid)

| | |
|---|---|
| Levels | Act 1: caves 8..12, crypts 18, 19, 21..24, Barracks 28, Jail 29..31, Catacombs 34..36. Act 2: sewers 47..49 and 65, Harem/cellars 51..54, tombs 55..61 and 66..72, Maggot Lair 62..64, Arcane Sanctuary 74. Act 3: Spider 84, 85, Flayer Dungeon 86..89, Sewers 92, Durance 100, 101. Act 4: River of Flame 107. Act 5: ice caves 113..119, temples 122, 123, hell 125..127, Worldstone Keep 128..130 (V Levels.txt) |
| How built | Every room is the same size, set by the level's LvlMaze row: SizeX x SizeY, 8x8 up to 40x40 tiles (Catacombs 12x12, caves 24x24, tombs 16x16). There is no "Kill" column in 1.14d LvlMaze (`Name Level Rooms SizeX SizeY Merge Beta`); KillEdge is a LvlPrest column (V file). **Grow**: pick a listed room, roll a side, put a new room there and keep it only if it overlaps nothing, link both ways, then **merge**: an edge-sharing neighbour links with probability Merge/1000. **Def by link mask**: room def = tileset base + mask (1 W, 2 E, 4 S, 8 N), 15 masks. **Theme rooms**: a few rooms get def+15. **Specials** (entrance, next and previous level, waypoint, boss, chest) replace the first room with the matching dead-end def, or are attached on a free side. File variants rotate per def (first rand(Files), then +1). (V drlg.md "Maze levels"; V-read, corroborated by recompilation 0006.) Shape-makers (ring, the tombs' three arms, the Arcane Sanctuary's four fixed arms, the River of Flame's bridges and lava fill) run before or instead of the grow (V drlg.md). |
| Random | The room graph (which grid slots, which links, merges), which file variant each def gets, which side the specials face (a rolled "turn"), tile variants inside rooms, doors (tomb and lair door objects appear unless rand(3) on the room seed is 0), stay-rolled units. |
| Fixed | Each def+file DS1: its walls, openings, floor and units. Openings exist only where the mask has a link, so **a link always means an opening on both sides** (V-read: the def is recomputed from the mask after each link). The graph is connected by construction (grow only attaches to listed rooms). |
| Enumerable? | **Templates yes, layouts no.** The room graph space is large (up to 61 rooms in the Arcane Sanctuary), but every room is one of a small set and every join is one of a small set of pairs. |

### DrlgType 3: outdoor levels (cell grid plus presets plus fill)

| | |
|---|---|
| Levels | Act 1 wilderness 2..7, Burial Grounds 17, Moo Moo Farm 39; Act 2 desert 41..46; Act 3 jungle 76..78 and Kurast/Travincal 79..83; Act 4 Mesa 104..106 and Chaos Sanctuary 108; Act 5 110..112, 117 (V Levels.txt) |
| How built | The act layout places each level's rectangle by chains of rolled sides (V drlg.md "Act N's layout"; Act 1-3 layouts diffed on 2000-3000 seeds). The level becomes a grid of 8x8-tile cells. Its outline gets border presets and corner presets from the contacts with its neighbours; border LvlSub stamps; rivers, bridges, cliffs and cave entrances by rule; presets placed at shuffled cells ("anywhere", "by a road", "farthest from the town"); waypoint; five shrines. Every free cell becomes a **plain 8x8 room** of rolled grass, roads and LvlSub stamps (V drlg.md "Outdoor levels"). |
| Special cases | Chaos Sanctuary (108) is a fixed 5x5 grid of 24x24 presets, effectively a preset level (V drlg.md). The Act 3 jungle is a cell graph of jungle defs chosen by link bits, like a maze (V drlg.md). Frigid Highlands, Arreat Plateau and Frozen Tundra use edge kinds plus barricade LvlSub. |
| Random | Level rectangle and side, outline shape, preset positions and files, plain-room tiles, stamp choice, exit positions (Act 1: the middle of each contact span; Act 2: a preset pair), cave and Den entrance spots. |
| Fixed | Each preset DS1; each LvlSub stamp group; the rule tables. |
| Enumerable? | **No** as whole maps. The parts are finite: presets, stamps, border kinds. |

## 2. Random against fixed, in one place

| Aspect | Random? | Note |
|---|---|---|
| Content of a room or preset template (walls, openings, stairs, waypoint, units in the DS1) | fixed | V drlg.md: FUN_00666ac0 walks the DS1 layers as stored. |
| Mirroring or rotation of a template | **never** | Each facing is its own def ("Next" x4, "Prev" x3-4, tomb entrance 4 defs, Den 4). "Rotation" in the decomp means cycling file variants or special sides, not geometry. V tables and drlg.md. |
| Which file variant a def uses | random | rand(Files), then rotated (V). |
| Room graph / positions (maze), preset positions (outdoor) | random | V |
| Exit side and room | random (rolled turn); the template is fixed | V |
| Tile variant inside a template (same style, sequence and orientation; picked by DT1 rarity on the room seed) | random | V drlg.md "Pick". Variants may differ in subtile collision (U). |
| Tiles on a seam shared by two rooms | depends on which room comes up first | V drlg.md, gridwhole residue |
| Doors, chests, barrels | template-fixed spots, partly rolled (doors 2/3 in tombs and lair, some objects 1/2 or 3/4) | V drlg.md |
| Monsters | random population | not geometry |

## 3. How many templates

From 1.14d LvlPrest (V count, by DS1 directory, defs / DS1 files): Act 1 caves 59/88, crypt 51/67, Barracks+Jail 89/182, catacomb 42/97, outdoors 50/100. Act 2 sewer 51/67, tomb 68/109, maggot 30/60, arcane 19/53, palace (Harem/cellars) 9/23, outdoors 34/62. Act 3 jungle 115/265, kurast 48/96, travincal 49/64, sewer 43/58, spider 6/18. Act 4 lava 19/35, mesa 38/139, diab 8/15. Act 5 icecave 47/93, baallair 29/67, siege 122/159, wildtemple 13/20. The whole table has 1,091 defs and 2,043 DS1 file references.

Typical maze tileset, for example the Catacombs (34..36): 15 link defs x 4 files = 60, plus 15 theme, Next 4 defs (8 files), Prev 3 (9), Waypoint 4. That is about 96 DS1 files (V). LvlMaze rooms per level: Catacombs 12 / 14 / 16, Jail 12 / 14 / 16, Arcane 61, Durance 10 / 12; Merge 500 for most, 800-1000 for some (V file; 1.14d's .txt has one Rooms column, and the game reads per-difficulty counts from the .bin, S drlg.md).

## 4. What this means for a proof

State space for a maze tileset with F files per def: each link def has its side bit in 8 of the 15 masks. A horizontal seam pairs a room with bit E against one with bit W: about (8F + themes + specials)^2, so about 1-2k pairs per axis for the Catacombs. Summed over ~20 maze tilesets that is tens of thousands of seam checks, which is cheap offline. Whole layouts (graphs of 12-61 rooms) are not enumerable, and they don't need to be: correctness composes when (a) every room is internally walkable between its openings and its units of interest, and (b) every seam connects. Connectivity of the graph itself is given by construction.

**The smallest set of checks that bounds the risk:**

1. **Template walk (per def x file, about 2,000 DS1).** For each opening side, and for stairs, waypoint and boss spot: the path exists in the DS1's collision. Run it with the **worst case over tile variants** (block a subtile if any variant of that tile key blocks it) and with closed doors as blocking where a door object can spawn. Run it once per template.
2. **Seam check (per tileset, every link-compatible pair).** The openings line up and the joined collision across the seam is passable. Run it under both bring-up orders, because seam tiles belong to the first room up. If every template of a tileset puts its opening at the same offset on a side (U: check it as step 0), this collapses to one check per side.
3. **Preset levels (about 50 DS1).** Walk entry to every exit and objective. That covers them completely.
4. **Outdoor levels: sample, by generator.** Use d2d's `drlg-dump` (game.exe-equal on Act 1-3 outdoors; tiles diffed on 10-30 seeds per level, the Blood Moor on 1,500; collision against libd2's live checksums for 100 of 131 levels on 200 seeds x 3 difficulties, V drlg.md) to produce K seeds per level offline and run the nav planner from every arrival to every exit and waypoint. K = 200 per level per difficulty matches the existing collision coverage. Add targeted cases for the rule paths: river with a bridge or none, cliff cave, Den farthest, Act 2 exit pairs, the jungle cell graph.
5. **Generator-sampled maze runs as a cross-check** for steps 1-2: the same harness on K maze seeds catches a composition assumption that turns out false.
6. **Left for live** (not in any template): monsters, stay-rolled objects in a corridor, door state, and our tracker's partial view (rooms stream in near the player; nav.md's ErrNoExit history). Those are bot-behaviour risks, not map risks.

Revised nav corpus: replace "random live maps" with (i) a template library (steps 1-3, exhaustive over 1.14d data, read at runtime from the player's MPQs, never committed) and (ii) a seeded offline corpus from drlg-dump (steps 4-5, K seeds per level per difficulty). Live runs then only confirm that the bot's memory-read map equals the generator's for a few seeds (the seed-study P3-1 check).

## Open points

- Whether tile variants of the same key ever differ in collision: U. It decides whether step 1 needs a worst case.
- Whether every template of a tileset puts its openings at the same offsets: U.
- The status table in drlg.md lists "Act 3+ outdoors and mazes" as not ported, but later sections show Act 3-5 diffs and `ACT=5` sweeps, so the table is out of date. Coverage of Acts 4-5 should be confirmed before step 4 relies on it (S).
- Nightmare and Hell maze room counts come from the .bin, and the layout diffs ran on Normal only (V drlg.md "Conditions").
- d2d's port and `drlg-dump` are GPL tools in the fork. Our use is running them, not copying code (docs/decisions.md GPL rule).
