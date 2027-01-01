# Epic: the scenario runner, the maintainer's whole runner section

> status: current, 2027-01-02 (card srbook, TASK-76320). Rewritten: the 2026-12-17 text (five asks in our fork, phases P1a to P6) is superseded by four merged upstream PRs and a wider bar. Owner approved the program 2027-01-02. Fork code is not in this repo; upstream code lands in psi29a/d2decomped, one PR per claim, each posted only on the owner's go (SR PRs are outside the fidelity cap of 5).

## Where it stands (V = checked 2027-01-02 against upstream GET and repo records; U = not checked)

- Merged upstream, opened by us, merged by the maintainer: #1238 (five processes, three level changes), #1239 (`FrameClock`, `--headless --frame-clock stepping`), #1245 (`d2d.statehash/1`, event lines in tick order), #1309 (`tests/runner/`: `WorldSession`, `Driver`, 8 setup ops, seal). Before them his own #982 (`test_world_determinism`). V.
- #855 (our `--lockstep`) is closed, 2026-12-27. V.
- His 1.5 "Done when" sentence is met for the World tier by his test plus these PRs. V existence; a fresh run on current upstream main is U here (the confirm run has its own result line).
- Not built upstream: a whole-session tier (`GameSession`), key/click/pad input, screenshots, moved `debug` setters, `tests/*_d2d.py` off devctl, 1.4 event kinds beyond what #1245 derives, hash coverage of the not-covered list, a scenario with 1000+ active ticks. V (status table 2027-01-02).
- The fork's app tier (`AppSession`, `--scenario`, JSON file, socket adapter) stays private until the owner says otherwise; the 2026-12-27 order is to be revisited only if the maintainer asks for a `GameSession` (owner decision pending).

## The bar (owner, 2027-01-02)

The maintainer's whole "Scenario runner" section of `docs/design/modding.md`: headless session and tick; C++ scenarios; setup ops only in the runner with today's `debug` setters moved; input as Commands and as key, click and pad; screenshots to a fixed folder; `tests/*_d2d.py` moved off devctl. Plus his 1.5 sentence (same event log and state hash, with monsters, missiles and drops).

## Cards (plan section 1; names, the coordinator assigns ids)

| Card | What | Depends on |
|---|---|---|
| srdesign2 | design note: session tier, input, screenshots, mid-run level change, JSON-file question | none |
| srevents1 to 4 | 1.4 events: hit/miss/block, kill/death, drop, state on/off (serial, one `Event` variant) | chain |
| srhash1 to 3 | hash coverage: quest records, monster and missile members, `lay` fields and config (serial, one `hash_state`) | chain |
| srdeaths | World-owned `deaths_started`, interleaved-Worlds test | none |
| srscen1000 | scenario with hits, misses, blocks, a level change, a death, 1000+ active ticks, 5-process run | srevents1-2, srhash1-2 |
| srdebuginv, srdebugmove, srpymove | inventory, then move `debug` setters and `*_d2d.py` onto the runner | srdebuginv first |
| srsession1 to 3 | upstream port of the session tier; also carries the fork-rebase work (`fkrunnerrebase`) | srdesign2 and the maintainer's answer |
| srinput, srshots, srjson | key/click/pad, screenshots, JSON file offer | srsession2 (srjson: his answer) |
| pr4diff (75742) | game.exe differential for the 8 setup ops | lane-lab |
| srr3levels (75116) | keep or close after srhash3 | srhash3 |

Order: start now, in parallel and with no maintainer wait: srdeaths, srhash chain, srevents chain, srdebuginv, srdesign2. Waits on him: srsession*, srinput, srshots, srjson, app-needing srpymove. At most 3 SR PRs open at once (proposal, owner may change). Proof per card class: plan section 3.

## Done when

Every row of the bar above is met upstream or the maintainer has said in writing that it is not wanted, and srscen1000 is green. Superseded: phase cards P1a to P5 (done), sr-p6-split (covered by the ladder cards and the four merges). Kill criteria K1 to K5 of the old plan: [../research/scenario-runner-build-plan.md](../research/scenario-runner-build-plan.md), section 6. PR body material: [../upstream/scenariorunner-issue-draft.md](../upstream/scenariorunner-issue-draft.md).
