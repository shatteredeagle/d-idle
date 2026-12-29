---
id: TASK-123
title: 'updboot: boot shim, automatic rollback and update drills'
status: Verify
assignee:
  - credit-runner
created_date: '2026-11-07T23:28:00Z'
updated_date: '2026-11-10T16:54:00Z'
labels:
  - container
  - drill
  - tester
  - lane-ship
milestone: m-1
dependencies: []
priority: high
ordinal: 116000
card: "updboot"
evidence: "merge 0ed59c31f0 on origin/main changed files under the card owns (git diff --name-only 0ed59c31f0^1 0ed59c31f0); drift.py code D before; board-drift-1229d"
verified: offline
board_note: "merged despite Deferred; status corrected by board-drift-1229d (git check of the merge)"
live_check: "worker host drills: update, bad update rolls back, hash mismatch refused, bad signature refused, offline, image upgrade over newer release; result says verified live or not, writes after start 0"
owns:
  - "cmd/didleboot"
  - "docs/self-update-drill.md"
  - "deploy/d2d-container/Dockerfile.d2d"
  - "deploy/d2d-container/context.sh"
  - "deploy/d2d-container/update_image_test.go"
  - "internal/selfupdate"
  - "tools/release"
exclusive: []
contracts: []
result: "merged, not verified live: open box needs a live or lab run (worker host drills: update, bad update rolls back, hash mismatch refused, bad signature refused, offline, imag); closed by board-drift-1229d after a git check of the merge. Earlier result: Board pass 2026-12-17: moved Done to Verify, merged with the live check still open: worker host drills update, bad update rolls back, hash mismatch refused, bad signature refused, offline, image. Backlog cleanup 2026-12-20 (bclean-verify1): Deferred. Boot shim code and offline tests are merged; the container drills were never run and the product ships as the stand-alone app (ADR 0032)."
lane: "parked"
lane_note: "container drills (update, bad update rolls back, hash mismatch, bad signature, offline, image upgrade) need a built tester image; docs/self-update-drill.md says no image was built; the container is the second packaging (ADR 0032); unfreeze: container packaging is revived"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: L

Tier 2 part 3 of docs/research/self-update-design.md sections 3.8, 3.9, 5.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 cmd/didleboot (static, small) selects the highest compatible release, counts boots, probes bot API and d2d ticks, rolls back on failure or crash loop, handoff exec; tests with fake clock and probes
- [x] #2 entrypoint/Dockerfile follow-up (thin launcher, release carries mode logic) written as a patch for TASK-31 owners
- [ ] #3 worker host drills: update, bad update rolls back, hash mismatch refused, bad signature refused, offline, image upgrade over newer release; result says verified live or not, writes after start 0
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Closed in the 2026-11-10 true-up (docs/research/project-review-2026-11-10.md section 3.1): merged, offline acceptance proven; open live checks moved to docs/live-checks.md (TASK-253).
<!-- SECTION:NOTES:END -->

result: "offline only; AC3 (container drills) NOT run, written as a checklist in docs/self-update-drill.md. cmd/didleboot (select, probation, crash loop, rollback, image.json) tested with a fake clock and probes, real shell launchers, and an end-to-end drill with the real updater. Dockerfile/context.sh changed directly (entrypoint.sh untouched, existing static tests pass; AC2 applied rather than left as a patch). Owns widened to the Dockerfile, context.sh, internal/selfupdate (Gate, Layout.Rollback, manifest kept in releases) and tools/release (ships entrypoint.sh in the bin tarball). Unverified: d2dping clock in realtime mode, tini signal path, real image build. Status sync 2026-11-08 (stays open): AC3 container drills not run. closecards3 Remaining (live): #3 need the live game, a browser or a worker-host run; not verified here."
