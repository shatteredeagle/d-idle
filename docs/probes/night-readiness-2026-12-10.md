# Night readiness, 2026-12-10 (window 00:00 to 08:30 EST)

Read-only check taken at about 16:10 EST on 12-10. Nothing was started, flipped or killed. Tags: V = verified by the command named.

| # | Check | Result | Evidence |
|---|---|---|---|
| 1 | origin/main has the night pieces | OK (V) | `git ls-tree` shows tools/provingground/andyrecert.sh and .py, tools/linuxsoak-gate-evidence.sh, tools/macsoak-gate-evidence.sh, release/gates.json, task-27801 (nightv2), the two night plan docs |
| 2 | main-night worktree | OK but 226 commits behind (V) | clean at 6fb9d04fe; origin/main 27e9d9cca. Advance at 22:00 as planned |
| 3 | linuxsoak5 launch.sh | OK with a catch (V) | TAG 1767faa24, effrepo at that commit, bundle and run-E dirs present, START_AT default 00:00, ttl 29400 s (ends 08:10). Its default WT (soakh4) no longer exists: arm with WT=$HOME/code/d2lod-wt/main-night (macsoak.sh there has the record-only h4 floor) |
| 4 | fork binaries and data | OK (V) | both binaries run; `--version` prints only 0.0.0-unknown (no embedded hash), the .txt next to the e882f88b build gives the pin and sha; d2d.current -> d2d.rebase-20261208-e1c33aac-linuxbuild (flip pending); data has the mpq files; hero corpus: pal-canary-clvl20 (Doofer), pal-earned-before-andariel-2628, sorc-earned-before-andariel-2730, sorc-earned-clvl20, sorc-earned-clvl21 |
| 5 | andyrecert drain --dry | OK (V) | engine pin e882f88b accepted; 6 slots, Sorceress level.fresh-andariel-sorc-b-recert, seeds 6114 to 6117 (repeats are a dry-run artifact: claims are released), 977 min left now, about 510 at 00:00. Needs 490 min per Sorceress run, so slots must start by 00:20 and all fit before 08:30 (tight: 20 min margin) |
| 6 | box state | WATCH (V) | root 154 GB free (91 percent used), the cold disk 1.5 TB free, load 19 on 16 cores (day agents), live agents: act2m4, devupdate, macsoak016c, macsoak016e (the two Mac soaks and others); many dead registry rows, none killed |
| 7 | timers | OK (V) | d2-pg-nightly.timer and d2-nightly-race.timer inactive; both still enabled (a reboot would restart them) |
| 8 | other | see below | |

## Engine stability (check 2)
Behaviour changes on main since main-night (not docs/cards): act3portal 0ecb74215, padfix b59eaf4e0, act3town 3097b19aa, act34auto b0ee9bc0b, cfgorder c6f0cddae and 9f9c77ce0, hopwords, buildlint8 451ac8dc8 (lint only), shipdigest 20007b447 (report only), trayfix d9a4d3ab4. These touch internal/bot, internal/task and data/. The Andariel recert and soak run Act 1 only, so risk is low, but re-pointing main-night at 22:00 pulls all of them in; decide whether the soak should run the pinned rc bundle (it does: the bundle is the 0.1.6 tarball) and the recert the bot at main-night.

## Other risks
- The soak must be armed with WT=main-night and run under 8 h: arm after 22:00.
- Load 19 at 16:00 will be gone only if the day agents and the two Mac soaks' helpers finish; re-check at 23:30.
- ANDY_NEED_SORC=490 leaves no retry slot for a failed Sorceress run.
