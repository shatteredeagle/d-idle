# armsdb spike: can a derived SQLite file reproduce our published arm numbers? (2026-12-28)

Card armsdb. One-day spike, owner decision 2026-12-28: build it, keep it only if it reproduces the published numbers exactly. Tags: V = measured by running the tool on the worker host on 2026-12-28; U = unverified. Nothing was run in the game and the corpus under `~/.cache/andyrecert` was only read.

## What was built

`tools/provingground/armsdb.py` (stdlib: sqlite3, json, glob; it borrows `rowmetrics._open_log` for the `.bot.log.zst` stream). `build` drops and recreates the file, so it is always rebuildable. Tables: `schema_version`, `arm` (one row per `out/results.json`, official.* flattened, ledger label and writes, minute and event counters), `assertion`, `seed_ledger`, `manifest` (ARM.txt blocks plus pin, tree, claim), `effcfg` and `effcfg_knob`, `minute` (one row per `minute` log line: age, clvl, area, step, xp, kills, deaths, gold, ammo) and `event` (character died, Andariel killtime). Every row has a `source` path. Views `v_lever` and `v_g1` hold the published definitions. Built for five experiments only (the g1-necro set and the four amazon lever sets). Test: `python3 -m unittest tools/provingground/armsdb_test.py` (4 tests on a synthetic corpus, pass).

Cost (V): build 16 to 24 s for 5 experiments (34 arms, ~25 bot logs of up to 260 MB, 32,594 minute rows); file 16.7 MB (17 MB, `~/.cache/armsdb-spike/arms.sqlite`). The effcfg `file_sha256` and knob rows are in, ARM.txt `tree` and `knobs` are stored as text.

## Comparison: published vs SQL

All cells below are from `python3 -I tools/provingground/armsdb.py query lever|g1` (V).

| source doc | what | cells compared | exact | differ |
|---|---|---|---|---|
| night 1 | clvl / kills / deaths at vmin 250, 500, 1000 per arm (8 arms) | 24 | 24 | 0 |
| night 1 and 2 | minutes at 0 arrows (12 arms) | 12 | 12 | 0 |
| night 1 and 2 | longest 0-arrow stretch under 81 gold (12 arms) | 12 | 12 | 0 |
| night 1 and 2 | kills/h (12 arms) | 12 | 12 | 0 |
| night 2 | clvl/kills/deaths for the 4 amajab arms | 12 | 12 | 0 |
| night 2 | `no bound attack skill` count (12 arms) | 12 | 12 | 0 (after a definition fix, see below) |
| night 1 and 2 | green yes/no per arm (12 arms), and the counts 1 of 4 / 2 of 4 / 1 of 4 | 12 + 3 | 15 | 0 (with one assumption, below) |
| G1 necro | label Earned, writes 0, boss_killed ok, vmin, wall min, clvl at kill, deaths, effcfg hash, 8 arms | 64 | 64 | 0 |
| G1 necro | 8 of 8 GREEN Earned judged, seeds 129408 to 129415 | 3 | 3 | 0 |
| G1 necro | "median virtual minutes about 1955" | 1 | 0 | 1 |

Total 167 of 168 cells exact. Examples: amahold 129435 reads `10 / 1729 / 0`, `12 / 3294 / 5`, `15 / 6369 / 18`, 121, 57, 385, green, as published; necro 129413 reads vmin 2543.0, wall 138.8, clvl 20, deaths 19; the SQL median of the eight GREEN vmin is 2082.4.

## Differences and why

1. G1 necro median: the doc says "about 1955"; the sorted values it lists (1366.7, 1566.5, 1580.0, 1829.6, 2335.2, 2395.9, 2405.1, 2543.0) give a median of 2082.4 (mean 2002.8). 1955 matches neither. It is an error in the published reading, caught by the SQL (V). Not a definition difference.
2. `no bound attack skill` count: my first build counted every log line containing the phrase and got 36,722 for seed 129444 against the published 21,229. The published figure counts lines whose `msg` is that message. The logger also writes `last line repeated` lines (`times` field) that carry the phrase in `line`; they add 57,543 - 21,229 repeated hits on 129444 that the published count leaves out, so the published count is a lower bound on the number of events. Definition finding: the `arm` table now stores both (`no_bound_attack` = msg lines, matches the doc; `no_bound_collapsed` = sum of `times`, the missing part). After the fix all 12 values match.
3. "Green" in the lever docs is a reading of the pass rule, "still gaining at 1000" is not defined. I used kills at vmin 1000 greater than kills at vmin 500; with it the green set equals the published one. A different reading could differ on a marginal arm (U).
4. Not differences but staleness: the necro doc was written with seeds 129416 and 129417 pending; the corpus now holds them as VOID (744 and 270 virtual min, no kill). The doc's 8 of 8 judged stands. Lever arms have no `writes_after_start` in `ledger.jsonl` (0 of 16 rows carry it), as the lever docs say; the necro arms carry it on 8 of 10.

