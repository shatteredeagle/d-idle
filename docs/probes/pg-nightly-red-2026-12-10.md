# Proving Ground nightly red since 2026-12-04: diagnosis (2026-12-10)

Author: agent pgnight (weekly review 2026-12-09, action A-3). Tags: V = read from the logs and ledger spools of the worker host, U = not verified.

## What the review said, and what the logs show
- Review: "one failing replay job (`heal.town` seed 11)". V: not so. The unit exits 1 because job `tiers` (and `e2e`) exit 3. The last night (2026-12-09, 134 runs) ended `tiers` with 20 RED, 3 BLOCKED of 55 rows in the first stage and 47 RED rows over all stages; `e2e` had one VOID (no measured event). The `pairs` job (the replay comparison) printed BOT-SIDE divergences (`cmd skillpt` against `debug players` at equal state and tick) but is not what fails the unit. The `heal.town` line is not in the 12-09 log (U: it was in an earlier night's log, which is overwritten each night).
- So no single in-repo test or golden file turns the nightly green. The reds are scenario findings, by family (V, 12-09 log):
  - `board.*` (14 ids, both Paladin and Sorceress): `409 done` on start/stop replies, `parked` log lines. The card note of `board.sm.stop-idempotent` already records that its API triggers are WALL seconds from the bot start and the chunk can be done before they fire; on a host with two parallel slots and a full day of load that race loses. U: timing flake under load, or the quest board changes of 2026-12-06..09 (`parkrelease`, `qwait`, `stopstartunpark`); needs one lab run per family to tell.
  - `drill.act2.*` (duriel, cube, amulet, radament): quest bits or items missing after the budget. U: product or budget.
  - `combat.*` (pets, traps, corpse, teleport, point spell): the expected log line never appears. U.
  - BLOCKED: `cain.scroll.sandbox` needs `D2D_BIN_SANDBOX` (never set in the nightly: infrastructure, it can only be BLOCKED there); `combat.hammer-in-pack*` selfcheck `skillpts`.
- Nothing was quarantined: 47 reds are real signal or unproven flake, and a quarantine list that large would hide the control again. The needs-you line stays true until the families are triaged.

## Why the status doc said "(no runs recorded)" (the in-repo root cause)
- V: 64 ledger spools of the nightly (894 lines, 2026-12-03 to 12-10) sit in the worker host's mirror under `provingground-out/*/ledger.jsonl`. Every line has no `branch` field, because `nightly.sh` exported `PG_EVENT` but not `PG_BRANCH` (the mirror is a scratch worktree, so `pgenv.sh` cannot derive it). The status doc filters on `main`, so it dropped all 894 lines.
- Fix here: `tools/provingground/nightly.sh` exports `PG_BRANCH=main` (caller value wins). The generated doc is regenerated from the 894 lines stamped main (as the fixed wrapper writes them): 375 rows, 21 BLOCKED now.
- Not in this repo (ops repo, report only): the ledger is never ingested. `d2-pg-ledger-pull.timer` is not installed, `pg-ledger-pull.sh` reads the old builder host, and the ledger file on the board host does not exist. The nightly runs on the worker host and its spools land in the head box mirror. Proposed: the pull reads the mirror's `provingground-out/*/ledger.jsonl` locally (no ssh), runs after the nightly, then `status_doc.sh LEDGER PAGE.json` and commits the doc.
- `/pg` 404: the board (ops repo, `agentstatus`) has no `/pg` route at all; no link to it exists in this repo except the generated banner, which now says so. Building the page is an ops-repo task (data: `d2scenario ledger page-json`, read by `internal/scenario/pgpage.go` PGPageVersion 1).

## Next steps (U, owner decides)
1. Triage the three red families with one lab run each in the 00:00 to 08:30 EST window (owner decision 2026-12-10) (board first: run `board.sm.stop-idempotent` Paladin 11 with `-parallel 1`; if green, the family is load flake and the API trigger times need a virtual-time trigger).
2. Set `D2D_BIN_SANDBOX` in the nightly env or tag `cain.scroll.sandbox` tier none for the nightly.
3. Ops repo: ledger pull from the mirror, `/pg` route, age tile.
