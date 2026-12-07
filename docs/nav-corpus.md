# Nav map corpus and the transition coverage gate

> status: current. Card navcorpus (TASK-10910), after navexec and navact25 of the nav rebuild ([nav-root-cause-2026-12-07](research/nav-root-cause-2026-12-07.md)). Offline only: maps, never play. Tags: V = shown by a run named here, S = inferred, U = not shown.

## Why

The offline proof of the executor ([nav-transitions.md](nav-transitions.md)) ran on 31 seeds recorded by `navinfer collect` ([nav-inference-measurement](probes/nav-inference-measurement-2026-12-04.md)). Two things limited it:

- **Arrival pockets.** `collect` puts the hero into each level with `debug goto` (SETUP). The arrival cell is the engine's goto spot, not where a hero from a neighbour lands; some lie on rock or in a pocket no play path reaches (Den of Evil). The old harness used it as an entry. The gate below never does.
- **Cost.** Per level, `collect` warps the hero beside the true edge of every neighbour and asks `debug blocked` on both sides of every edge subtile. V (M4 logs of seeds 204 and 230): about 2,100 s a seed per process; a level with no neighbour takes 4 s, one with 5 or 6 neighbours 70 to 110 s. The edge probes are what `navledger walk` needs; the executor's sim does not read them.

## Generators

