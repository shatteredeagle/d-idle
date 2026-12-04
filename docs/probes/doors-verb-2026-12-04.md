# The fork verb `debug doors`, and what it answered about the Cathedral door (2026-12-04)

> status: current (card doorsverb, TASK-1702). Tags: V = seen live or by a test this session (how is named), S = read from source or derived, U = not shown. LABEL: exploratory and SETUP-labelled (`debug goto`, `debug warp`, a hero life raise before the walk; throwaway Paladins in a temporary home, docs/probes/test-characters.md), no gate, no measured run; the Proving Ground runner was not used. Fork: private branch `didle/navtruth-20261204` on the private remote only (no tag, no release, no GitHub, no pin), from `didle/mac-lab` (the lab engine `rebase-20261130` d7e6d776 plus the macOS CI files); verb commit `3ec202873`, test and doc commit `c8e3eeeab`.

## 1. The verb (V: tests/doors_d2d.py green on the lab engine, 2026-12-04)
`debug doors [level]`, read-only, on the allow-list (answers without `--lab-verbs`), in `apps/d2d/devctl/debug_level.cpp`. It lists every door of the CURRENT level and of the levels linked past its edges (`Level::nearby`), neighbour doors included, as TSV rows, then `ok doors=<n> total=<n> truncated=<0|1> owners=<id>:<n>,...`:

`door owner via(self|near) npc unit class kind cx cy sx sy WxH orient mode built room room_up locked hidden pair`

| field | meaning |
|---|---|
| owner | Levels.txt Id of the level whose object list holds the door |
| npc, unit | index in the owner's object list (-1 until its room is up), DS1 preset unit index |
| cx cy, sx sy | cells in the owner's frame; subtile in the CURRENT level's frame (what `debug blocked` answers in) |
| WxH, orient | footprint in subtiles (objects.txt SizeX x SizeY), h (wider than tall), v, sq |
| mode | NU OP ON S1..S5 from the World's door table, or `unbuilt` for a preset of a room that is not up |
| built, room, room_up | a made object exists, the owner's room index, that room is in play |
| pair | the other levels (current included) whose rectangle lies within 3 cells of the door |

Bounded: at most 400 rows (about 45 KB in all, no row over 200 bytes, so no line comes near the channel's 64 KiB request limit); `truncated=1` and the true `total` when more existed. `level` keeps one owner. S: classes counted as doors are the OperateFns door, trap door, secret door, slime door and gate, plus IsDoor presets.

Recorded replies (d2dctl testdata `doors/`, two act seeds 207 and 238, same Cathedral map): at arrival 6 rows, owners `33:3,32:3`; the Inner Cloister's door to the Cathedral is `door 32 near -1 3 25 door 10.3 0.1 71 170 9x1 h unbuilt 0 1 0 0 0 33` (class 25, owner 32, subtile (71, 170) of the Cathedral's frame, pair 33). After `debug warp 14.2 32.5` in the Cathedral the same row reads `npc 0 ... NU built 1 room_up 1`: the neighbour's room came up from here, the door is a made object of level 32 in mode NU (shut).

