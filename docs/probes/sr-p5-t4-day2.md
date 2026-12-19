# sr-p5 T4 second day: the T2 and T5 runs repeated on the next day

> status: current, 2026-12-19 (card srfinish, TASK-75109). Headless runs on the worker host, no game window, nothing of anyone else touched; no build, no fork change. Day one is [sr-p5-proof.md](sr-p5-proof.md) (2026-12-18). Fork build cited by commit only: `5051ddd36`, private remote, branch `scenario-runner`.

Tags: V = checked this run (command named), S = inferred, U = not checked.

## Verdict

**GREEN: on the second day (2026-12-19) every hash and every event file equals the value recorded on day one, byte for byte** (V). The plan's "repeat on a second day" row of T4 is met for these two scenarios on this host and these two binaries. It does not show anything about other hosts, other builds or other days than these two.

## What ran (V)

- Same binaries as day one (sha256 checked before the run): `scenario-run` `1d38e670...f64ec`, `d2d` `f9178f48...54f4162`. Same scenario files: `p5a.json` `a5c362d7...4895b1`, `p5b.json` `cf2f943e...9afa`, `p5a_seed4.json` (negative control for the session tier). Address randomisation on (`randomize_va_space` 2).
- World tier (T2 harness, `p5-run5.sh`, five separate `scenario-run` processes at once, each its own HOME and cwd, nice 0/19/17/12/5, the fifth pinned with `taskset -c 3`): p5a and p5b.
- Session tier (T5 harness, `p5-sess5.sh`, `d2d --scenario`, `SDL_VIDEODRIVER=dummy`, `SDL_AUDIODRIVER=dummy`): p5a, p5b, p5a with map seed 4. **Deviation from day one: 3 processes at once, not 5** (the brief caps d2d at 3 at once; the script copy only changes the loop count, the pinned process is not among the three, so the "one pinned to a core" part of T5 was NOT repeated on day two, U).
- Started through `tools/agentrun.sh srfinish` at nice 19; no burners were added (T4's load part was day one). Host load about 4 to 5 during the run (V, `uptime`). One first attempt wrote nothing (relative scenario path after the harness `cd`); its empty outputs were deleted and the run repeated with absolute paths, nothing else changed.

## Result, against day one (V)

| Run | Processes | H lines, sha256 (first 12) | Event file, sha256 (first 12) | Exit codes | Day one |
|---|---|---|---|---|---|
| world p5a | 5 | all `b94887dabe61` | all `6e638655aa93` | 0 0 0 0 0 | equal |
| world p5b | 5 | all `d07e266dbb72` | all `e49b1e9ea411` | 0 0 0 0 0 | equal |
| session p5a | 3 | all `f33053285f43` | all `21790d75b906` (42 lines) | 0 0 0 | equal |
| session p5b | 3 | all `bcf6ba26d33f` | all `3f49ae9367f6` (68 lines) | 0 0 0 | equal |
| session p5a, map seed 4 | 3 | all `bca5adbffff1` | all `882c5f4abe58` | 0 0 0 | equal |

Full 64-hex values are the ones in sr-p5-proof.md T2 and T5 sections; the first-12 columns above were compared and the five H-file hashes and five event-file hashes were also compared in full by `sha256sum` (V). 132 H lines per file.

## Limits (U)

Two calendar days, one host, one build, two Act 1 scenarios. "Next day" is a different date; the host may not have been rebooted (it had been up six days, V `uptime`), so a changed boot-time state was not tested. Session tier on day two used three processes, not five. This is not evidence for cross-host or cross-compiler identity.
