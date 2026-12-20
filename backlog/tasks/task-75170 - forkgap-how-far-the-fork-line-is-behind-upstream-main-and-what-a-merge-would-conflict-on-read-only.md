---
id: TASK-75170
title: >-
  forkgap: how far the fork line is behind upstream main and what a merge would
  conflict on (read-only)
status: Done
assignee:
  - live-agent
created_date: '2026-12-20T01:35:00Z'
updated_date: '2026-12-20T16:36:00Z'
labels:
  - docs
  - research
  - lane-lab
milestone: m-8
dependencies: []
priority: medium
ordinal: 69090000
card: "forkgap"
branch: agent/forkgap
lane: next
verified: offline
owns:
  - "docs/research/fork-upstream-gap-2026-12-19.md"
exclusive: []
contracts: []
result: "Closed 2026-12-20 (cleanup TASK-75229): read-only measurement doc on main. Original result: Both lines measured. Deployed line didle/line-20261209: 3,008 behind upstream main d33115827, 172 ours, 5 conflict files (8 hunks; Tyrael build 6 files, 9). Scenario-runner line (sr-r3-levels b7887427d, already contains the deployed line and a merge of main of 2026-12-17): 618 behind, 206 ours, 1 file 1 hunk (debug rooms up next to upstream rivers). Upstream still has no scenario runner, lockstep or devctl option. Recommendation: merge main into the scenario-runner line (2 to 4 h), rerun proof, do not merge the deployed line. Not built, not verified live; read-only on the fork."
evidence: "docs/research/fork-upstream-gap-2026-12-19.md; git rev-list, merge-base, diff --shortstat, git grep, merge-tree --write-tree in the fork checkout; cleanup 2026-12-20: docs/research/fork-upstream-gap-2026-12-19.md present on origin/main (checked 2026-12-20); merge fb3c169d61 (agent/forkgap)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner 2026-12-19: worth knowing how far behind we are; upstream main d33115827 was 3,008 commits past 4fae3e750 (2026-12-19, public GET). Refresh of docs/research/priorart/fork-patch-direction-map.md (2026-12-17: 2,390 behind, 173 ours, 6 files 9 hunks conflict). Read-only; the merge itself is card fkline.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 the numbers: merge base of the deployed line and of the scenario-runner line (sha, date), commits behind upstream main, our non-merge commits and files touched, from git in the private fork checkout (read-only)
- [x] #2 a trial three-way merge of each line with upstream main in a throwaway worktree or with git merge-tree: conflicting files and hunks, and for each conflict which of our patches and which upstream change
- [x] #3 a ranked list: what is cheap (own files, flags), what is risky (shared engine files), the recommended order, and an hours estimate for the merge plus the proof rerun; no commit or push in the fork
<!-- AC:END -->
