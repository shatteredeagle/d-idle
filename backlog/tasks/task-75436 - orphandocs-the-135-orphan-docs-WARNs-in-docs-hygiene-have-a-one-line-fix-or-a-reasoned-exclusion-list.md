---
id: TASK-75436
title: >-
  orphandocs: the 135 orphan-docs WARNs in docs hygiene have a one-line fix or a
  reasoned exclusion list
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-22T20:03:00Z'
updated_date: '2026-12-22T20:51:00Z'
labels:
  - ops
  - chore
  - lane-ops
dependencies: []
priority: low
ordinal: 69239000
card: "orphandocs"
no_milestone: "coordinator refill 2026-12-22"
branch: agent/orphandocs
lane: parked
lane_note: "owner 2026-12-26 (popup): never closable by oracle or arm, left Verify; owner-read: reopen when the owner reads the doc or diff and gives a go"
verify: live
verified: offline
result: "merged, not verified live: open box needs a live or lab run (Live check: tools/ci/docs_hygiene.py reports fewer orphan WARNs on main after merge); closed by board-drift-1229d after a git check of the merge. Earlier result: analysis written: INDEX regen cannot fix (check excludes INDEX); no orphan allow mechanism exists, so no rows added; patch proposed. Not verified live."
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "tools/ci/docs_hygiene.py reports fewer orphan WARNs on main after merge"
board_note: "merged despite Deferred; status corrected by board-drift-1229d (git check of the merge)"
owns:
  - "tools/backlog/docs_hygiene_allow.txt"
  - "docs/process/orphan-docs-2026-12-22.md"
exclusive: []
contracts: []
evidence: "merge bbd327a8d0 on origin/main changed files under the card owns (git diff --name-only bbd327a8d0^1 bbd327a8d0); drift.py code D before; board-drift-1229d"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 docs/process/orphan-docs-2026-12-22.md says what the 135 orphans are (by directory, V counts), whether INDEX regeneration or an allow-list line fixes them, and the allow-list rows added only for docs that are meant to be unlinked
- [ ] #2 Live check: tools/ci/docs_hygiene.py reports fewer orphan WARNs on main after merge (live check)
<!-- AC:END -->
