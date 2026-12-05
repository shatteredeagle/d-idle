# Trace detectors: what they find in the lab logs (2026-12-05)

> status: current. Tool: `d2why -detect [-json] [-n N] FILE...` (cmd/d2why/detect.go, internal/tracedetect). Card TASK-2043. Idea from the Diablo2Clientless Trace tool (docs/research/priorart/other-bots-and-tools-2026-12-05.md, GPL-3: ideas only, nothing copied). Tags: V verified (how), U unverified.

## What it reads and flags

It reads the bot log (JSON lines or text slog, mixed logs fine) and prints a table with one verdict line per detector, a phase table and the first N findings per detector. It exits 0 whatever it finds (`-json` prints the report for a dashboard). No new log line was needed: every input exists today.

| Detector | Input (log lines) | Rule |
|---|---|---|
| potions_wasted | engage `preempted_by act=drink-*` (hp), `guard: drank X at life N%`, `potion: pack drink`; older logs: `combat fight ... potions= minlife= mana=` | drink at 70% life or more; fight summaries only when the log has no engage lines and end mana is 50% or more (the summary counts mana potions too, U) |
| boss_not_attacked | engage `idle ms= dist=` with the target tier boss | idle 8 s or more, dist 12 or less |
| attacks_hit_nothing | `cast expect failed`, engage `cast_failed`, engage `attack hostiles=0` | each one |
| loot_left | `loot: pack full, item left on the ground`, pickup summary `Nx no room`, `loot deferred` | each item once |
| phase_time | `state from to activity`; fights from `ev=fight phase=end dur` (outermost only) | time per state, longest stay with its activity text; with no state lines, fight share of the log |
| nested_or_late | engage-journal `fight phase=start` while a fight is open; 3 `combat fight.tick` with 0 ticks within 1 s; `sched: late tick`; `invariant: a nested fight was refused` | one finding per nesting episode (max depth) |
| pinned | engage `idle ms>=5 s` with hostiles and dist 3 or less; `fight.tick attacks=0 sec>=5 maxHostiles>0` | a stack of such records ending together is one episode |

Tests (V, `go test -p 1 ./internal/tracedetect ./cmd/d2why`): synthetic positive and clean fixtures per detector, the Neo case (6 fight records with 0 ticks and a 12 s idle with 8 hostiles), and a 30-line real excerpt of a lab Sorceress run (crowd of 23, fights started inside the retreat walk). The first draft of the tests was written together with the code, not before it (not strictly fail-first).

## Findings over real logs (V: the command shown, run read-only on the lab logs)

| Set | potions_wasted | boss_not_attacked | attacks_hit_nothing | loot_left | nested_or_late | pinned |
|---|---|---|---|---|---|---|
| Sorceress, 26 runs of the last two days (`d2why -detect <runs>`), 4669 s of log | 0 | 0 (no boss in these logs) | 61 (46 `no_effect` Fire Bolt, 13 `cast_failed`) | 0 | 36 episodes (23 nested starts, deepest 90; 13 stacks of 0 tick records) | 49 records, 6377 s, longest 501 s |
| Paladin, the Neo run log of 2026-12-05 (one 14 h log) | 0 | n/a (older bot, no engage lines) | 0 | 8 (pack full) | 4 (the 12:30 incident and 23:03, 09:35, 10:00: the same four as the incident note) | 5, 65 s |
| Paladin, 6 early runs of Oct 29 | 0 | 0 | 0 | 0 | 0 | 0 |
| Sorceress, old 24 h soak (Nov 2, no engage lines) | 266 (U: mana potions at high mana are not separable) | n/a | 0 | 439 | 0 | 0 |

Phase time: the Neo log spent 44314 s of 49805 s in `resupplying`, one stay of 36240 s with the activity `Returning to town` (U: an overnight stall or a sleeping laptop; the log has no line inside it). The Sorceress logs of the last two days carry no `state` lines at all (fights 46% of the log).

## What it means

1. The Neo signature is not Paladin only: the Sorceress logs of the last two days hold 23 nesting episodes, up to 90 fights deep, with fight records of 263 to 501 s and 0 attacks (U on the exact seconds: the record's `sec` of an outer fight may include the inner ones). Cards 2240 and 2241.
2. Many Fire Bolt casts with `no_effect`: existing card TASK-1480 (castnoeffect); this run adds the count (46 in 26 runs).
3. A 10 h `Returning to town` in the Neo run: card 2242.
4. Pack full left 8 items on the Paladin run and 439 in the old soak: card 2243.
5. Potion waste cannot be told for mana potions and rests on old fight summaries: the `combat potion` line has the raw life and no max, so the detector uses the engage drink line. No bot log change was made.

New cards: TASK-2240 to TASK-2243 (To Do, not pulled).
