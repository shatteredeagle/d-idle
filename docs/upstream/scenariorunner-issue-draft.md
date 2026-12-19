# ScenarioRunner issue draft: a headless, tick-stepped runner and what it reproduces

> status: DRAFT, not posted, owner approves first (card srfinish, TASK-75109, 2026-12-19). Scope follows the Opus review in [../probes/sr-p5-opus-review.md](../probes/sr-p5-opus-review.md) section "What a one-page upstream issue may claim". Nothing is posted to GitHub until the owner says so.

Tags below: V = checked, with the record named.

## Title (proposed)

Headless scenario runner: byte-identical event logs and state hashes on repeated runs

## Body (proposed text)

We built a headless, tick-stepped scenario runner on a fork of this project (no wall-clock read in the stepping path) to check how repeatable the simulation is. In our runs it gave byte-identical event logs and state hashes, field by field (FNV-1a 64 plus sha256 over a named set of fields, a named exclusion list, and a rounded column equal to the test's own function), in these cases:

1. One scenario run twice in one process, with the heap shifted and the clock origin moved (a second run starts with a different clock origin).
2. Five separate processes at once, with address randomisation on, different priorities, and one pinned to a core.
3. The same in the headless app (the scenario file run through the app with dummy video and audio).

Controls behave as they should: a different map seed, a different rng seed, or one changed setup value differs from the first tick; a command moved by one tick differs at exactly that tick.

Scope, stated plainly:
- Two Act 1 scenarios of 3,300 ticks each (one with a level change and a return, one with missiles, kills and drops), checkpoints every 25 ticks.
- One host, one compiler build. The same results were seen again on a second day (2026-12-18 and 2026-12-19).
- "Identical" means identical on the hashed fields. Some members of the world state are outside the hash on purpose (for example the quest records beyond Act 1); the exclusion list is documented.

What this does not show: other hosts or compilers, other acts or classes, a memory-checker pass, or anything about long, bot-driven runs.

Happy to share the scenario format, the runner and the comparison scripts if useful, and to open a PR for whatever part you would want.

## Evidence behind each line (kept out of the issue)

| Line | Record |
|---|---|
| in-process twice, heap shifted, clock moved | sr-p5-proof.md T1 (V) |
| five processes at once, priorities, pinned | sr-p5-proof.md T2 (V) |
| same in the headless app | sr-p5-proof.md T5 (V) |
| controls, exact first differing tick | sr-p5-proof.md T3 (V) |
| second day | sr-p5-t4-day2.md (V, green; session tier ran 3 processes, not 5) |
| hashed fields only | sr-p3b-hashfix.md "Left" list, Opus review (V) |

## Left out on purpose

T6 and the bot, memory-checker cleanliness (T7 is partial: only heap-fill and stack-fill substitutes), cross-host or cross-compiler, session hash equal to world hash (it is not), fork commit ids, the lab, `-ignore state`, the word "deterministic" without the scope.

## Before posting

Owner reads and approves. Pick the target repository and whether it is an issue or a discussion. Check the text with `go run ./cmd/leakcheck -mode fail`-style eyes: no hostnames, paths or names.
