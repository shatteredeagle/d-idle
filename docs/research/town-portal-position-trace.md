# Town portal position: game.exe vs d2d vs the bot (agent tppos, 2026-12-31)

> status: research, current. Card tppos (TASK-76248). Docs only; no emulator run by this agent. Tags: V read (source or disassembly read), S (an existing doc's proof), I inferred, U unverified. d2d = upstream main tarball read on 2026-12-31 (GET only, scratch copy, no commit id kept: U for later drift).

## Verdict: finding (small, town twin side), no PR candidate

The caster-side portal has no constant offset in either engine. The "0.6 cells south" line is a live observation of the old matrix note, never traced (docs/d2d-spike.md:234, fid-wp-tp-pr.md Q3). Both engines search the nearest free spot of size 3 from the caster; d2d now passes game.exe's own arguments. One possible difference remains on the town twin (D1, U). Nothing is proven by a differential, so no PR.

## Q1. Where game.exe puts the portal next to the caster
FUN_0056d130 calls FUN_0064e810 with size 3, mask 0x3e01, 0xc01 from the caster's subtile (V read, S: town-portal-trace.md section 1). The result is a free spot, so the offset is "none when the caster's 3-subtile footprint is free, else the nearest free spot". No fixed south offset. The pack-click path opens it on the click tick (S: 108,000 cases, tome_use.py).

## Q2. Twin in the act town
FUN_0056cf40 takes the town's type 11 spawn tile + 3 subtiles and runs FUN_0064e7e0 (size 3, mask 0xbe11, step 5) around it (V read via the upstream comment at components/game/world/travel.cpp:67-70 and gamedata.hpp twin_spot; S: tools/emu/corpse_spot.py twin mode is cited there as the oracle). The old note called this "twin spot, S".

## Q3. d2d (V read)
- Caster side: `World::portal_spot` (components/game/world/travel.cpp:699-712): `field_spot(..., from caster subtile, 3, 0x3e01, 0xc01, flags)`, flags = walk grid | ground items | crowd bit 0x1000; centre (spot + 0.5)/5. These are game.exe's arguments. No offset, no rounding beyond floor(x*5) to the subtile, then +0.5 subtile. A caster standing on a half subtile is snapped to the subtile centre: at most 0.1 cell (I), not 0.6.
- `open_portal_at` (:714-730): no room refuses with a log line, no portal; old pair freed by `close_portal_pair`.
- Town side: `town.nearest_free(town.portal_spot)` (:722), whose search is `Level::nearest_free` (level.hpp:216, one-subtile rings, `unit_blocked`). The red-portal twin path uses `twin_at` / `twin_spot` (mask 0xbe11, step 5) instead (:68-79).

## Deviations
| # | game.exe | d2d | Tag | Differential |
|---|---|---|---|---|
| D1 | town twin: `twin_spot` rule (3x3 clear of 0xbe11, step 5 from spawn tile + 3) | `nearest_free` of the same point (one-subtile rings, unit shape). Equal when the spawn spot is free in both tests; may differ when it is not (a crowded spawn tile) | I (read), U (equal on the real towns) | Yes, buildable: tools/emu corpse_spot.py twin mode already runs FUN_0064e7e0; feed the 5 act towns' type 11 tiles x blocked-subtile patterns x units; oracle = game.exe spot vs d2d `open_portal_at` town spot (needs a d2d harness call) |
| D2 | caster spot | same arguments | S (fid-wp-tp-pr: pack read 0 differ, 2 x 108,000 incl. free spot), V read for the caster spot itself | the caster spot oracle is covered by tome_use.py only as "opened or not"; the coordinates were not compared byte for byte (U) |
| D3 | source of "0.6 cells" | unknown | U | one live read: caster x,y vs `debug portals` x,y on a fresh hero in an open field, then in a crowd |

## Bot effect
The bot finds object 59 by distance (cmd/d2bot/d2dwire.go:274 "object 59 shows up near the player", radius 25 in its units) and walks or clicks it by position from the snapshot, not by an assumed offset (I). A 0.1 to 0.6 cell difference is under that radius; no number in the docs shows a failure from it (the 778 failures in town-portal-trace.md section 3 are empty tome, dead context, busy). I, no measured effect.

## Drill recipe (U to confirm later, forkdbg verbs; no game run here)
1. Open a field level, stand idle on a free spot, read the hero x,y, use the tome, read `debug portals` (index 0 cast end, 1 twin). Expect index 0 within 0.1 cell of the caster (D3/D2).
2. Repeat with a monster and a ground item on the caster's subtile and its neighbours: expect the spot moves by whole subtiles (0.2 cell).
3. Read index 1 in each act town against the town's type 11 tile + 3 subtiles (D1).

## Matrix cell proposal (fidelity-matrix PR07)
Replace "portal pos (0.6 cells south)" by "caster spot: same search as game.exe (V read, args equal); no constant offset; town twin: nearest_free vs twin_spot (D1, I)". Risk map todo: change to "town portal position: caster side clean (V read); twin D1 open".

## Files read
docs/research/town-portal-trace.md, decomp-row25-trace.md, d2d-fidelity-riskmap.md, docs/probes/fid/fid-wp-tp-pr.md, docs/d2d-spike.md, docs/d2d-portal-entry.md; upstream components/game/world/travel.cpp, gamedata/level.hpp, gamedata/gamedata.hpp; PR list (portal search): no open PR on portal position (read only).
