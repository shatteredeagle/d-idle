# Weekly review 2026-12-09: actions A-1..A-5 and decisions U-2, U-3, status on 2026-12-10

> status: record, docs only. Source of the actions: [2026-12-09.md](2026-12-09.md) sections "Actions" and "Owner decisions". Evidence: `git log origin/main` since 2026-12-09 (main at `95895c340`), `tools/mergeq.sh list` (ops repo), branches under the worktree directory, cards and probe docs named below. Tags: V = read in a file or log named here, U = not shown by the evidence. Nothing here was run live.

Strict rule used: DONE only if the review's own "Done when" sentence is met by evidence on main. Otherwise the row is IN PROGRESS or NOT STARTED.

## Board

| Item | Status | Short reason |
|---|---|---|
| A-1 Bind soaks, soak the real 0.1.6 | IN PROGRESS | Linux soaks of the exact rc bundle recorded; macOS and the M32/M25 readings not shown |
| A-2 Gates in the launch path | IN PROGRESS | labdriver is on main; migration (labdriver2) is queued; the nightly preset-fresh row and relaunch counter have no commit |
| A-3 Proving Ground nightly green and visible | IN PROGRESS | status doc fixed and cause named; nightly is still red (47 reds); no age tile found |
| A-4 Re-certify Andariel on the shipping engine | IN PROGRESS | andyrecert branch is WIP and queued; no result rows |
| A-5 One real update, one first-hour script | IN PROGRESS | scripts and stand-in drill are on main; the real 0.1.7 drill on three systems is not done |
| U-2 What a kit row may write | NOT STARTED (owner) | no decision recorded; label docs unchanged |
| U-3 First unlock distance | NOT STARTED (owner) | ADR 0036 accepted as written; option (c) needs the first-hour script and an outside player |

## A-1 Bind soaks to drafts and soak the real 0.1.6

- Done on main (V): `9e085e475` soakbind (macsoak writes a binding line: bundle sha256, bot commit, effective-config hash vs expected, verdict criterion 9-config); `f586d5834` / `dd005146b` parkstuck (shipped soak passes a cleanly parked hero); `190c8de1c`, `e2f544dce`, `4e79ecefe` linuxsoak3 harness fixes; `7da68faf9` soaktrip2.
- Rc cut: `abf5cfa30` / `0c060590e` rc016 publishes 0.1.6 as a release candidate (tag commit `1767faa24`, hash `bfaf8094fdc6`), so the "re-cut or accept" half is answered by ADR 0037 item 5.
- Soak of the exact bundle: `docs/probes/linux-soak-0.1.6-rc-bound-2026-12-10.md` (runs C and D, binding V). Its verdict table shows run C with two FAIL checks (2 no-stall, 5 clean-stop) and run D passing the stall check; read the file for what each means before counting it (U: I did not re-judge them).
- Rule changes: ADR 0037 (`963fb8d91`, `b12da2c93`): Windows 8 h soak is no longer a hard gate (smoke is enough); Linux and macOS 8 h soaks stay hard.
- Remaining: a macOS soak of the rc bundle (no record on main, U), a Windows smoke (`12f6600ed` winsoak.sh exists, no run record), and the M32 and M25 readings. Owner: coordinator for the runs, mechanical agent for the soak.

## A-2 Put the gates in the launch path

- On main (V): `tools/labdriver/` and `docs/process/lab-driver.md` (card labdriver, merged; `482105ee5`). Its doc says no live run was made and the real state dir was only migrated read-only.
- Queued: #2656 `agent/labdriver2` (branch commit `e88012609`: phase2b parity, TTL by host cap, backoff, ledger, migration runbook).
- Not found: any commit for the nightly `app.preset-fresh-andariel` row for both classes (E15) or the relaunch-counter fix; `~/.cache/earnedrun` is still the live driver until the migration runs (U: not checked on the host).
- Remaining: merge labdriver2, run the migration, add the nightly row, fix the counter, then seven nights of verdicts. Owner: coordinator.

## A-3 Proving Ground nightly green and visible

- On main (V): pgnight card (merged `bb2794450`): `nightly.sh` exports `PG_BRANCH=main`, status doc regenerated from 894 spooled lines, and `docs/probes/pg-nightly-red-2026-12-10.md` shows the red is 47 real scenario reds plus one VOID e2e, not one `heal.town` replay row. This replaces the review's diagnosis.
- Not found: a fix or quarantine for the 47 reds, an age tile (M19). M23 is not green.
- Remaining: triage the 47 reds (board, act2 drills, combat), add the age tile. Owner: d2-worker for the fixes, coordinator for the quarantine decision.

## A-4 Re-certify Andariel on the shipping engine

- Branch `agent/andyrecert` (commits `555fe60f1` WIP G1 recert rows and seeds, `e52648b51`): queued as #2652, waiting for CI of main. Related queued: #2658 `andyfix` (`526b74003` boss notes only, no behaviour change). `andyarms` (dark Andariel knobs) is held to 0.1.8 by ADR 0037 item 5, so it is out of scope.
- No run results for 10 fresh seeds per class on the shipping engine are on main (V: none in `docs/probes` by that name).
- Remaining: merge andyrecert, run the table on one host and build, publish rows. Owner: coordinator launches, mechanical agent runs (rule of 2026-12-04).

## A-5 One real update and one first-hour script

- On main (V): `8ba2ede31` and `8570dd677` (`updatedrill.sh`, `firsthourcheck.sh`, `docs/bundle-drills.md`, card TASK-26412); `8a94f37a8` updrun: the real 0.1.5 to 0.1.6 drill cannot run because 0.1.5 predates `DIDLE_UPDATE_BASE` (record `docs/probes/update-drill-0.1.5-to-0.1.6-2026-12-10.md`); `be1ec9061` stand-in drill 0.1.6 source to a stand-in 0.1.7 on Linux, six assertions pass (`docs/probes/update-drill-standin-2026-12-10.md`; the shipped binary and release key were not used).
- Not done: the throwaway 0.1.7 drill with the shipped 0.1.6 on three systems, and a recorded run of `firsthourcheck.sh` (no probe doc found, U).
- Remaining: Linux real drill, macOS and Windows drills, a first-hour probe doc. Owner: coordinator (needs macOS and Windows hosts).

## U-2 Kit label (option A or B)

- No decision is in `docs/decisions.md` (latest relevant bullets are 2026-12-04 and 2026-12-06) and no label doc changed since the review (V: no commit on main matches). The review's recommendation was A for the release claim, B never.
- Related: ADR 0037 item 5 carries the 0.1.6 evidence over to stable 0.1.7, which makes the unresolved label the open part of the Andariel claim.
- Remaining: owner picks A or B; then `docs/process/run-labels.md` and the two disagreeing kit definitions are aligned by a docs agent.

## U-3 First unlock distance

- Owner accepted ADR 0036 as written (`79abf4c78` adr0036acc), which keeps quest auto-start at Baal on Normal, i.e. option (a) in effect. Implementation merged: `d74c95f5f` playcap, `cc594acf2`/`3482e7854` unlock, `4d56b8ae2` hcdouble, `b83ba38ef` agencydocs.
- No decision on an early rung (b) or on (c) (first-hour script plus one outside player). Both gate on A-5's first-hour probe.
- Remaining: A-5 first-hour probe, one outside player, then the owner decides.
