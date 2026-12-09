# decomp55: active rooms, the first think, the pack raise and the Resurrect do, game.exe vs d2d (card decomp55, 2026-12-09)

> status: research, current. Closes what decomp49 left U (Q9 active rooms and the first think, D7) and the open halves of decomp51 (the Resurrect cast stepped to its do). Source: `decomp45-50-synthesis-2026-12-09.md` section 4 item 3 and `act1-monster-fidelity-2026-12-04.md` section 5 rank 4. Docs and `tools/emu/dp55_*` only. The fork checkout (`~/d2d-lab/fork/src`) was only READ; the d2d side ran in a scratch copy of **upstream main `0142971cb`** (`~/d2d-lab/scratch-dp55`, `git archive`; private lab). Nothing pushed, nothing posted, no game, no d2d slot.

Tags: **V run** (game.exe's own code under the emulator; d2d's own code compiled and run), **V read**, **D** (MPQ data), **S** (an earlier trace or upstream's proof), **I**, **U**. No Go change.

## 0. Answer in eight lines

1. **Upstream first (as the brief asked).** `git fetch upstream` done; upstream main `0142971cb` (2026-12-09). It already holds the fixes for decomp49 D1 (the shaman's corpse reach, `ce498c64e`, `near_distance <= aip4^2`) and D5 (the dying scan reads each room's last-4 ring, `9f7e5cce4` and `9eddc9061`). **V run: decomp51's 3,848-case grid against upstream main: 0 differ** (the lab pin `cbd04ef7b` had 3,260). decomp51's PR candidate is therefore moot; do not send it.
2. **Active rooms (game.exe), V read + V run.** A monster thinks only while its room1 exists. A room1 exists for the near list (rooms under 6 tiles apart on both axes, depth 1) of a player's room; `FUN_0052d240` (every 12th frame) ages every other room1 and, past 10 sweeps (about 5 s), stores its units (`FUN_005433f0` to `FUN_005431f0` for a monster, then freed). V run: storing a room's 2,338 monster units (levels 2, 3, 4, 9) leaves 0 in the room; the real remake `FUN_00542b40` returns all 2,338.
3. **d2d's gate is a box, not rooms** (`near_players`: 30 tiles on both axes of a hero, `fight/tick.cpp:521`, used at `:644`). V run on d2d's own `near_rooms` (a port proven against game.exe upstream): over 7 levels, 8 seeds, 22,400 hero positions, 896,000 spots: **game-active but outside d2d's box: 0; d2d's box but not game-active: 52 to 76 percent of the spots in the box (7 to 15 tiles: 5.5 to 14.5 thousand per level; 15 to 30 tiles: the rest); inside 7 tiles (the wake radius): 0.** So d2d thinks a superset; every monster that can notice a hero (7 tiles) is live in both.
4. **First think of a populated monster (game.exe), V run: creation frame + aidel, mode NU, no other event.** 14,464 units of the real room fill (Blood Moor, Cold Plains, Stony Field, Cave 1; 8 seeds; 3 difficulties): pending event 2 at +15 (Normal), +14 (Nightmare), +13 (Hell) for every class, except 24 / 24 / 21 units at +15 in all three (hcIdx 179 and 206: rows with a blank aidel, `0` means 15). A unit remade from storage: +15 too (2,338 of 2,338).
5. **d2d (upstream main): the first think is on the first updated frame, 1, not +15 (V run).** `make_monster` leaves `next_act` 0; 60 of 60 known Act 1 class and distance cases think at frame 1 and `next_act` is 0 after the make in 60 of 60. A monster that wakes (hero within 7 tiles) is noticed up to 14 to 15 frames (0.6 s) earlier in d2d, at every room population and level arrival (D2 below).
6. **Raise outcome stays split (V run both sides).** game.exe: Resurrect do at every one of 269 real rooms on three levels (distance 0 to 557 subtiles, the whole level): raised, mode 12 to 8 (S1), pending event 1 at +32, the rally command kept. d2d upstream main: raised at once into NU, command and state reset, think the same frame (D3, D4 of decomp49 unchanged).
7. **The rally/flee across a pack:** game side V run (decomp49: the leader's whole group incl. dead; ring of 4 per room); d2d side V read: rally still alive-only (`ai.cpp:1843-1845`), the raise clears it (`ai.cpp:2756`), the ring port matches decomp34/49's reading. Net effect small (section 4).
8. **PR candidate: none.** No d2d deviation here has "before > 0, after 0" on an EXISTING differential; D1 (shaman reach) is already fixed upstream. D2 to D4 have both-side V runs but no fix and no after run; text of the fix shape in section 6.

## 1. Questions

| Q | Answer | Tag |
|---|---|---|
| Q1 | Which rooms are active in game.exe? | Rooms of the near list of a player's room (FUN_0066c370, rooms under 6 tiles apart, itself included; d2d `near_rooms`, S upstream drlg.md, proven by `near_rooms.py`). `FUN_0052d240` (V read `0x52d240..0x52d2d8`): for each act's room1 list, `FUN_0061a790` counts idle sweeps (reset while a player is in the room), `> 0xa` and `FUN_0061a3f0` agree, then each unit of the room1 (+0x74, next +0xe8) goes to `FUN_005433f0` and the room1 is unlinked (`FUN_0061a910`). Run every 12th server frame (S drlg.md `FUN_0052d870`). | V read; S |
| Q2 | What does a freed room do to its monsters? | `FUN_005433f0` (V read `0x5433f0..0x5434c6`): unit type 1 goes to `FUN_005431f0` (stored); other types are stored or not by object rows; every type but an item is then freed by `FUN_00555600`. V run (`dp55_restore_think.py`): after the store the room's unit list holds 0 monsters (2,338 of 2,338); the remake `FUN_00542b40(game, room1)` (called by `FUN_0052d0f0`/`FUN_0052d160`) puts back 2,338 of 2,338, each in NU. Whether the freed unit's pending think event is removed (`FUN_00555600` calls `0x5407a0`, unread) is U; a unit with no room1 cannot be reached by an event handler that takes (game, unit) only, which is why decomp49 found no room test in the pump (S). | V read, V run; U |
| Q3 | When does a room's monster list wake (rooms populate)? | When the hero's room changes (or a warp lands): the near list's new rooms get a room1 (`FUN_0061b2d0`), and `FUN_0052d160` populates them from the head of the act's room list, newest first (S drlg.md, d2d `player_moved`/`Fight::rooms_up`). A monster is not "woken" by the room: its own think finds a hero within 35 subtiles (S mon-wake, 141,088 cases 0 differ). | S |
| Q4 | What is the first think of a monster the fill makes, and of one remade? | Pending event 2 at the creation frame + aidel (MonStats `+0x4f`, plus difficulty in an expansion game; 15, 14, 13 in Normal, Nightmare, Hell), mode NU, no event of type 0, 1, 3 to 7. 14,464 units (`dp55_first_think.py 1-8`, levels 2, 3, 4, 9, `docs/research/data/decomp55-game-first-think.txt`); the exceptions (24, 24 and 21 units, hcIdx 179 and 206) sit at +15 on every difficulty: rows with a blank aidel, where 0 means 15 (`FUN_005a73e0`, S mon-wake). Remade units: +15, 2,338 of 2,338. The harness game frame is 0 (fill) and 5000 (remake): the delay is relative. | V run |
| Q5 | And in d2d (upstream main)? | `make_monster` leaves `next_act = 0`, `thought_ms = 0` (`think_pending()` false); `Fight::add_monster` sets nothing (`fight/setup.cpp:82`); the think proper runs on the first `monster_update` (`ai.cpp:1459-1462`, `now < next_act` false), so a monster in range of a hero acts at frame 1. 15 known classes x 4 foe distances (0, 20, 34, 60 subtiles; 8 other ids are not rows of this MonStats): think frame 1 in all 60 cases; the first act (mode change or step) is frame 1 in 42, none in 60 frames in 15 (foe 60 subtiles away), frame 13 for the wraith with a foe at 20 or 34, frame 21 for Blood Raven at 0 (data: `decomp55-d2d-first-think.txt`). | V run |
| Q6 | Does the Resurrect cast land at 400 subtiles in game.exe? | Yes. The do `FUN_005ccb10` (ecx game, edx caster, stack skill 181, level 1), run for real on a Fallen Shaman and its own minion's corpse placed in each of the 83 / 97 / 89 rooms of Blood Moor / Cold Plains / Stony Field: **raised at every one**, shaman-to-corpse `FUN_005dc380` distance 0 to 557 / 537 / 457 (Blood Moor rooms 78 and 79 are at 397 and 437, so the 400 subtile case is bracketed): mode 12 to 8 (S1), life to max (512 in the harness), flags `0x40a200f`, pending event 1 at +32, the leader's rally command (kind 1) still on the node. The do has no distance test (V read, decomp49 Q5); the cast start gate is `FUN_005fd470` (corpse bit and spot only, decomp49 Q5, V read). The corpse's spot was cleared by hand in the harness room (its collision words are the unbuilt 0x0001), the claim is the do's own test and effect. The cast START (think to mode A2 to the do's event) was not stepped in the emulator: U (the think side is decomp51's d2d V run and decomp49's search V run). | V run (do), V read (start gate); U (start chain) |
| Q7 | d2d's shaman reach at upstream main? | `near_distance(off_x, off_y, size) <= aip4^2` (`ai/act1.cpp:55-56`). decomp51's grid (3,848 game.exe cases) run through `test_dp51_shaman_raise` built from upstream main: **0 differ** (lab pin: 3,260). | V run |
| Q8 | After the d2d raise, command and mode? | d2d (`test_dp55_raise_state`, a corpse with `ai_command` 1 raised at dx 8): the do at frame 13 leaves mode NU, `ai_command` 0, `ai_state` 0, and the think ran the same frame (`thought_ms` = the raise frame). game.exe: mode S1 for 32 frames (event 1), command kind 1 kept, then NU and the think at +aidel (the mode-end path `FUN_005a8030` to `FUN_005a73e0`: V read, S mon-wake; not stepped: I for 47 frames in all). | V run both for the state after the do; I for the think |
| Q9 | Does d2d's rally reach a dead member / the ring? | Read at upstream main: `ai.cpp:1783-1786` and `:1843-1845` send to `other.alive() && other.leader == monster.leader` only (game.exe: the leader's whole group, dead and the sender included, decomp49 Q1/Q2). Moot after a raise because `ai.cpp:2756` clears the command (D3). The dying scan: `9f7e5cce4` / `9eddc9061` port the 4-slot ring per near room with pets and mercs; their tests (`test_dying_ring_rule`, `test_fallen_dying_ring`) run on made-up data, not against game.exe; decomp34's game-side ring V run stands (24 of 4,000 overflow cases against the OLD d2d: now the same rule on both sides by read). | V read; S |

## 2. Deviations d2d vs game.exe (upstream main `0142971cb`)

| D | game.exe | d2d | Tag | Differential |
|---|---|---|---|---|
| D1 (closed) | shaman reach `near_distance <= aip4^2` | the same since `ce498c64e` | V run both (Q7) | exists: `dp51_game_oracle.py` grid + `test_dp51_shaman_raise`; 0 of 3,848 |
| D2 | first think = creation + aidel (15/14/13) | first updated frame (no `next_act` filed) | V run both (Q4, Q5) | yes, built here: `dp55_first_think.py` vs `dp55_d2d_first_think.cpp`; before: 100 percent of cases think at 1 vs 13 to 15 |
| D3 | active set = near-list rooms of a player's room (+5 s grace); units elsewhere stored | every monster within 30 tiles of a hero, any populated room | V read + V run (game store/remake), V run (d2d side: set difference) | partial: `dp55_d2d_active_rooms.cpp` gives the sets; a game-side per-position oracle is U (it needs the rooms' room1 life with real frames: `FUN_0052d870` over a built level) |
| D4 | a raise keeps the command; mode S1 for 32 frames; think at +aidel after it | command and state reset; NU at once; think the same frame | V run both (Q6, Q8) | yes for the do's state (`dp55_resurrect_do.py` vs `dp55_d2d_raise_state.cpp`); the 47 frame total is I |
| D5 | rally to the leader's whole group (dead included) | alive members only | V run (game, decomp49) / V read (d2d) | moot while D4 clears the command; a `monster_update` scene with a dead member would show it |
| D6 | a stored then remade monster restarts its think +aidel and keeps its stored mode | monsters of left-behind rooms never stored: they go on thinking while within 30 tiles | V run (game), V read (d2d) | follows D3 |

Not a deviation: the near-list set itself, the wake radius and cadence (mon-wake), the dying scan (ring ported), the shaman search.

## 3. Effect on Act 1 pack fights (I, no fight run measures it)

- D2 (first think) makes d2d **HARDER** at room entry: a pack within 7 tiles of the hero when its room comes up reacts at once in d2d, 13 to 15 frames (0.5 to 0.6 s) later in game.exe. It matters for arrivals (waypoint, portal, the first step into a room with a pack on its edge); once a monster has thought (it idles at 25 frames when nobody is near), both sides are in the same rhythm, so the difference is a 0.6 s window per room entry, not a rate.
- D3 (active set): d2d keeps left-behind rooms alive (7 to 30 tiles away). Direction **HARDER in d2d** only for leftover monsters (a fled Fallen, a wanderer) that keep acting behind the hero; nothing inside 7 tiles differs (0 of 896,000 spots). No effect on a fight in progress.
- D4/D5 (raise): game.exe's raised Fallen waits 32 frames in S1 plus 15 for its first think and then charges (command kept, if a hero is in its 35 subtile search); d2d's thinks at once and, with no command, stands or wanders unless within 10 subtiles. A kill-then-raise loop is therefore **EASIER in d2d** for a ranged hero (no re-charge) and **HARDER** in the first 47 frames (it acts sooner). Net: unknown sign (U), same order as decomp49 said.
- D1 closed: shaman packs re-raise from anywhere on both sides now, so the game-faithful HARDER case is the d2d case too (the bot's kill-first shaman rule matters: B2).

## 4. Bot findings (described, NOT changed)

- B1 `internal/combat/threat.go:184-189` (`standerAIs`, "fallen"): true for a fresh pack (S mon-wake); with D4 a Fallen raised by a shaman in game.exe carries a rally command and charges after 47 frames, so "a Fallen that does not approach is normal" should not be assumed for a raised one. Not measured live (U).
- B2 `internal/combat/target.go:75, 330-333` (`killFirstNames` "shaman", `meleeKillFastReach` 8): a living shaman raises any own-minion corpse on the level on game.exe and (now) on d2d main; the melee kill-first reach of 8 subtiles lets it live beyond. Unchanged from decomp49 B1 / decomp51 B1.
- B3 grep of `internal/danger` and `internal/combat` for wake, active room and rally: no code assumes a wake distance, a first-think delay or the active-room set. A bot that treats "no monster within N" as "no danger" is right inside 7 tiles on both sides; the first 0.6 s of an arrival is the only spot where d2d differs from the game.

## 5. Drill recipe (docs/forkdbg.md, docs/d2d-fork.md, docs/forkcheats.md; written, not run)

On the lab binary (rebuilt at upstream main or later):
1. D2: `debug goto 2`, `debug spawn zombie1 1 near` with the hero at 6 tiles, `step 1` then `step 1` printing the zombie's mode: head thinks and moves at frame 1; the game answer is frame 15 (V run). Count steps until its mode leaves NU.
2. D3: walk the hero 2 rooms away from a populated pack (cheat teleport), `step 200`, `dump monsters` on a fled or wandering monster's position: game.exe holds it still (stored); d2d keeps moving it. Compare positions over 400 steps.
3. D4: `debug kill` a Fallen of a shaman pack in the rally radius (a living target within 15 subtiles of a pack member), watch the raised Fallen: its `ai_command` (verb U), mode and the frame it first moves.
4. Q6 start chain: place a corpse 400 subtiles from a shaman via `debug spawn` at two cheat-teleported ends, `step` to see mode A2 and the raise; the game answer needs the game binary, so only d2d's cast is confirmable live.

## 6. Fix shape (text only, not applied; no PR candidate)

D2: file the monster's first think when `Fight::rooms_up` adds it: `monster.next_act = now_ms + aidel * 40; monster.thought_ms = now_ms`, `aidel` from `type_info.diff[difficulty].aidel` (0 means 15), as `FUN_005a73e0`. D4: the raise do sets `left_mode`/mode S1 for the 32 frame raise and keeps `ai_command`; its think stands at the mode end + aidel. Each needs an after run of `dp55_first_think.py` against `dp55_d2d_first_think.cpp`; not done: this is not an existing differential, and the effect is a 0.6 s window (section 3).

## 7. Matrix-cell updates (proposed text; no matrix file edited)

- MA24 / L12 (pack integration, `act1-monster-fidelity-2026-12-04.md`): "UPDATE 2026-12-09 (decomp55): active rooms V read + V run (FUN_0052d240 store, FUN_00542b40 remake; near-list set); d2d thinks a superset (D3, 0 of 896,000 spots inside 7 tiles differ); first think game.exe creation+aidel (14,464 units, V run) vs d2d frame 1 (D2). Shaman reach closed at upstream main (0 of 3,848)."
- F2 Fallen Shaman row: "verdict MATCH on reach at upstream main (V run); raise mode/command D4 V run both sides; Resurrect do lands at any distance (269 rooms, V run)."
- Layer row L12: "U" becomes "active rooms and first think V run; deviations D2 to D4 effect I, size 0.6 s per room entry and the raised Fallen's 47 frames".
- Decomp51 PR candidate row: "withdrawn: fixed upstream (`ce498c64e`)".

## 8. Dead ends and limits

- The pump's room gate: found as the room1's existence, not a per-event test (Q2). The freed unit's event removal (`0x5407a0`) is unread.
- The collision words of the harness rooms are unbuilt (`0x0001`): the Resurrect do first returned 0 raises everywhere because of the corpse's own plus footprint (`0x1101`/`0x0101`); the spot was cleared by hand before the do (stated in Q6). The same trap: a unit's `+0x2c` is its PATH, the do's target is the path's `+0x58` (`FUN_00648b90`), not a word of the unit.
- The cast start (think to A2 to event) in game.exe was not stepped; only the do and the gates (Q6).
- Active rooms in game.exe were not run per position (no `FUN_0052d870` over a built level with real frames): the set is d2d's port of the near list.
- Flee: no new differential; decomp34 stands. Other levels' near rooms (cross-level) were not counted in the set comparison (only the hero's own level).

## 9. Reproduce

```sh
. ~/d2d-lab/emu/env.sh
D2_LABRUN_HOST=<worker> D2D_JOB=dp55 tools/emu/run-on-worker.sh --ttl 1200 dp55_first_think.py 1-8 2,3,4,9 0     # 1 and 2 for the other difficulties
D2_LABRUN_HOST=<worker> D2D_JOB=dp55 tools/emu/run-on-worker.sh --ttl 900 dp55_restore_think.py 1-4 2 0
D2_LABRUN_HOST=<worker> D2D_JOB=dp55 tools/emu/run-on-worker.sh --ttl 900 dp55_resurrect_do.py 0 2             # levels 2, 3, 4
# d2d: scratch copy of upstream main, tests copied to tests/game/ as test_dp55_first_think.cpp, test_dp55_active_rooms.cpp,
# test_dp55_raise_state.cpp (sources: tools/emu/dp55_d2d_*.cpp), test_dp51_shaman_raise.cpp from decomp51; then
#   cmake -G Ninja -DCMAKE_BUILD_TYPE=Release -DD2D_BUILD_APPS=ON -DD2D_BUILD_TOOLS=ON -DD2D_WERROR=OFF -DD2D_FFMPEG_PREFIX=<prefix> <scratch> ; nice -n 19 ninja -j6 test_dp55_first_think test_dp55_active_rooms test_dp55_raise_state
#   ./tests/test_dp55_active_rooms 8 400 OUT 2 3 4 8 9 10 18
```
Data: `docs/research/data/decomp55-*.txt`.

## 10. Report items

- Glossary: none missing ("room1", "near list", "think event" are used in the traces already).
- Independent verification (d2-reviewer, own harness) before any statement here becomes a PR; none proposed.
