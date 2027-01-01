# Upstream scenario runner confirming run (2027-01-02)

> status: PARTIAL. The clock grep (section 3) is done. The test run (section 2) was NOT run: the worker host stayed above the load limit.

Owner go relayed by the coordinator. Read-only: nothing pushed or posted upstream.

## 1. Upstream hash
- `git ls-remote https://github.com/psi29a/d2decomped main` gave `8b87ee27dc6310939d16ecbf5c64eb977851e1d2` (V, run 2027-01-02).

## 2. Tests (test_world_determinism, test_runner_twice, test_world_determinism_procs, test_runner_procs)

| Test | Result |
|---|---|
| test_world_determinism | NOT RUN |
| test_runner_twice | NOT RUN |
| test_world_determinism_procs | NOT RUN |
| test_runner_procs | NOT RUN |

Why: the stop rule (5-minute load over 45) held for the whole bounded wait. Readings from the worker host, 5-minute column: 45.99, 51.06, 52.04, 53.27, 59.13, 64.73, 67.05, 70.24, 76.33, 86.79, later 97 (1-minute column was also above 45). About 50 minutes of polling in total. No build was started, no clone or scratch dir was created there, so nothing needed cleaning. A Steam client process ran, no game process under steamapps/common was seen (V, `ps`).

What the later run needs (V, read from upstream tests/CMakeLists.txt and the tests):
- Each `tests/**/test_*.cpp` is its own target; configure `cmake -S . -B build -G Ninja -DCMAKE_BUILD_TYPE=Release -DD2D_WERROR=OFF`, then `nice -n 19 ninja -C build -j2 test_world_determinism test_runner_twice test_world_determinism_procs test_runner_procs`, run the binaries (or `ctest -R`).
- The four tests need game data and SKIP without it: `D2_MPQ_DIR` must hold d2data.mpq (else the default is `$HOME/Workspace/private/diablo2`, absent on the worker host); `D2_PATCH_INSTALLER` optional. Reading the lab data folder read-only would do; the brief said not to touch the d2d-lab tree, so it was not used.
- Build deps on the worker host (V): cmake, ninja, g++ 16.2, clang++, pkg-config, sdl3 3.4.22, openal 1.25.2, zlib, libcurl 8.23; no system StormLib header (so `-DD2D_BUNDLED_STORMLIB=ON`, U). Earlier builds in our docs used `-DD2D_BUNDLED_FFMPEG=ON` and ran 4 min 38 s wall for one test target at load 18 to 25.
- Address randomisation: `/proc/sys/kernel/randomize_va_space` = 2 (V, read). No run happened, so whether a test differs with it is unknown (U). A grep of upstream tests and CMakeLists for `setarch`, `ADDR_NO_RANDOMIZE` or `personality` found none (V): the procs tests set no per-process ASLR override.

## 3. Clock grep (upstream main `8b87ee27db`, shallow clone on the coordinator box)
Command: `git grep -nE 'SDL_GetTicks|steady_clock|system_clock|high_resolution_clock|clock_gettime|[^_a-z]time\(|gettimeofday|random_device|QueryPerformance' -- apps components ':!*test*'` (V). Compared each hit with the clock table in `docs/design/determinism.md`.

Result: no miss (V for the grep and the comparison, U that no other spelling of a clock read exists, for example a wrapper). Every hit in `apps/d2d` and `components` maps to a table row: frame clock (`frame_clock.hpp`, main.cpp 1003), frame cap (`SDL_GetTicksNS`), title, pad timers, watchdog heartbeat, frame timing report, crash-frame capture, net-log name, audio (4), gamepad, stars seed (`world_view.cpp`), `netgame.cpp`, `session/lan.cpp`, d2proxy, save header (`view.cpp`), net/lan, net_log, log. Hits that the table does not list, all not game-visible:
- `components/userdir/userdir.hpp:158` `random_device` for a temp file name (not a game clock).
- `apps/whisper/whisper.py` `time.time()` (a Python tool, not the game).
- `components/rules/quests/stars.hpp:26` is a comment.

## 4. Cleaned up
The shallow clone used for the grep was in the session scratch directory on the coordinator box. Nothing was created on the worker host. Background polls were stopped.
