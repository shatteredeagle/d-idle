# Decision: retire or merge ops branch agent/nowaitload (Fable item L1)

> status: recommendation for the owner (outcome not readable from this repo, UNVERIFIED); nothing in the ops repo was changed (read-only git commands only).

Tags: V = verified by the command named, U = unverified.

## What the branch is (V)
Commands in the ops repo: `git log master..agent/nowaitload`, `git rev-list --left-right --count master...agent/nowaitload`, `git diff --stat master...agent/nowaitload`.
- Tip `b9a28455a`, 2 commits of 2026-12-22 (`7de47e0bf`, `b9a28455a`). At the time of this check master (`ab5b8cde6`) is 22 commits ahead, the branch 2 ahead. A linked worktree for it still exists in the ops worktree area.
- 6 files, +99/-5:
  - `tools/mergeq.py`: new `MERGEQ_NOWAIT_DOCS_FREE` (default 1); a pushed head whose items were all docs-only (`docs_head` stored on the item at merge) counts 0 against `MERGEQ_NOWAIT_MAX`. Red still holds everything.
  - `tools/merge_batch.sh`: when the 1 minute load is above `MERGE_BATCH_LOAD_MAX` (default 40), preflights run one at a time. Separate idea, only active when `MERGE_BATCH_PF_PAR` > 1.
  - `docs/mergefast.md`, `tools/test_ops3.py`, `tools/tests/test_merge_batch.py`, `tools/tests/test_merge_wt.py` (pins the cap with `DOCS_FREE=0`).

## Does master already contain it? (V)
No. `git grep` on master for `NOWAIT_DOCS_FREE`, `docs_head` and `MERGE_BATCH_LOAD_MAX` in `tools/mergeq.py` and `tools/merge_batch.sh` finds nothing; master `nowait_decision` still uses `len(inflight - aux) >= NOWAIT_MAX`. No equivalent was merged under another name.

## Does it still merge? (V)
`git merge-tree --write-tree master agent/nowaitload` exits 0 with a tree id and no conflict lines: a clean three-way merge today. The only newer master commits touching `tools/mergeq.py` are `ac4ee0592`, `0f642256d`, `2bf0bf034`, `544f9c0c4`. U: whether the branch's tests still pass on the merged tree (not run; would need the ops test suite).

## Is it moot at cap 10? (V for the cap, U for the effect)
- V: the worker env already has `MERGEQ_NOWAIT_MAX=10` (was 6; the default in code is 3), per the CI timing breakdown (section 6) and the coordinator's note. That is option 1 of the 12-22 probe; the branch is option 2 (count only code heads).
- The branch only matters when docs heads fill the cap. With a cap of 10 the cap is rarely reached, so the docs-free count adds little. U: no measurement of how often the cap of 10 is reached; the queue timings (`queue.jsonl`) could answer it.
- The cifast work (removal of the serialising concurrency group on main, per the coordinator) lets more heads get a CI verdict and shortens the pending window, so heads resolve sooner and the cap binds even less. U: I read that as the brief states it; I did not re-check the workflow.
- The `merge_batch.sh` load throttle is unrelated to the cap and only acts at `MERGE_BATCH_PF_PAR` > 1. U: whether the worker sets that.

## Recommendation: retire
Reasons: (1) the problem it solved (docs branches held by a full cap) is already handled by the higher cap; (2) it adds a second counting rule and a `docs_head` field to queue items in the most delicate file for a benefit nobody has measured; (3) it carries 22 commits of drift and has sat unmerged for 5 days with no one missing it; (4) a retired branch is not lost: the commits stay reachable by hash (`7de47e0bf`, `b9a28455a`) until the ops repo is garbage collected.
If the load throttle is wanted on its own, file a small card for it and cherry-pick only the `merge_batch.sh` hunk and its test; do not revive the docs-free counter unless the cap is lowered again.

## Owner commands (not run)
Run in the ops repo. The branch is unmerged, so `-D` is needed; the worktree must go first.
```
git worktree remove <the nowaitload worktree path from git worktree list>
git branch -D agent/nowaitload
```
To keep a pointer before deleting: `git tag archive/nowaitload b9a28455a`.

## If the owner prefers to merge instead
The merge is clean today (above). Needed before it goes in: rebase onto current master, run `python3 -I tools/test_ops3.py` and `python3 -I tools/tests/test_merge_batch.py` and `test_merge_wt.py` on the worker host, and set `MERGEQ_NOWAIT_DOCS_FREE` explicitly in the worker env (default 1 changes behaviour on deploy).
