# Why the merge queue and CI keep failing (2026-12-05)

> status: point-in-time (marked "current" when written; banner 2027-01-02, dated-name triage; not kept up to date, today's rules are in docs/decisions.md). Original:. Card ciflow (TASK-2150). Counts come from the queue file of the merge queue (`queue.jsonl`, items with status failed and a finish time in the last 7 days; 475 merged, 50 failed, 11 dropped in that window). Tags: V = counted from the queue file, S = from the owner's list of facts of the day, U = not measured.

## Failures by reason (last 7 days, 50 failed items) V

| Reason | Items | What fixes or covers it |
|---|---|---|
| go-whole gate (wiring and adapter tests per-package runs miss, e.g. cmd/d2bot TestProductionTypesSatisfyTheRunnersOptionalInterfaces) | 13 | `tools/ci/gowhole-early.sh`: the wiring slice in about 25 s on the worker host |
| ownscheck in preflight (files outside the card's `owns:`, found after the agent said done) | 11 | `tools/precommit-cards.sh` and the git hook: the same check at commit time |
| non-additive conflict in a shared file (heldout.json 4, backlog-howto.md 3, funwire.go 2, plandata test 2, others) | 9 | heldout.json split into `data/seeds/heldout.d/`; the rest are code or doc files two agents both edited: not fixed here |
| preflight phase over its 300 s budget (labrun sync of the mirror 348 s in one log) | 7 | not fixed here (worker-host sync time) |
| preflight "gate would fail", nothing touched | 3 | per-case |
| hygiene (game code or data in the repo) | 2 | per-case; precommit-cards does not run it, preflight-local does |
| leakcheck (private host or path in the diff) | 1 | precommit-cards runs leakcheck on the staged diff |
| worktree with uncommitted tracked changes | 2 | preflight-local reports it; the hook does not |
| sharedgen failed (go build cache path), branch missing locally | 1 + 1 | per-case |

The bad-card block is not in the table because it never produced a failed item: `mergeq add` refuses before an item exists (S, empty `controls:` on tasks 1805/1806; task-2020 Done without `evidence:`). It stopped every unrelated add for hours.

## What changed

- A. `tools/backlog/check.py` takes `--base REF` (or `$CHECK_BASE`): a finding on a card file the branch did not change is a WARN for that branch; a changed card, a duplicate id and a dependency cycle still FAIL. Main's CI runs it without a base and still fails, so the bad card gets fixed. `tools/preflight-local.sh` passes the base; the queue's preflight passes it too (ops repo branch `agent/ciflow-ops`, `tools/mergeq.py`). Tests: `tools/backlog/test_check.py` (BaseTest, a fixture git repo), `tools/tests/test_mergeq.py` in the ops repo.
- B. `tools/precommit-cards.sh` (about 2 s): backlog check on changed cards, cardstate, ownscheck, leakcheck on the diff. `tools/preflight-local.sh` runs it first. `tools/install-hooks.sh` installs it as a pre-commit hook (`--staged`: unticked boxes only warn mid-work; `SKIP_CARD_CHECKS=1` skips once).
- C. The seed register is `data/seeds/heldout.json` (old keys) plus one file per branch in `data/seeds/heldout.d/<branch>.json`. Readers: `scenario.ReadRegister` (official guard, sweep seeds), `data/seeds/check.py` `load()` (also used by `tools/fiddyn/analyze.py`). Nothing was migrated.
- D. `new_task.py` is not hung, it is slow: `backlog task create` runs `git log -- backlog` for each of the 362 local and remote branches (config.yml `check_active_branches`, `remote_operations`) to pick an id, minutes at this branch count. With `check_active_branches: false` it takes 6 s (V, measured; not committed because the config is shared and the setting guards against id collisions between branches). `new_task.py` now times out at 240 s with that explanation instead of hanging. Pruning merged `agent/*` branches is the real fix.
- E. `tools/ci/gowhole-early.sh`: vet and the `Wiring|Satisf|Adapter|Production` tests of cmd/d2bot, internal/bot, internal/combat, sent to the worker host at nice 19 (25 s measured). Run it for any change under internal/bot, internal/combat or cmd/d2bot.

## Left

- Windows CI: two tests fail on the runner (card wintestsci, TASK-1812, job is continue-on-error); the dark-launch `review_by` cap went red once on main. Not touched.
- Non-additive conflicts in code files (funwire.go and similar) and the 300 s preflight budget need a different fix (smaller branches; mirror sync speed).
- Branch pruning to make `new_task.py` fast again.