## 2. The open engine question (V live, seed 238, lab engine with the verb)
Can the hero open the Inner Cloister's door from the Cathedral side by walking or clicking it? No.
- Walk: `cmd move 14.2 35.0` from (14.2, 32.5) ends at (14.3, 33.7) (`walking=0`); `debug blocked` reads 1 at (14.2, 33.8) and (14.2, 34.1). The door row stays `NU`.
- Click: the cursor on the door's feet (screen 368, 300 from the hero's feet at 400, 292: 80 px per cell of dx - dy, 40 px per cell of dx + dy, V town_verbs.go) set a ground walk goal at (14.3, 34.9) and nothing else; the hero stayed at y 33.7 and the row stayed `NU`. Two higher clicks (y 270 and 240) took a warp of the Cathedral (level changed to 1): not the door.
- Why (S, fork source read): `cmd interact <npc>` and a click take an index into the current level's object list (`ClientSession::hovered_npc` into `view.npcs`); the door is object 3 of the Inner Cloister's list.
- Control (V): standing in the Inner Cloister at (10.3, 2.2) the same door is `via self`, npc 3; `cmd interact 3` takes it from NU to `ON` in 3.5 s and `debug blocked` reads 0 at (10.3, 0.3).
One seed, one hero, three clicks at the door: U for any click position I did not try; the source read is the reason to believe it is general (a neighbour's door is never addressable). The conclusion for the bot: from the Cathedral the way to the Inner Cloister is a waypoint or a portal, never the door.

## 3. Bot side (V by tests; live in section 4)
- `internal/d2dctl`: `Client.Doors(ctx, level)`, `ParseDoors` (rows to `Door`), fake fixture `Doors`. Tests on the recorded Cathedral replies of two seeds (`doors_test.go`).
- `d2dctl.MaxReplyLine` (1 MiB) is the reply limit; `MaxLine` (64 KiB) stays the request limit (the engine limits what it receives, not what it answers). `debug levelmonsters` is one JSON line: V lab, seed 204 Kurast Docktown, reached after a walk through the level list, it exceeded 64 KiB, `d2dctl: line too long`, and the door presets, key objects and town NPC presets were dropped together. NOT reproduced here: two visits to Kurast Docktown on seed 204 gave 9 to 11 KB lines, so the test uses the recorded reply shape padded with monsters to 102 KB (`TestLevelMonstersLongReply`, fails first with the old limit, V) and the 64 KiB reader test now uses `MaxReplyLine + 10`.
- `internal/d2dworld` (`doorsverb.go`, knob `quests.layoutRead` as the other fork reads): the level's door list becomes the engine's rows (own and neighbour, owner, footprint, mode); an unbuilt shut door stamps its exact footprint in addition to the old 3 x 3 square (never less than before); a shut neighbour door whose pair holds this level sets `LevelMap.FarSideDoor[owner]`. Fallback: no verb (`err`, asked once), a truncated reply or an error leaves the object-preset doors, `linkedHypotheses`, `contactDoor` and `pickDoor` as they were. Tests: `doorsverb_test.go` (two seeds, before and after the room is up, open door, footprint, missing verb asked once, truncated list unused, knob off), each fails with the call removed (V).
- `internal/nav`: `farSideShut` needs no 12 s wait when `FarSideDoor` and `ClosedAcross` agree; `ExitTo` returns `ErrFarSideDoor` at once when no gate is usable and the engine names the neighbour's shut door (`TestExitToFarSideDoorFromTheVerbWithoutAGate`, fails first, V). Why the second rule: on the live Cathedral the bot proves a 4-cell contact next to the door (`Contact {70,169,4,1}`) that is no gate; `ClosedAcross` stays empty and the old path explored for 110 s.
- `cmd/doorsprobe` (a script driver for one headless lab engine) and `cmd/d2dwalk -layoutread -setup` (the knob, and SETUP verbs before the walk) are the probe tools.

## 4. Verify: Cathedral to Inner Cloister walk, 23 seeds (V live, labelled)
Same bot commit and the same `d2dwalk` binary in both arms, `-route 32 -layoutread -setup "debug goto 33;debug warp 14.2 32.0" -life 3000 -linkwait 90s -virtual 120s`, lockstep lab engine, a fresh hero per run; after = the fork with the verb, before = the older lab engine without it (the bot then takes its fallback). Seeds 204 207 216 223 224 228 230 to 243 245 246 247. Judge: the leg result of `d2dwalk`, not the runner (U: the Proving Ground was not run; no scenario row exists for this start). Hero: clvl 30 and life 3000 set before the start (CHEATED/IMPOSSIBLE for anything but the map; a level 1 hero died in the Cathedral within 7 s of game time on the first try); no write after the walk started (`-clear` was not used).

| arm | runs | reached level 32 | typed `door_far_side` | other end | virtual time of the leg (min / median / max) |
|---|---|---|---|---|---|
| before (no verb) | 23 | 0 | 0 | 23 untyped: `no exit` or the 120 s cap (`context canceled`) with the hero stuck at the wall | 98 s / 121 s / 130 s |
| after (verb) | 23 | 0 | 23 | 0 | 7.1 s / 7.1 s / 7.7 s |

Reading (S): the walk cannot succeed from the Cathedral (section 2), so the right outcome is a fast typed park, which the travel layer turns into a waypoint or portal; the bot does that in 7 s of game time instead of 2 minutes of pushing at the wall. 7 s is the walk to the strip, not a wait. What this does NOT show: that the full Act 1 route now gets from the Cathedral to the Inner Cloister (the travel layer's reaction to `door_far_side` is the earlier card's and was not run), that other neighbour doors behave the same, or any effect on a gate.

## 5. For the next step
- The owner decides on a Mac build of `didle/navtruth-20261204` (the CI file is already on the branch; no run was started) and on whether the Proving Ground lab binary moves to this line (it is `rebase-20261130` plus 3 commits for the verb, its test and the doc).
- Missing verb data I would still want: door state of a neighbour whose room is not up (`unbuilt`) is the preset, not a promise (V: the door built with mode NU in the Cathedral case; other classes U).
- Proposed text for docs/decisions.md (not written, guard rule): "2026-12-04, owner: one narrow fork verb `debug doors` approved; a neighbour's door is read through it and is never operated from the other side."
