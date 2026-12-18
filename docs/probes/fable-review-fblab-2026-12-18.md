# Fable review E: lab throughput and logging (2026-12-18)

> status: review only, read-only (card fblab, TASK-75051). Nothing here was run in a game or a lab slot. Proposed cards are text; nobody filed them.

Tags: V = read in the repo or measured on the worker host today (the command or file is named), S = inferred from V data with a named confound, U = not measured.

Sample: night `night-2026-12-18` under `~/.cache/andyrecert` on the worker host, rows GK seed 6152 (Sorceress, 13887 s wall, RED judged, Earned) and GQP3 seed 6165 (Paladin, GREEN), plus the two CPU profiles in `GQP3/profile/`.

## Summary

1. Disk is the hard limit, and it is the command journal, not bot.log. Compressing after the judge is lossless and gives back about 90 percent.
2. Logging and the journal cost about 2 to 3.5 percent of the bot's CPU. Thinning them buys no slots. The bot's CPU is garbage collection (reviews A and B) and the host is already past its knee at 8 slots.
3. The stall watchdog is blind on 35 to 52 percent of its polls because its tail window is smaller than the log written between two pace lines.
4. About 19 GB of per-run slot folders are never removed.
5. A second host is possible for Paladin rows, but three evidence gaps must close first (claims are host-local, the ledger's host field is a constant, the capacity cost table is 5 to 8 times too low for d2bot).

## Measurements

### Disk (V: `find ... -printf`, `du`, `df` on the worker host, 2026-12-18 09:40 EST)

| What | Size |
|---|---|
| Root file system | 1.8 T, 46 G free, 98 percent |
| `~/.cache/andyrecert` total | 68 G |
| of which `*.jnl` (100 files) | 60.5 G (89 percent) |
| of which `*.log` (409 files, mostly bot.log) | 10.3 G |
| everything else (results, ledgers, effcfg, board, taps) | under 1 G |
| `night-2026-12-18` alone | 21 G |
| the lab slot dirs (leftover per-run folders) | 19 G |
| The cold dir | 1.5 T free |

Per run (V, same listing): Sorceress journal 1.09 to 1.47 G, bot.log 155 to 224 M; a stalled Sorceress row (seed 6130) 2.27 G journal. Paladin journal 170 to 250 M, bot.log about 48 M. The brief's "journals of 50 to 530 MB" is too low for Sorceress rows by a factor of 3 to 4.

Write rate (V, 6152: bytes over 13887 s): journal 79 KB/s, bot.log 11 KB/s. Eight slots write under 1 MB/s. I/O throughput is not a limit on NVMe; space is.

At this rate a night like 12-18 (21 G) leaves about two nights before the disk is full, and about one and a half before the 15 G refusal of the capacity rule.

### What the bytes are

bot.log, seed 6152, 155 M, 628437 lines (V: one pass counting bytes per `msg`):

| Lines | Share of bytes |
|---|---|
| `nav.trace click`, `move`, `leg`, `plan`, `stall`, `resume`, `snapcallers` | 49.0 percent |
| `journal` (decision journal, internal/journal) | 21.1 percent |
| `input path` | 2.5 percent |
| `d2dtrace` (control channel round trips) | 2.2 percent |
| `minute`, `tick`, `pace`, `killtime`, `combat *`, `status`, `state`, the rest | about 25 percent |

The Paladin sample (6165) has the same shape: nav.trace 55 percent, `journal` 18 percent.

`nav.trace` is on because a dev build sets `D2BOT_NAV_TRACE=1` and `D2DCTL_TRACE=30s` itself (cmd/d2bot/main.go:241-245, V). The feature soak row already turns it off (`D2BOT_NAV_TRACE=${FS_NAV_TRACE:-0}`, tools/provingground/featuresoak-row.sh:22, V). Readers of nav.trace lines in the repo: tools/probes/knobsummary.py and the nav package itself (V: grep). rowmetrics.py, morning.sh, stallwatch.sh and levelfresh.sh do not read them (V).

Journal file, seed 6165, 211 M, 3.47 million lines (V: one pass counting bytes per verb):

| Verbs | Share of bytes |
|---|---|
| Snapshot reads from `d2dsrc.(*Source).Read`: `dump ...`, `debug players`, `state`, `debug portals`, `debug states`, `dump items`, `monsters`, `ground`, `npcs`, plus `debug missiles`, `debug level` | about 88 percent |
| `step` | 6.2 percent |
| `cmd` (the bot's inputs) | 2.5 percent |
| checkpoints (`C` lines, every 250 ticks) and the rest | under 4 percent |

The journal is always on for scenario runs, not only with `-journal`: cmd/d2scenario/run.go:481-485 and 1147-1151 set `D2DCTL_JOURNAL` when it is empty (V). The reason is evidence: `journalWrites` (cmd/d2scenario/fieldledger.go:42-83) counts accepted write verbs from it for the "writes after start" line. That count needs only the non-read verbs. The full stream is needed only by `d2ddet compare` (determinism rows).

### Compression (V: `zstd -3 -T1` at nice 19 on the worker host)

| Input | Output | Ratio | Time |
|---|---|---|---|
| journal 6152, whole file, 1093 M | 93 M | 11.7 | 2.9 s |
| journal, first 100 M, `zstd -9` | 8.7 M | 11.5 | not timed |
| bot.log, first 100 M, `zstd -3` | 9.4 M | 10.6 | not timed |
| bot.log, first 100 M, `gzip -6` | 12.1 M | 8.3 | not timed |

So 68 G becomes about 6 to 7 G with no loss, and a 21 G night becomes about 2 G. rowmetrics.py already reads `.gz` (line 81, V); it does not read `.zst`.

### CPU of logging and the journal (V: `go tool pprof -top -cum` on `GQP3/profile/cpu-w1.pprof` and `cpu-w2.pprof`, 60 s each)

| Node | Window 1 (68.7 s samples) | Window 2 (98.9 s samples) |
|---|---|---|
| `runtime.gcBgMarkWorker` | 39.0 percent | 45.6 percent |
| `runtime.mallocgc` | 17.4 percent | 11.5 percent |
| `d2dctl.(*Client).journal` (all of the journal) | 3.0 percent | 1.35 percent |
| of which `d2dctl.site` (`runtime.Callers` per line) | 1.6 percent | 0.8 percent |
| of which `d2dctl.ReplyHash` (sha256 and two regexps per reply line) | 1.2 percent | under 0.6 percent |
| `log/slog.(*Logger).log` (all logging, nav.trace included) | 0.45 percent | 0.17 percent |
| `os.(*File).Write` | 0.1 percent | 0.05 percent |

Logging plus journal is at most 3.5 percent of one d2bot. On a slot that costs 1.5 to 2.2 cores that is 0.03 to 0.06 of a core. Thinning logs to gain slots is not worth one evidence line. The CPU story is the collector, which belongs to reviews A and B; the three d2botgc cards already merged say "CPU per slot before/after needs a lab profile" (V: their `result:` lines).

The d2d side of the journal is the checkpoint: three extra reads every 250 ticks, 480 times in the Paladin run (119872 ticks). U as a cost, small by count.

### What limits the slot count

- Cores (V from the brief's numbers and the profile's `ps` lines: d2bot 99 to 161 percent, d2d 45 to 58 percent): a slot is 1.5 to 2.2 cores, so 16 cores hold 7 to 10 slots at 100 percent, and `d2dslot.sh` admits until load1 per core passes 2.0 (tools/d2dslot.sh header, V). That is the load 26 to 32 seen.
- Pace against load (S: 48 ledger lines with wall over 30 min under `~/.cache/andyrecert`; load1 is one reading at the start and includes other jobs, so this is a trend, not a curve):

| Paladin rows, load1 at start | n | Median pace (virtual over wall) |
|---|---|---|
| under 8 | 12 | 14.5 |
| 8 to 16 | 13 | 10.6 |
| 16 to 24 | 6 | 8.6 |
| 24 and over | 9 | 6.9 |

  Pace halves between a quiet host and load 24. If load under 8 is about 4 slots and load 24 is about 8, then 4 slots give 58 pace units and 8 slots give 55: the last four slots add nothing (S). The host is past its knee. More slots on this host need less CPU per slot first.
- RAM (V: `ps` RSS, `free`): d2d about 0.75 G, d2bot 0.11 to 0.19 G, so about 1 G per slot against 36 G available. Not a limit.
- Disk space: the limit today, see above.
- The capacity doc's cost table still says d2bot 0.2 cores and a lockstep slot 1.2 (private ops doc `docs/process/worker-capacity.md`, V read). Measured d2bot is 1.0 to 1.6. Every admission sum made from that table is low by about one core per slot.

### The stall watchdog (V: tools/provingground/stallwatch.sh:12 and a pass over two bot.logs)

`last_virtual` reads `tail -c 400000` and takes the last `pace` line. The bot writes one pace line per 60 wall seconds and the poll is every 60 s. Bytes written between two pace lines:

| Log | Median gap | p90 | Max | Gaps over 400 KB | Mean blind share of a poll |
|---|---|---|---|---|---|
| 6152 (Sorceress) | 702 KB | 1137 KB | 2415 KB | 168 of 231 | 35 percent |
| 6130 (Sorceress, the stall evidence copy) | 1307 KB | 1750 KB | 2237 KB | 134 of 163 | 52 percent |

When the window holds no pace line, `eval_one` returns 0 and does not touch the state (line 16). Poll and pace have the same period, so the phase is nearly fixed for a whole run: a run is either seen most of the time or blind most of the time. A blind run with a frozen clock that keeps logging is never stopped and holds its slot to the window end. The script is not slow: it reads 400 KB. I found no script in the tree that scans a whole 2 G file on a timer; rowmetrics.py takes 1.7 s for 155 M (V, timed). If something slow exists it is outside the repo (U).

Seed 6130's RUN.txt in the evidence folder has no STALLED line and its bot.log has no two equal pace values (V): that stall was not a frozen virtual clock, so the watchdog was right not to fire there. The blind window is a separate defect.

### Leftover slot folders (V: `ls`, `du`)

`pg-pg-<hash>` under each slot dir (`$D2D_SLOT_DIR`) folders stay after each run: 772 entries in slot 0, 19 G over all slots, 6 M to 127 M each (data cache, instance state). andyrecert.sh removes `$W/snaps` and `$W/pg` (line 109) but not these. Whether anything reads them later is U; nothing in tools/provingground does (V: grep).

Side note, low: andyrecert.sh:109 also deletes `$W/snaps`, the split captures that run.log just reported as "label EARNED". If the hero corpus is meant to be fed from recert runs, that is thrown away each run (U: may be intended, the runbook does not say).

## Evidence that must never be thinned

Keep byte for byte, for every run, forever (all small; under 12 M per run, under 1 M compressed):

- `RUN.txt` (tip, engine pin, binary, row, class, seed, tapskip arm, start, `rc`, VOID, STALLED, ttl lines), `run.log`, `slots.log`.
- `out/ledger.jsonl`: verdict, `d1` and `d2` hashes, `bot_sha256`, `d2d_sha256`, `bot_commit`, `writes_after_start`, `run_label`, `load1`, `pace`.
- `out/results.json` and the per-run `.json`, `.effcfg.json`, `.cheats.jsonl` (the runstart line), `.taps.log`, `.board.jsonl`.
- From bot.log: every line a judge or a table reads. Today that is `minute`, `pace`, `death autopsy`, `journal` (its `vtMs` is the clock of cmd/d2scenario/official.go and restart.go), `tick`, `combat *`, `killtime`, `boss run`, `farm picker`, `shop: bought`, `chores done`, `town budget`, `wp: activated`, `poverty mode`, the `Save and Exit requested` lines, every WARN and ERROR.
- From the journal: every line that is not a known pure read (so every write candidate and every input), and every `C` checkpoint line.

May be dropped or sampled once a row is judged and a sha256 of the original is recorded: `nav.trace *`, `d2dtrace`, `input path`, and the snapshot-read lines of the journal. Not before the judge has run, and not for RED, VOID or STALLED rows inside the keep period.

## Retention plan

| Tier | Content | Keep |
|---|---|---|
| 0 | the small files above | forever, on the worker host and in the cold dir |
| 1 | `bot.log.zst` | 30 days local, then the cold dir; forever for RED, VOID, STALLED and any row a doc cites |
| 2 | full `jnl.zst` | 7 days for GREEN, 30 days for RED, VOID, STALLED; then replaced by the lean extract (non-read verbs and `C` lines) with the full file's sha256 in a MANIFEST line |
| 3 | `pg-pg-*` under the slot dirs | removed when the run ends; older than 2 days removed by the janitor |

Every compression step writes `sha256 <original>` and `sha256 <compressed>` to a `MANIFEST` in the run folder before it removes the original. Expected steady state (S, from the ratios above): about 2 G per night instead of 21 G, and the existing 68 G shrinks to about 7 G.

## Ranked findings

### 1. High: journals are 89 percent of the run disk and can be compressed 11.7 times with no loss
Evidence: V, tables above. Risk to evidence: none if the judge reads the plain file first and the hash is recorded. Recommendation: compress `*.jnl` and `*.bot.log` at the end of `run_one` (after the `rc` line), `zstd -3 -T1` at nice 19; teach rowmetrics.py and `levelfresh.sh report` to open `.zst`; one pass over the existing nights. Cost: about 3 s of one core per G.

### 2. High: the stall watchdog misses the pace line on 35 to 52 percent of polls
Evidence: V. Risk today: a frozen row is not stopped, eats a slot for up to 8 hours and the seed stays unjudged; that is lost throughput and a row whose state is not written down. Recommendation: read the last pace line with a window that cannot miss (`tail -c 8000000`, the largest gap seen is 2.4 M, cost is still milliseconds), and treat "bot.log grows but no pace line in the window" as its own counted state after N polls instead of a silent pass.

### 3. High: the host is past its knee; logging is not the lever
Evidence: V profile (logging and journal at most 3.5 percent of d2bot), S pace table (8 slots give about the throughput of 4). Recommendation: stop adding slots on this host; fix the cost table (d2bot 1.0 to 1.6 cores, slot 1.5 to 2.2); measure the knee properly with one row and 2, 4, 6, 8 slots; record load1 at the end of the run as well as at the start so the ledger can draw the curve by itself. One driver-level idea for reviews A and B to judge, U: each d2bot runs with all 16 threads available to the collector; `GOMAXPROCS=2` or 3 set by the run driver would cap the dedicated mark workers per bot. It changes no game state under lockstep (S) but it must be recorded in effcfg and measured before any recert row uses it.

### 4. Medium: the journal records 88 percent pure reads that no judge uses
Evidence: V. This is the size cut that remains after compression and the only one that also saves CPU (up to 3 percent of d2bot). Risk to evidence: `journalWrites` depends on seeing every write; a lean mode must drop by a list of known pure reads and keep every unknown verb, so a new fork write verb is still counted. `d2ddet compare` needs the full stream: `-journal` and `determinism-run` keep the full mode. Recommendation: a `D2DCTL_JOURNAL_MODE=lean` that skips the snapshot-read verbs but still feeds them to nothing else, keeps `step`, `cmd`, inputs, every `debug`, `item`, `vault` verb not on the read list, and all checkpoints; d2scenario selects it unless `-journal` was given; the header line says `mode=lean` so a reader cannot mistake it for a full journal. Expected size: about 10 percent of today before compression (S from the verb table).

### 5. Medium: 19 G of leftover slot folders, and a second host needs three fixes first
Leftovers: V. Recommendation: d2scenario removes its `pg-pg-*` folder when the run ends cleanly, the janitor removes ones older than 2 days.

Second host (U throughout, nothing was run): the single-run entry `andyrecert.sh run ROW CLASS SEED` is enough to place Paladin rows (median 74 min wall, about 1 G RAM, V) on the gate host at its cap of 8 threads, which is 3 to 4 slots, as one labrun job that runs a small drain. The NAS is capped and shares disks with the forge; I would not put slots there. Before any row from a second host counts:
- Claims are `mkdir` under `$ANDY_OUT` on the local disk (andyrecert.sh:164). Two hosts can run the same seed. The queue must be split by host up front (a seed list per host) or the claim must live on a shared path.
- The ledger's `host` is `D2D_HOST_ROLE`, default the constant `builder` (tools/provingground/run.sh:28). Rows from two machines are indistinguishable. Record the real host role per machine.
- `pace` and `wall_s` differ per host, so the start-by rule (`ANDY_NEED_SORC`, `ANDY_NEED_PAL`) needs per-host values, and a row near the 600 wall minute cap can pass on one host and be cut on the other. Sorceress rows stay on the fast host until that is measured.
- The engine binary must be the pin build with the same `d2d_sha256`; a rebuilt binary on another host has another hash and reads as a different engine in the ledger. Copy the binary, do not rebuild.

### Low
- The drain queue is hard-wired to two rows (andyrecert.sh:52). A second queue file (row, class, seeds key) would let the same claim, breaker and stall logic drain other rows; today other series copy the script's behaviour by hand (the DMG, GK, GL folders are separate `ANDY_OUT` values, V).
- `results.json` holds the same 2.9 M `state.board` array as the per-run `.json` (V: both files, key sizes). Harmless once compressed.
- run.sh builds three binaries per run (lines 20-25). With the build cache it is seconds, but 8 slots starting together run 8 links at once; 17 `d2bot` and `d2scenario` copies (1.1 G) sit under the night folders (V: file count by extension).

## Proposed cards (text only)

**A. andyzst: compress journals and bot logs after the judge**
Lane lab. Owns: `tools/provingground/andyrecert.sh`, `tools/provingground/andyrecert_drain_test.sh`, `tools/provingground/rowmetrics.py`, `tools/provingground/rowmetrics_test.sh`, `tools/provingground/levelfresh.sh`.
Acceptance: (1) after the `rc`, VOID, ttl or STALLED line, `run_one` writes a `MANIFEST` with sha256 and size of each `*.jnl` and `*.bot.log`, compresses them with `zstd -3 -T1` at nice 19 and removes the originals only when `zstd -t` passes; (2) a missing `zstd` leaves the files plain and prints one WARN; (3) rowmetrics.py and `levelfresh.sh report` read `.zst` (through `zstd -dc`); (4) a `compress DIR` verb does the same for an old night, dry by default; (5) the drain test covers the manifest and the kept-on-failure path.

**B. stallwin: the watchdog cannot miss a pace line**
Lane lab. Owns: `tools/provingground/stallwatch.sh`, `tools/provingground/stallwatch_test.sh`.
Acceptance: (1) the window is at least 8 M or the search runs backwards to the first pace line; (2) a test log with 2.5 M between pace lines and a frozen value returns 75; (3) a bot.log that grew since the last poll with no pace line found is counted in the state file and reported as `NO-PACE` in RUN.txt after 10 polls (not a kill); (4) one poll on a 2 G file takes under 1 s (ratio test, no wall ceiling).

**C. jnllean: lean command journal for scenario runs**
Two cards, linked. Core card owns `internal/d2dctl/journal.go`, `internal/d2dctl/journal_test.go`, `internal/d2denv/env.go`; lab card owns `cmd/d2scenario/run.go`, `cmd/d2scenario/fieldledger.go` and its test, `docs/d2d-determinism.md`.
Acceptance: (1) `D2DCTL_JOURNAL_MODE=lean` skips only the verbs on an explicit pure-read list and writes `mode=lean` in the header; an unknown verb is always recorded; (2) checkpoints are unchanged; (3) `journalWrites` gives the same count on a full journal and on its lean form for three recorded journals, Sorceress and Paladin; (4) `-journal` and `determinism-run` force the full mode and `d2ddet compare` refuses to compare a lean file with a full one; (5) the size of a lean journal of one recorded run is stated in the result. Ship dark for recert rows: the running control series finishes on the full mode, the switch happens at a series boundary and RUN.txt carries a `journal lean|full` line.

**D. slotclean: remove per-run slot folders**
Lane lab for the runner, ops for the janitor. Owns: `cmd/d2scenario/run.go` (the folder it creates) or, if that file is taken, `tools/provingground/andyrecert.sh`; ops: `tools/tmpjanitor.sh` in the ops repo.
Acceptance: (1) a run that ends with a result removes its `pg-pg-*` folder under the slot dir; a BLOCKED or crashed run keeps it; (2) the janitor removes such folders older than 2 days when no lock holds the slot; (3) dry run lists what would go and its size.

**E. slotknee: measure the knee and fix the cost table**
Lane ops (cost table, `d2dslot.sh` admission) with one lab run plan. Owns: the ops capacity doc and `tools/d2dslot.sh`; lab: `tools/provingground/run.sh` (host role, load at end).
Acceptance: (1) one Paladin row, same seed set, run at 2, 4, 6 and 8 slots inside the night window, throughput (sum of pace) per arm in a table; (2) the cost table carries the measured d2bot and d2d cores with the date; (3) the pool default follows the knee minus one; (4) the ledger line gains `load1_end` and a real host role per machine (additive fields); (5) only after (4): a pilot of three Paladin rows on the gate host with a per-host seed list, reported as Unverified until the engine hash matches the pin build.

Not proposed: turning `nav.trace` off for recert rows. It is half of bot.log, but bot.log is 13 percent of the disk and compresses 10 times, logging is under half a percent of CPU, and those lines are what a nav stall autopsy reads. If it is wanted later, `D2BOT_NAV_TRACE=0` in `run_one` does it (the feature soak already does); record the value in RUN.txt and switch only at a series boundary.

## What I did not check

- No lab run, no profile of my own; the two profiles are from one Paladin run in one Act 1 dungeon and may not match a Sorceress run.
- The d2d-side cost of the checkpoint reads.
- The gate host and the NAS: nothing was read or run there; the second-host section is reasoning from the scripts.
- Whether any tool outside this repo and the ops tools reads the leftover slot folders or uncompressed journals.
