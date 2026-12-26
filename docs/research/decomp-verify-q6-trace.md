# Q6: Countess preset spawn (Tower Cellar 5, level 25): the rule, d2d vs game.exe, cheapest close (cards 710, 699)

> 2026-12-26, decompv agent (Sonnet). Route: READ + ORACLE (the oracle already existed: upstream `tools/emu/diff_drlg.py ... monsters`, game.exe's own room population against d2d's `drlg-dump`; run here). Tags: V run (game.exe code under unicorn), V read, D, S, I, U. No game, no fork build, nothing pushed.

## The rule (what game.exe does)
- Tower Cellar 5 is a maze level (Levels row 25); its rooms come from the maze generator, so the room that holds the Countess, and therefore her WORLD coordinates, change with the map seed. The Countess is NOT a fixed point (V run, game.exe, seeds 1,2,3,7,11 on difficulty 0: her pack's first unit (class 45, `corruptrogue3`) stands at level-relative subtiles (34,73), (72,20), (17,75), (32,49), (23,77), in room (0,8) or (8,0)).
- She is a preset monster unit of her room's DS1 (preset-specials.md: "25 Tower 5: Countess id 740 = super unique 6, place 100/50 packs, chests, group obj 580"): the room pass FUN_0052d0f0 calls the preset-unit placer FUN_00555910, which makes the unit through FUN_00555230 and, for a super unique, her pack/boss company through FUN_005a43e0 (leader index in the dump); her special init sets stat 0x76 (half freeze duration, FUN_00639db0, FUN_005a49b0 case 6) and her think is the Countess AI (S decomp46-countess-bloodraven-trace). The dump of `monsters.py` (hooks on 0x555230, 0x555910, 0x5a43e0) records class, subtile and leader index; her pack is the class-45 group with a shared leader (I: she is the pack's first-made unit; the dump does not mark the superunique id).
- The bot's stored value `836@12534,11040` (internal/boss/act1.go:49-51, "V live 2026-10-29") is one game's world-subtile read of a preset unit of area 25, not a rule: it does not hold for another seed (the code itself says so at act1.go:123-125).

## Does d2d match? V run, existing differential, run now
Command: `. ~/d2d-lab/emu/env.sh; cd <checkout>/tools/emu; uv run python diff_drlg.py 1-150 25 monsters` (also `DIFFICULTY=1` and `DIFFICULTY=2`), through `tools/agentrun.sh decompv-q6 ... nice -n 19`. Oracle: game.exe's population (FUN_0052d0f0 per room, level-list order) for each map seed; d2d: `build/tools/drlg-dump` of the d2d checkout `pr/belt` at upstream commit f4c61afe (2026-10-31; NOT current upstream main 8a3cb678, whose drlg-dump is not built here: a re-run on a fresh build is the cheap confirm, U for main).
| difficulty | seeds | populated rooms (game.exe vs d2d, lines equal) | seeds equal |
|---|---|---|---|
| 0 (Normal) | 1-5, 1-150 | 938 / 938 | 150 / 150 |
| 1 (Nightmare) | 1-150 | 946 / 946 | 150 / 150 |
| 2 (Hell) | 1-150 | 922 / 922 | 150 / 150 |
Each line carries every monster class and subtile position of the room, the pack leader index and (for bosses) their mods/half-freeze mark, so the Countess's placement in both engines is the same on those 450 seed-runs (0 differences). A mismatch would have shown as a differing room line; there was none.
Also seeds 151-600, difficulty 0: 2,878 / 2,878 rooms, 450 / 450 seeds equal. Total with the table: 5,684 populated rooms, 750 seed-runs, 0 differences.

## What this does and does not settle
- Card 710 (live_check: build the fork verb `debug levelmonsters` and run its differential, success 0 differences; plus a Proving Ground row): The population-level equality above says d2d's Countess pack placement equals game.exe's; it is NOT the verb's output. `debug levelmonsters` prints the fork's own preset read; to close its differential the cell lane-lab must build is: for seeds N in 1..K: fork lab `--seed N`, `debug goto 25`, `debug levelmonsters`; compare to `uv run python monsters.py N 25 0` (game.exe), converting the fork's world subtiles to level-relative (subtract level origin x0 = level x tile * 5; `monsters.py` prints `<class>@x,y` level-relative). Success: every preset monster line equal. Cost: K lab boots at a few seconds each; the emulator side exists. Until that runs the verb part of 710 stays U. Not closable from this answer.
- Card 699 (walk to her known spawn when the preset and hint fail on d2d): the engine says there is no fixed "known spawn": her position depends on the map seed (above), so `Anchor.Spawns`/the Hint (12578,11043) can only be a fallback hint for one layout, and the right primary source is the level's preset/monster read (`debug levelmonsters`, knob quests.layoutRead) with exploration as the fallback (what act1.go:123-125 already says). d2d placing her correctly (V run) means the preset read, not a fixed point, is the thing to fix if it is missing: card 699's premise ("on d2d the Countess has no monster preset", docs/probes/provingground-countess-2026-11-20.md) is not a game rule but a fork-verb / nav gap (S probe doc). Not closable from this answer (a scenario row on a lab slot).

## Deviations (d2d vs game.exe)
None found for placement (0 of 5,684 rooms differ, V run vs the d2d code at f4c61afe). Open (U): (1) the Countess's own DS1 path points (decomp46 D1: both differentials used a synthetic path table; the level-25 population oracle moves her spawn, not her path); (2) the fork verb's output (above). No PR candidate (nothing differs).

## Bot findings (described, not changed)
- B1 `internal/boss/act1.go:49-51,115-126`: `presetCountessSpawn = 836` and `hint := Pt{12578, 11043}` are one-seed live values; any use as a fixed spawn is wrong for other layouts (maze). The code already prefers the preset read and falls back to explore: consistent with the rule.
- B2 `docs/probes/countess-nav-fixture.md` says the recorded Tower Cellar 5 grid is still to be captured; the oracle gives the game's own preset/monster list per seed for free (`monsters.py N 25`), which can pair with `debug grid` dumps from the fork for the same seed to make the fixture (U whether seeds are comparable between the fork lab and `-seed`: `monsters.py` uses g+0x7c = map seed as `FUN_0052c280 -seed`).

## Matrix text
Boss row "Countess": "spawn = DS1 preset in a maze room: world position varies by map seed; game.exe == d2d population on 150 seeds x 3 difficulties (V run, level 25); fork verb differential U".

## Verified vs not
V run: 750 seed-runs level 25 (commands above). V read: monsters.py hooks. D: classes via MonStats (class 45 = corruptrogue3). U: d2d main 8a3cb678 (not built), fork verb, DS1 path, which unit in the class-45 pack is flagged superunique 6 (I: first made).