## Time to answer, SQL vs the old way (V for the old way)

| question | old way | SQL |
|---|---|---|
| lever table for 12 arms (stats, stretch, kph, no-bound) | `/tmp/lever_stats.py` over 12 zstd logs: 15.7 s wall, and the script lived in `/tmp`, so a new session would rewrite it | `query lever`: 0.13 s after a 22 s build, no script to find |
| necro table (deaths, clvl at kill, vmin, wall, labels) | per-arm `zstdcat`, results.json, ledger.jsonl and effcfg by hand, a page of method text in the doc | `query g1`: 0.13 s |
| a new question (e.g. which arms ever sat at 0 arrows past vmin 500) | new script | one SELECT over `minute` |

The build is the cost: it must be rerun when arms finish (22 s for five experiments; the whole 25 GB corpus is not tried, U). The old way reads each log once per question; the index reads it once per rebuild.

## Verdict and recommendation

Reproduced exactly: every lever number (clvl/kills/deaths at three marks, 0-arrow minutes, stretch, kills/h, green counts, no-bound counts after the fix) and every G1 necro table cell, 167 of 168. The one miss is an error in the published median, and the one definition gap (the no-bound count) is itself a finding the old script hid. By the owner's rule (keep only if it reproduces the published numbers exactly) it passes. Recommendation: keep it, as a derived and rebuildable file (never committed, never a source of truth), with these limits: rebuild per experiment on finish, views carry the published definitions so every number says how it was computed, and the "green" reading needs an owner-approved definition before the view is cited. Not done (U): other experiments, `jnl` and `board` data, a nightly rebuild hook, writes-after-start from d2cheat ledgers.

## Follow-up (card armsdbfollow, 2026-12-29)

Tags: V = measured by running the tool; U = unverified; nothing was run in the game and the corpus was only read.

- Coverage: `build` with no `--exp` now indexes every experiment dir under `~/.cache/andyrecert` (a dir with an `ARM.txt` or a `*/out/results.json`). An arm that cannot be read (no `results.json`, malformed JSON, an exception while reading its log) is skipped whole and counted in `build_warnings` (experiment, arm_dir, what, detail, source); `experiment_built` lists each experiment with its arm and warning counts.
- Views: `v_green_lever` (the lever "green" parts, `still_gaining` = kills at virtual minute 1000 greater than kills at 500) and `v_arm_summary` (one line per arm). The green definition is a reading that reproduces the published set, NOT an owner-approved definition: it is flagged "pending owner confirmation" in the view text and in `view_doc`; do not cite a green count from it as a gate result until confirmed (U).
- Full corpus (V, 2026-12-29, nice 19, 25 GB corpus): 34 experiment dirs, 147 arms, 203,829 minute rows, 13 warnings (all `no results.json`, unfinished arms), build 208.8 s wall, file 103,211,008 bytes (98 MB).
- Incremental: `build --since YYYY-MM-DD` keeps the existing file and (re)adds only experiments whose dir changed on or after the date or that are absent from `experiment_built`; a full build writes `OUT.tmp` and renames it. `tools/provingground/armsdb_refresh.sh` rebuilds `~/.cache/andyrecert/arms.sqlite` (flock, nice 19, exits 0 whatever happens; `ARMSDB_SINCE=DATE` makes it incremental). It is not wired to any caller yet: whoever finishes an arm (the arm launcher or Orrery) calls it (U).
- Definition findings, both stored: (1) the G1 necro doc says median virtual minutes "about 1955"; the eight GREEN values it lists give 2082.4 (mean 2002.8), so the published median is an error, not a definition difference. (2) The "no bound attack skill" count in the lever docs is `no_bound_attack`, the lines whose `msg` is that message; it excludes the logger's collapsed `last line repeated` lines, which `no_bound_collapsed` (sum of their `times`) holds. The published figure is therefore a lower bound on the events (seed 129444: 21,229 msg lines against 57,543 collapsed repeats). Both columns are in `arm` and in `v_arm_summary`.
- Seed ledger: `seedpool.py release-unstarted` appends audit lines without a `seed` key; the build skips them.
