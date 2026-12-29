---
id: TASK-1803
title: 'appfresh: the app refreshes its working copy when the BUILD stamp differs'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-05T12:00:00Z'
updated_date: '2026-12-05T12:00:00Z'
labels:
  - ops
  - chore
  - merged-not-verified
  - lane-ship
dependencies: []
priority: medium
ordinal: 1803000
card: "appfresh"
no_milestone: "follows macrelease line"
branch: agent/appfresh
lane: parked
verified: offline
live_check: "Mac mini, signed app: install the app, then install a build with the same VERSION but a different BUILD stamp over it; success: the working copy is refreshed (bundle.prev appears and the BUILD file equals the new stamp), a second start with the same BUILD does not refresh; run with the next notarization drill (docs/research/mac-installer-2026-12-04.md rule table)"
owns:
  - "cmd/didleapp/install.go"
  - "cmd/didleapp/install_test.go"
  - "tools/macapp.sh"
  - "tools/macapp_test.sh"
  - "release/macos/menubar/main.swift"
  - "docs/research/mac-installer-2026-12-04.md"
  - "backlog/tasks/task-1803 - appfresh-refresh-the-working-copy-on-a-different-BUILD.md"
evidence: "go test ./cmd/didleapp (BUILD stamp cases, busy, floor, no downgrade); tools/macapp_test.sh"
result: "Equal VERSION no longer hides a newer didle: macapp.sh writes BUILD, didleapp refreshes on a differing or missing BUILD (floor, running and higher-version rules intact, data/ kept, old copy kept as bundle.prev); menu bar failure text says to reopen the app. Offline only; a new notarization run is needed (launcher, helper, bundle/BUILD change). Cleanup 2026-12-20: stays Verify; only a Mac app install proves the refresh (go test and macapp_test.sh are green offline)."
exclusive: []
contracts: []
controls: "free: no new tunable, a packaging stamp"
lane_note: "deferred 2026-12-25 (owner approved test-scope plan section 7.4, coordinator relay): Mac mini signed-app check; reopen at the next tagged release checklist"
board_note: "agent/appfresh card merged to origin/main (d3367f219a, files in owns changed) despite status Deferred; closed by board-drift 2026-12-29 from git, not a live check"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: an app with the same VERSION but a newer didle left the old working copy in place on the owner's Mac. Done when: the BUILD stamp decides equal-version refreshes.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Equal VERSION with a different or missing BUILD refreshes; equal BUILD does not; a higher updater version is not downgraded; data kept; running instance waits
- [x] #2 macapp.sh writes BUILD; rule table in the installer doc
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
