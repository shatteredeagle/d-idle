---
id: TASK-75415
title: 'darkcand: classify four default-0 knobs without a dark-launch marker'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-22T18:25:00Z'
labels:
  - docs
  - readonly
  - lane-core
dependencies: []
priority: low
ordinal: 69235000
card: "darkcand"
no_milestone: "Fable gap closure 2026-12-22 (owner order: every review recommendation implemented); tracker TASK-75278"
branch: agent/darkcand
lane: next
verify: live
verified: offline
result: "Doc docs/probes/darkcand-2026-12-22.md: none of the four is a dark-launch candidate; repeatSiteEscalate by-design off, recoveryEndOnKit and vaultAll player options, towerNeedsMerc legacy switch (delete proposal). No default changed. Not verified live."
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "none beyond review of the doc by the coordinator"
owns:
  - "docs/probes/darkcand-2026-12-22.md"
exclusive: []
contracts: []
evidence: "git log -S and file reads; tools/preflight-local.sh clean; merge 5c8e6e0e8a of agent/darkcand on origin/main; moved to Verify by groomapply1224 (TASK-75744, 2026-12-24), live check open; verified offline 2026-12-25 (verifysprint): docs/probes/darkcand-2026-12-22.md present; merge 5c8e6e0e8a; process card"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Project review Q2-6 (low): the dark-launch check only sees knobs with the marker. Row PR-low. Doc only; any default or row change is a later card (CFG if it moves a default).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 for bot.repeatSiteEscalate, resource.recoveryEndOnKit, route.towerNeedsMerc and loot.vaultAll: dark launch or player option, with the file and line of the default and its readers (V)
- [x] #2 per knob one proposed action (add the marker and a data/darklaunch row, document as player option, or delete as dead) written as text; no knob default changes
- [x] #3 Live check: none beyond review of the doc by the coordinator (live check)
<!-- AC:END -->
