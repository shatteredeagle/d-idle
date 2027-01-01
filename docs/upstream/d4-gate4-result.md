# Gate 4 result: the Taunt length-0 candidate (timedstate D4), base 4c5eb09ce vs tip f92130072

> status: current (card d4gate4, TASK-75717, 2026-01-01). Result doc written by the decomp lead from the lab lane's facts (lane-lab ran the builds and the scripted runs; I re-read the stored traces and journals on the worker host, read-only). Nothing was posted, pushed or commented. Pack: `docs/research/pr-timedstate-d4-evidence-pack.md`; card text: `docs/upstream/d4-gate4-card-draft.md`.

Tags: V read = I read it in a stored file today; S = lane-lab's report, not re-run by me; U = not shown.

## Verdict

**Gate 4: shown, but not as worded.** The scripted hashes are identical everywhere the fix does not act. In the Taunt scenario the fix changes the taunted monster's curse end time and, through that monster's behaviour, later its core state and, by frame 1000, player state; nothing else differs (field-level result below, S from the lab's private-fork debug run). Gate 4 as the pack worded it, "confined to the taunted monster's curse field", is therefore **not strictly true**, and the pull request claim must be worded as what it is: **Taunt never ends, like game.exe**, with the downstream behaviour change named, not "nothing else moves". Part A holds on lane-lab's report (S); the sixth test is an oracle mode compared d2d-to-d2d only. The pack keeps `PROOF: incomplete` until the owner decides on posting.

## Builds (S, lane-lab)

| | fork branch | tip | binary |
|---|---|---|---|
| base | `lab-d4gate4-base` | `21a79d279c` | `d2d.lab6-d4base`, md5 prefix `d3b6070d` |
| tip | `lab-d4gate4-tip` | `593110426d` | `d2d.lab6-d4tip`, md5 prefix `708d9e51` |

Both are the lab-patched builds (lockstep clock, `step`, `debug cast`, journal). Driver: ops repo branch `agent/d4gate4`, commit `d49bb6b64`, `tools/d2ddet/d4gate4.py`. Traces: `existing`, `taunt-ctl`, `taunt` under the lab cache directory, `base/` and `tip/` (V read for every number below).

## Part B: state hashes (V read of the stored traces, unless marked)

| step | scenario | base vs tip | evidence |
|---|---|---|---|
| 2 | `existing`: passive Zombie, Blood Moor, 3 x 500 steps | IDENTICAL | 4 samples, 0 differ, final sha256 `47852e1a...` equal |
| 2 | `taunt-ctl`: the Taunt scenario with no cast, 1000 frames | IDENTICAL | 201 samples, 0 differ (hash and rounded hash) |
| 3 | `pair.sh` seed 23, 5000 ticks, 10,594 commands, the full bot, base run A vs tip run B | IDENTICAL | the two journals are byte-identical (same md5) |
| 4 | `taunt`: Barbarian, `debug cast 137` on a spawned Zombie, 1000 frames | DIFFERENT | 199 of 201 samples differ; the first differing sample is frame 25 (the cast is queued at frame 15, so about 10 frames after it); 189 of 201 differ in the rounded hash too; 2 repeats per binary gave the same result (S) |

Reading: the control with the same scenario and no cast is identical, so the difference in step 4 comes from the cast, and the cast is the one place the fix acts (`until` of a length-0 Taunt: no end instead of 25 frames). The difference is deterministic across the repeats (S), so it is the fix and not noise.

## Field-level diff (S: lane-lab worker's run on the private fork, relayed by the coordinator 2027-01-01; I did not re-run it and its output files are not in the stored trace directory I can read)

Builds: base + 3 lab-only debug commits (`lab-d4gate4-base-dbg` 139a60f74) and tip + the same 3 (`lab-d4gate4-tip-dbg` 2f2376560), both on the private remote. The debug patch (lab only, never upstream): with `D2D_SR_SPLIT=1` each monster hash is split into `.core`, `.curse`, `.states` and `.more` and printed as `sec <name> <fnv>` lines; `debug states` prints the curse skill, level and `until`. Taunt scenario, base vs tip:

| frame | what differs |
|---|---|
| 15 (before the cast lands) | nothing |
| 25 and 26 | only `m3.curse` (the taunted Zombie): base `until` 2000 (= now + 25 x 40 ms), tip `until` 4294967295 (never ends) |
| 50 | base's curse has expired, tip's stays (the fix working); `m3.core` and `m3.more` differ as well, downstream (U: not split by field) |
| 100, 300 | same as 50 (S, as reported: "same") |
| 1000 | also `pl.id`, `pl.unit`, `pl.items`, `pl.timers` differ (probably the zombie behaving differently with and without the curse; U, not traced) |

`m1` and `m2` (the other Zombies) never differ; no other section differs; the rounded hash is identical at frames 25, 26 and 50 (S). The step-4 trace I re-read agrees with the first divergence at frame 25 (V read: the whole-state hash differs there, 199 of 201 samples overall).

## Limits (U, stated plainly)

- **"Only the curse field" is not true, as shown above.** Earlier version of this limit, kept for the record: The trace hash covers the whole state. Taunt's effect afterwards (the monster keeps the state and keeps acting on it for the whole run, where base drops it after one second) legitimately moves the monster's later movement and therefore the whole-state hash. A field-level diff (dump the monster's state list at frame 25, 26, 50 on both binaries) would show that the first divergence is the curse slot; not run.
- **Step 3 is one run.** One seed, one pair of runs (U for more). The same-binary comparison of two runs is NOT equal at command index 6 on either binary (`pair-d4b.out`, `pair-d4t.out`: run A starts with `labels status` at tick 0, run B with `step 3`), so the startup is nondeterministic on the base too (V read). That is why the cross-binary comparison uses the one complete journal from each side (base run A, tip run B, both 2,020,243 bytes, md5 `70e3fa64...`); the other journal of each pair is 1,782 bytes. It is a valid equal-hash result for those two journals; it is not a proof of determinism of the harness.
- **Amplify Damage** (the same put with a non-zero length) was not run: the Barbarian has no such skill (S). Its claim rests on the differential in the pack (length non-zero unchanged).
- **State-hash size guards** were bumped at merge of the lab branches; new upstream members are not hashed (S, U what they would show).

## Part A: the six exit-77 tests

Data directory for the runs: the lab's data copy (`D2_MPQ_DIR`, S).

- `test_curse_resistance`, `test_target_cursed`, `test_iron_maiden`, `test_taunt_think`, `test_cursed_search_think`: **exit 0 on base AND tip** (S: lane-lab's earlier report, relayed by the coordinator 2027-01-01; I did not re-run them and the exit codes are not in the stored trace files I read).
- `test_sk_resist`: an oracle mode, **exit 77 on both builds by design** (it needs `--resist CASES`; S, lane-lab). With the 48,028 cases generated by `tools/emu/sk_resist.py gen 400 7`, the d2d output is **identical on base and tip** (V read: `sk.base.data` equals `sk.tip.data`, `sk.cases` has 48,028 lines). This compares d2d with d2d: the game.exe half of that oracle was **not run** (S, lane-lab), so it shows the fix does not move this rule in d2d, not that d2d matches game.exe on it. Environment the tests read: `D2_MPQ_DIR`, `D2_PATCH_INSTALLER`, `HOME` (S).

Part A is therefore closed for the six tests as far as lane-lab's report goes (five exit 0, one oracle mode identical); the exit codes themselves are S.

## What this changes in the pack

- Gate 4: from "not run" to SHOWN BUT NOT AS WORDED (hashes equal everywhere the fix does not act; the Taunt scenario differs from frame 25 in the taunted monster's curse end time, then its core and, by frame 1000, player sections; five tests exit 0 and sk_resist is d2d-to-d2d identical, S). The PR claim must say Taunt never ends, like game.exe, and name the downstream behaviour change.
- Unchanged: gate 2 (C5, passes for the narrowed claim), gate 5 (verifier report: no finding against the claim).
- **Decision for the owner, nothing posted:** whether the timedstate D4 pull request may go with gate 4 as PARTIAL (the hash difference is explained by the cast and the fix), or waits for the field-level diff and the five test results. `docs/contracts/upstream-pr.md` asks for gate 4 to hold; I do not judge "explained" as "held" on my own.

## Writes after start

0 on my side (I read stored files only). The lab runs' write count is in lane-lab's run record (U, not in the facts I was given).
