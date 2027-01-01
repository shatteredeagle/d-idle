# Proving Ground results ledger: how it is turned on (card pgledgeron)

> status: current, 2026-11-21. Code of the ledger line and the status page: `internal/scenario/ledger.go`, `cmd/d2scenario/ledger.go` (card pgledger, TASK-743). Design: `docs/design/fable-review-2026-11-21/proving-ground-gate.md` section 5; owner answer Q6 (the ledger lives on the board host next to the status files). The ingest command, the pull script and their timer are in the private ops repo and are described here by role.

## Path of one result

1. `d2scenario exec-one` writes one ledger line per run into `<out>/ledger.jsonl` on the host that ran it (the spool: a lost labrun pull cannot lose it) and, when `PG_LEDGER_CMD` is set, pipes the same line into that command.
2. The builder wrapper `tools/provingground/run.sh` sources `tools/provingground/pgenv.sh`: it reads host config from an env file on the builder (`PG_ENV`, default `/data/pg/env`, may set `PG_LEDGER_CMD`; the address of the board host is host config and is never in this repo) and fills `PG_EVENT` (default `manual`; the scheduler sets `merge`, `nightly` or `smoke`), `PG_BRANCH` (`agent/<worktree name>`, from the mirror path), `PG_JOB` (the labrun job id). A value the caller already set wins. `PG_CARD` and `PG_LANE` are passed through when set.
3. The board host holds the ledger (`$D2_PG_LEDGER`, default next to the agent status files) and one ingest command: validate, refuse a line without provenance or setup tag, append under a lock, skip a run id it has. The builder has no credential for the board host (V: none was created for this card; a push needs one), so the board host PULLS: a 10-minute user timer reads every `provingground-out/*/ledger.jsonl` of the last 3 days from the builder and feeds each file to the ingest command (idempotent, a refused file is reported and does not stop the others). A host that does have a credential can set `PG_LEDGER_CMD` in its env file and push as well; both paths are safe together.
4. The status page `docs/process/proving-ground-status.md` is generated from the ledger by `d2scenario ledger status-doc` (ops wrapper `pg-status-doc.sh`); it is committed like any generated file by `tools/provingground/status_commit.sh` (card pgstatusfresh, below).

## State on 2026-11-21

- V: `tools/provingground/pgenv_test.sh` (3 checks) and the ops tests `test_pg_ledger_pull.sh` (pull, idempotent re-pull, a spool without provenance refused and nothing of it written) and `test_pg_ingest.sh`; the pull timer is installed on the board host.
- U: no scenario has run on the builder since the wiring, so the live ledger holds no line yet and the status page shows no runs. The first builder run is the proof (checklist below). The builder was unreachable by ssh for a long stretch of this session (memory at its cap), so the pull itself has not touched the live builder.
- Nothing is EARNED yet (no earned-save card); runs BLOCKED before exec-one are not ledgered.

## Checklist for the first run (needs the builder and a hidden-instance-free scenario)

1. `labrun BUILDER --lane long --detach --notify -- tools/provingground/run.sh -id town.resupply -class Paladin -seed 11 -parallel 1` from a worktree on this change.
2. After the job: `<mirror>/provingground-out/<stamp>/ledger.jsonl` has one line with `event` manual and `branch` agent/<worktree>.
3. Within 10 minutes the board host's `pg-ingest.py --count` increases by one; run `pg-ledger-pull.sh` by hand to skip the wait.
4. `go run ./cmd/d2scenario ledger status-doc -in <ledger> -out docs/process/proving-ground-status.md` and commit the page.

## Why the page stopped at 2026-12-10, and the schedule (card pgstatusfresh, 2027-01-01)

- V (git log of the page, ops `pg-ledger-pull.sh`, `systemctl --user list-timers` on the head box): the page was last committed 2026-12-10 (card pgnight). Since then the ingest works (the pull timer runs every 10 minutes, the ledger had 3199 lines, newest 2027-01-01) and the pull already regenerates the page, but only inside a disposable checkout ("left for a coordinator to commit; nothing is pushed"). No script or timer ever committed it, so the committed page froze while the ledger grew (375 rows then, 461 now).
- Fix in this repo: `tools/provingground/status_commit.sh LEDGER [PAGE.json]` regenerates the page and commits it when it changed (deterministic page, so an unchanged ledger makes no commit); test `bash tools/provingground/status_doc_test.sh`. The page now prints the newest ledger run date, so a stale page is visible at a glance.
- Owner-applied step (private ops repo, not done here): in `tools/pg-ledger-pull.sh` replace the `status_doc.sh LEDGER PAGE.json` call in `$PG_DOCS_TREE` by `tools/provingground/status_commit.sh "$LEDGER" "$PAGE"` with `PG_STATUS_PUSH=origin:HEAD:refs/heads/bot/pg-status` set; the merge queue (or the coordinator) then merges `bot/pg-status` into main once a day. The pull timer is the schedule (every 10 minutes, commits only on change).
- CHEATED-only rows: the `flag` column says `cheated-only: cannot count toward stable` when every judged run of the scenario and class is CHEATED or IMPOSSIBLE (BLOCKED runs are not judged); the page header counts them. The existing `stability` and `runs` columns are enough, no streak column was added. On 2027-01-01 this flags 392 of 461 rows, which is why nothing is `stable`.
- Regenerated from the live ledger: `tools/provingground/status_doc.sh ~/d2lod-status/pg-results.jsonl` (ledger on the board host, local to the head box).
