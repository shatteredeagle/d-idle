---
id: TASK-1110
title: 'led1: dark ledger split, one design file per knob in git, runtime state in the flip tool''s state file'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-28T05:31:00Z'
labels:
  - ops
  - chore
milestone: m-9
dependencies: []
priority: high
ordinal: 533000
card: "led1"
owns:
  - "data/darklaunch/"
  - "data/darklaunch.json"
  - "data/darklaunch-cap.json"
  - "tools/darklaunch/"
  - "tools/flip/"
  - "docs/process/dark-launch.md"
  - "docs/process/autoflip.md"
exclusive: []
contracts: []
merge_hash: "cded674d7"
result: "Offline only, NOT verified live (the watcher still runs the old code until the coordinator restarts it). The ledger is data/darklaunch/<knob>.json (43 design files, git) plus the runtime state file of the flip tool (<D2_FLIP_STATE>/ledger/ledger-state.json, a subdirectory so the window store never lists it); data/darklaunch.json is removed and check.py fails when it returns. flip, close and revert write only the state file; commit_ledger and the watcher ledger branches are gone; close and revert print the one-line git commit for the status word. Golden test: the split of the frozen old ledger merges back to the same content. Not build-specific. Board pass 2026-12-17: moved Done to Verify, merged with the live check still open: Live the watcher is restarted on the new code and the state file is seeded from the main checkout s ledger (co. [bclean-verify2 2026-12-20] Verified live: the ledger split is in git and in use: data/darklaunch/ holds 73 design files, data/darklaunch.json is gone, and the flip tool's runtime state file ledger-state.json exists on the worker host (V ls of the flip state dir, 2026-12-20), which closes box 6 (watcher restarted on the new code, state seeded). Later flips (dlgrad1 on a sandbox) ran on it."
evidence: "data/darklaunch/*.json (73 rows), no data/darklaunch.json, the flip tool state file ledger/ledger-state.json present on the worker host; docs/process/dark-launch.md"
verified: "live"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Reviews 05 and 09 (docs/design/fable-review-2026-11-28): the ledger was one file edited from three places, the cause of merge conflicts and orphan trial rows.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 data/darklaunch/<knob>.json holds the design fields of one knob; a loader merges them; data/darklaunch.json is gone and check.py fails when it comes back
- [x] #2 runtime state (state, trial_*, enabled_at, revert_*, criteria_met, window log) lives in the flip tool's state file outside git; flip, close and revert write only there
- [x] #3 check.py (design only, same result on every machine), report.py, flip.py, autoflip.py, the cap and the new-row rules work on the split ledger; an old one-file ledger still loads
- [x] #4 migrate.py splits a one-file ledger; golden test: the merged view of the split equals the old content including runtime fields
- [x] #5 close and revert print the one-line design commit when the status word in git must change
- [x] #6 Live: the watcher is restarted on the new code and the state file is seeded from the main checkout's ledger (coordinator)
<!-- AC:END -->

remaining: Live: the watcher is restarted on the new code and the state file is seeded from the main checkout's. (To Do 2026-11-29 by tools/backlog/reap_stale.py: partially merged, no unmerged branch commit for 20786 days (limit 3), not in the merge queue; set In Progress when work restarts.)
