---
id: TASK-75078
title: 'slotclean: remove per-run slot folders after the judge'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-18T16:41:00Z'
updated_date: '2026-12-19T03:59:00Z'
labels:
  - bot
  - chore
  - lane-lab
milestone: m-23
dependencies: []
priority: medium
ordinal: 69026000
card: "slotclean"
branch: agent/slotclean
lane: next
verified: live
result: "Closed 2026-12-20 (cleanup TASK-75229): run slot folders are removed after compress: the same post-merge arms (RN6180, RK6186C, RG6186) have no pg or snaps directory, while the older arms NA6186 and RH6186 still have both (V, directory listing). Original result: merged, not verified live; offline drain test only. andyrecert.sh run_one now removes the run pg-<id> slot folder after compress; new verb slotclean DIR [--go] (dry by default) for old nights. Never run for real in this card. Size at 2026-12-18: 2458 pg-pg-* folders, 20 GB total (du -sc, in-flight runs included; the dry listing says what is removable)."
evidence: "bash tools/provingground/andyrecert_drain_test.sh: 4 new slotclean checks ok (dry default, open stays, fresh stays, --go removes finished run only, evidence stays). Id = pg-+first 12 hex of sha256(row/class/seed), checked against a real 2026-12-12 run log. Open check is a /proc scan, not lsof: real lsof hung on the wedged mounts.; cleanup 2026-12-20: arm dirs RN6180 vs NA6186; merge 1e894614d3 (agent/slotclean)"
owns:
  - "tools/provingground/andyrecert.sh"
  - "tools/provingground/andyrecert_drain_test.sh"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From review E (docs/probes/fable-review-fblab-2026-12-18.md, V): 19 GB of pg-pg-* slot folders are never removed; root disk 97-98%. After the judge line and after compress_run (andyzst, merged) succeeded, remove the run's slot folder (the pg-pg-* directory it created) only when the manifest and results.json exist and nothing in it is open; a dry-run verb for old nights like 'compress DIR' (dry by default, never run it for real in the card); drain test with fake folders; never touch a run in flight. Evidence and ledgers stay.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 slot folder removed after judge and compress, dry verb for old nights, drain test
<!-- AC:END -->