| tier | what | status |
|---|---|---|
| T1 lite | `navinfer collect -lite`: the lab engine headless (no window, no desktop), one throwaway character, `debug goto` per level, the bot's own `d2dworld` view, `debug rooms up`, the grid, object presets and `debug objectlist`. No edge probes, so no warps beside edges. Writes `MANIFEST.json` (seed, mode, engine sha256, `Arrival: setup-goto`, level count). | built; first 100 seeds running on the M4 |
| T2 hero-less | the fork's offline level generator `tools/drlg-dump` (no game process, no hero): a new mode that prints, per seed, every level's placement, walk grid with objects populated, the objects (class, position, size) and the warp tiles with their destination. Its `crc` mode already builds every level of a seed in one run and its `collision` mode prints the grids that match game.exe ([d2d-fork.md](d2d-fork.md); S: integer DRLG, same on every host). | proposed: a fork change (a fork-branch card and the owner's go); then a converter to the record format and a check that T1 and T2 agree cell for cell on shared seeds |
| per template | maze (68 levels) and preset (34) levels are assembled from fixed templates, never mirrored (`docs/research/d2-level-generation-chunks-2026-12-07.md`, branch agent/levelgen). Those are proven per template by `cmd/navtemplate` (`docs/nav-template-coverage.md`, another card). | other card |

**How the work divides.** The per-template walk proves the inside of maze and preset levels once per template. The seed corpus proves what templates cannot: outdoor levels (partly template, partly random tiles), the seams between levels (border contacts, warps into a neighbour, a detour through a third level), and the state of doors, gates and barrels in the populated map. Later batches keep sampling outdoor levels and their neighbours (`collect -from/-to` per act, or a level list) and sample maze and preset levels only K times per template.

### Seeds per hour (V for T1 where measured)

- Old full `collect`: 2,100 s a seed per process, so about 1.7 seeds an hour a slot (V, M4 logs).
- T1 lite: see "Current coverage" below for the first batch's measured rate. S: a level with no neighbours took 4 s in the full mode, so about 132 x 4 s + the first pass (132 gotos) is about 10 minutes a seed a slot, about 6 seeds an hour a slot, 24 an hour on the M4's 4 slots when the Proving Ground leaves them free.
- T2: S, hundreds a core an hour (no engine process, no waits).

### Where it runs

- The M4 Mac mini (labrun host of `tools/labmac.sh`), cap 4 lockstep slots shared with the Proving Ground. `tools/navcorpus.sh gen` starts one detached labrun job under `agentrun-mac.sh` with a TTL; before each seed the driver asks `tools/mac/capacity-mac.sh --add 1` with its own seeds in flight counted, waits while the answer is NO, and stops when the data volume has under 15 GB free (the macprune guard's floor). Each seed runs at nice 19.
- The worker host only for the gate (per-package `go test` at nice 19, any hour). No generation there in the day; never the Windows lab; never the owner's desktop.
- Seeds: 900001 and up. No seed register (`data/seeds/`) uses that range, so the corpus never overlaps a held-out or regression seed.

## Format

One seed is one file `<seed>.tar.zst`: a tar of the dir `<seed>/` with plain files, zstd -19 (V: 17 MB of plain files, 0.45 MB packed; gzip -9 gives 0.71 MB).

| file | content |
|---|---|
| `truth.json` | every level that exists: id, size W x H and origin OX, OY in tiles (the engine's `debug level`), the goto cell HX, HY |
| `L<n>.json` | the record of level n: the bot's view (`Bot`: exits with trigger areas, presets, adjacent levels, unproven strips, pending), object presets before and after rooms up, `debug objectlist`, the raw replies of `nearby`, `layout`, `warps` (struct `Rec` in `cmd/navinfer/collect.go`) |
| `L<n>-grid-up.txt` | the level's grid after `debug rooms up`, one row a line, `.` open, `#` blocked |
| `L<n>-grid-arrival.txt` | the grid at arrival (kept; `navledger walk` reads it) |
| `MANIFEST.json` | seed, mode (`lite` or `full`), engine sha256, `Arrival: setup-goto`, level count, start and end time; a seed without it is unfinished and is never packed |

The Go loader (`internal/nav/corpus_test.go`) reads a seed dir (files plain or `.gz`) and a `<seed>.tar.gz`; zstd needs the CLI, so packs are unpacked once into a cache (`tools/navcorpus.sh unpack`).

### Where it lives (never in git)

- Mac: `~/.cache/navcorpus/store/<engine12>/<seed>.tar.zst` (`raw/` holds a seed only while it is collected).
- Worker host: `tools/navcorpus.sh fetch` copies the packs to `~/.cache/navcorpus/store/<engine12>/`, `unpack` to `~/.cache/navcorpus/unpacked/<engine12>/<seed>/`. A cold copy goes to `$D2_COLD_DIR/navcorpus/` (the NAS role in `tools/env.sh`). `<engine12>` is the first 12 hex digits of the engine binary's sha256: a new engine is a new corpus, never mixed.
- The 31 seeds of the first corpus (full mode) are on the worker host under `~/.cache/navcorpus/raw31/` (24 complete, 7 partial).

### The CI sample (committed)

`internal/nav/testdata/navcorpus/<seed>.tar.gz`, made by `tools/navcorpus.sh sample SRC OUT SEED...` (`tools/navcorpus_sample.py`): the records cut to what the gate reads (bot view and door and barrel objects), the grids after rooms up, no raw replies, no arrival grids. About 0.4 MB a seed (V). `coverage-baseline.json` next to it lists the pairs that arrived when the sample was made.

## How to add seeds

1. `tools/navcorpus.sh gen --ttl 43200 FIRST LAST` (prints the labrun job id; `labrun watch|cancel ID`; `tools/navcorpus.sh status`).
2. `tools/navcorpus.sh fetch && tools/navcorpus.sh unpack`.
3. `tools/navcorpus.sh gate` with `NAV_COVERAGE_WRITE=1` the first time for that root (writes `coverage-baseline.json` into it), then without it: a pair that arrived before and does not arrive now fails.
4. To refresh the CI sample: `tools/navcorpus.sh sample <unpacked root> internal/nav/testdata/navcorpus SEED...`, then `NAV_COVERAGE_WRITE=1 go test -run TestTransitionCoverage ./internal/nav/` and commit both.

## The gate

`TestTransitionCoverage` (`internal/nav/coverage_test.go`): for every walkable row of `act1.json` to `act5.json`, every seed, every PLAY entry of the from level (every tile exit and every border contact segment of a neighbour, never the goto cell; a row whose only entry is its own gate starts there), the executor (`ExitTo`, `nav.executor` 1) crosses in the recorded-world sim of `corpus_test.go`. Pair = (seed, from, to, entry).

- Report: pairs and walkable pairs per act, then per row the unwalkable pairs by reason. `NAV_COVERAGE_OUT=<file>` writes it with every failing pair.
- Fails: a pair listed in the baseline does not arrive; a pair fails without a reason.
- Reason codes: `no_map` (a level or grid missing, or the sim cannot lay out the levels), `bridge` (bridge row), `quest_state` (the row note names a quest: Compelling Orb, palace guards), `needs_door` (far-side door, or reachable on the map only with the doors open), `needs_break` (only with doors open and barrels broken), `sealed_pocket` (not reachable even then), `executor:<class>` (the map allows the walk and the executor failed: a nav bug or a sim artifact; this is the list to fix).
- In CI: the committed sample (`go test ./internal/nav/`; `-short` takes 4 seeds). Nightly: the full unpacked corpus on the worker host with `tools/navcorpus.sh gate` (the coordinator wires it into the nightly).

### Per-template key (planned, fits without a format change)

A record is keyed by (seed, level). The level-generation research gives each level a type (maze, preset, outdoor) and the template ids its rooms come from. Add them per level to `MANIFEST.json` (`Templates: {level: {type, ids}}`, read from `debug layout` or the T2 dump); the gate then groups pairs by (from level type, from template ids, to level) as well as by seed, and writes an ids-only summary of failing templates (`level, type, template ids, reason, pairs`; no map data), small enough to commit. The per-template walk of `cmd/navtemplate` and this gate meet on that key.

## Current coverage

V, the worker host at nice 19, 2026-12-07, `TestTransitionCoverage` (executor, `nav.executor` 1), every walkable row of act1..act5. A pair is (seed, from, to, entry); play entries only (tile exits, border contacts, waypoints; never the goto cell).

| corpus | act 1 | act 2 | act 3 | act 4 | act 5 | all | run time |
|---|---|---|---|---|---|---|---|
| 31 seeds (full mode, 7 of them partial: their missing levels count as `no_map`) | 89.2 % of 3662 | 83.7 % of 3911 | 73.2 % of 4588 | 51.3 % of 415 | 77.3 % of 1787 | 80.0 % of 14363 | 126 s, 8 cores |
| the 24 complete seeds | 94.9 % of 2948 | 94.1 % of 3477 | 80.3 % of 4182 | 61.7 % of 345 | 90.0 % of 1535 | 88.3 % of 12487 | 157 s |
| CI sample, 20 of those seeds | 94.7 % of 2457 | 94.1 % of 2898 | 80.0 % of 3450 | 62.9 % of 286 | 89.7 % of 1278 | 88.1 % of 10369 | 99 s (`-short`: 29 s) |

Unwalkable pairs of the 24 complete seeds by reason: bridge 455 (Kurast bridges 80 to 95, 81 to 97, 82 to 99), sealed_pocket 440 (the Kurast causeway and docks levels of Act 3 and 107 to 108 in Act 4 dominate: the map itself does not join them as recorded), executor 373 (no_path 123, other 130, timeout 69, cut_off 28, no_exit 23), quest_state 79 (40 to 50 the Harem), needs_door 76 (32 to 33 and 33 to 32 the Cathedral door, 24 of 24 seeds), no_map 34, no_entry 6.

The `executor` rows are the fix list (the map allows the walk): top rows 110 to 109 (timeout 22), 27 to 26 (timeout 21), 112 to 113 (13), 78 to 76 and 76 to 78 (`no_map` 12 each: the sim cannot lay them out), 86 to 78, 117 to 115, 10 to 4, 88 to 78, 48 to 49, 118 to 120. U: part of them may be sim artifacts (the straight-line walker at cave corners, [nav-transitions.md](nav-transitions.md) "Open items").

The first lite batch (seeds 900001 to 900100) had not started when this was written: the M4 was full (5 lockstep slots of 4), so the driver waits. Its numbers, and the measured lite rate, go here when it is fetched.
