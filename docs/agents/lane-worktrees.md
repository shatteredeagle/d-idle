# Lane session worktrees are never removed

> status: current (card lanesafe, 2026-12-24).

`~/code/d2lod-wt/lane-*` and `~/code/d2lod-wt/lanesup` are the standing worktrees of the lane sessions. Each is a long-lived session root: the sidebar workspace and the lane file load from it, so removing one drops the lane out of the workspace.

Rules, enforced in the ops repo (tools `worktree-prune.py`, `merge.sh`, `merge_batch.sh`):
- A worktree whose directory name starts with `lane-` or is `lanesup` is class ACTIVE in `worktree-prune.py` whatever its branch, so `--apply-merged` (run daily by the daily report) never removes it.
- When the merge queue merges a branch that is checked out in such a worktree, it detaches that worktree (`git checkout --detach`) instead of removing it, then deletes the merged branch.
- Lane sessions should still stay detached at `origin/main` and work on `agent/*` branches in their own worktrees; a work branch checked out in a lane worktree was the trigger on 2026-12-23/24 (lane-bot removed twice).
