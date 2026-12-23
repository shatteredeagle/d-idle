# Run retention: the lab run cache janitor

> status: current (card runjanitor, TASK-75562). The script lives in the private ops repo (`tools/runjanitor.sh`); this page is the policy and the operating guide. The numbers are defaults; the owner decides them.

Every lab arm leaves snapshots, saves and a profile in the lab run cache on the worker host (about 16 to 20 arms a day once the Act 2 earned runs run). The janitor keeps the verdict evidence and removes the bulk.

## Retention table (defaults, all overridable by env)

| Run class | Keep whole | After that | Keeps |
|---|---|---|---|
| GREEN (`results.json` status GREEN) | 48 h (`RJ_GREEN_H`) | delete the `snaps`, `snapshots`, `saves`, `save`, `pg`, `pprof` dirs; compress a plain `*.bot.log` to `.zst` | `results.json`, `ARM.txt`, `effcfg.json`, `bot.log.zst`, the compressed journal `.jnl.zst`, everything else under `out/` |
| GREEN journal (`*.jnl`) | 6 h after `results.json` was last written (`RJ_JNL_H`), no wait for the 48 h ages | compress to `.jnl.zst` (`.gz` if zstd is missing) and remove the plain file; an arm with an open handle is skipped | the compressed journal |
| RED, VOID or BLOCKED | 7 days (`RJ_RED_DAYS`) | one archive `<night>/<arm>.tar.zst` replaces the dir | the archive for 180 days (`RJ_ARCHIVE_DAYS`), then it is only LISTED for the owner, never deleted by the script |
| Unknown (no `results.json`, PENDING or any other status, mixed statuses in one arm) | always, never deleted | listed with its age in days; after 14 days (`RJ_UNKNOWN_DAYS`) the needs-you item `run-unknown-old` lists them, closed when the list is empty | everything |
| Any class with an open handle (a process cwd or fd under the dir, read from `/proc`) | always | skip | everything |
| Any class whose newest file is younger than 48 h (`RJ_MIN_H`) | always | skip | everything |
| Free space below 40 GB (`RJ_WARN_GB`) | n/a | needs-you item `run-disk-low` | n/a |

Class source (V: read on the worker host on 2026-12-23, results.json of the runs there held status GREEN 69, RED 59, VOID 67, BLOCKED 74): the first `"status"` of every `<arm>/out/results.json` and `<arm>/<level dir>/out/results.json`. "Earned" is a run label, not a status; only the status decides. Owner decision (2026-12-23): BLOCKED is handled like RED and VOID. For the owner to decide: what an unknown arm is worth; the janitor never deletes one, it only lists it by age and raises the needs-you item after 14 days.

## Cold archive root

Owner go 2026-12-23: archives and compressed GREEN journals go to the cold store, in an explicit directory (`RJ_ARCHIVE_ROOT`, default an archive dir on the cold store of the worker host). The night/arm layout is kept under it. The directory must already exist (an unmounted disk therefore never gets a directory on the system disk); when it is unset, missing, a symlink, `/`, `$HOME`, inside the run cache or looks like a Wine prefix or the game dir, the janitor says so in the report and keeps the local behaviour. A copy is verified (size, then `zstd -t` or `gzip -t`) before an original is removed; a failed copy keeps the original and counts as an error. A stub `ARCHIVED.txt` (path, size, date) stays in the arm dir; an arm dir holding only that stub is skipped. Archives and cold journal dirs older than 180 days are only listed. The report prints `cold free: <GB> GB (<pct>% used)` and raises the needs-you item `run-cold-low` below `RJ_COLD_WARN_GB` (200).

## How it scans

Only the glob `<root>/night-*/*/` (one arm dir each) under `RJ_ROOT` (default the lab run cache). It never runs `find` from `/` or a mount root, never follows symlinks (a symlinked arm or heavy dir is skipped and reported), and refuses a root that is `/`, `$HOME` or missing. Arms are handled oldest first, at most `RJ_MAX_PER_RUN` (40) per pass; a deletion error is logged and never stops the pass.

## Reading the report

`tools/runjanitor.sh` (same as `--report`) changes nothing. Lines, one per action:

- `green <arm>: N heavy dir(s), M plain bot.log/jnl, frees ~X GB` : what `--apply` would delete or compress. The compress part is an estimate of 80 percent (U); the heavy dirs are measured with `du`.
- `red <arm>: archive and delete original, frees up to X GB` : an upper bound; the archive keeps some of it.
- `keep unknown (<why>) ... age Nd` and the `unknown arms older than 14d` line (also the needs-you item), `skip open handle`, `skip symlink`: never acted on.
- `LIST for owner (archive older than 30d)`: the owner deletes these by hand if wanted.
- `summary:` GB per rule and the total; `skipped:` counts per reason and `over cap N (~X GB next pass)`.
- Last line: `disk free: <GB> GB (<pct>% used)` for the run-cache filesystem. It is also written to the status file (`RJ_STATUS_FILE`) for the tick, and below `RJ_WARN_GB` the needs-you item is raised (in report mode too; a warning deletes nothing).

## Turning it on

1. The user timer `d2-runjanitor.timer` (every 30 minutes) runs `--report` only. The owner installs it like the other ops units; nothing here enables it.
2. Let it run report-only for at least two days and read the summary lines (`grep runjanitor <worker log>`): are the unknown and BLOCKED counts and the GB per rule what you expect?
3. Set the numbers if the defaults are wrong (environment of the unit: `RJ_GREEN_H`, `RJ_RED_DAYS`, `RJ_ARCHIVE_DAYS`, `RJ_UNKNOWN_DAYS`, `RJ_JNL_H`, `RJ_ARCHIVE_ROOT`, `RJ_COLD_WARN_GB`, `RJ_WARN_GB`, `RJ_MAX_PER_RUN`).
4. Switch on deletion only by the owner's decision: run `tools/runjanitor.sh --apply` once by hand, then change the service `ExecStart` to `--apply`. Nothing else ever passes `--apply`.

Test: `bash tools/tests/test_runjanitor.sh` (offline, temp tree: GREEN, RED, VOID, young, open handle, unknown, symlink, cap, refused roots).
