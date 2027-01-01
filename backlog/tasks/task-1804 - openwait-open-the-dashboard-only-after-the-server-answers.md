---
id: TASK-1804
title: 'openwait: open the dashboard only after the server answers'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-05T14:35:00Z'
labels:
  - ops
  - bug
  - lane-ship
dependencies: []
priority: medium
ordinal: 757000
card: "openwait"
no_milestone: "bug fix on the macrelease line"
branch: agent/openwait
lane: parked
verify: live
verified: offline
live_check: "Mac mini and a Windows machine, first start of the app; success: the browser opens only after the first HTTP answer of the dashboard (didle log: open after answer, no closed-port page), and the tray Open row is off while starting; Linux timing run already recorded in docs/probes/open-wait-2026-12-05.md"
board_note: "merged despite Deferred; status corrected by board-drift-1229d (git check of the merge)"
owns:
  - "cmd/didlebundle/openwait.go"
  - "cmd/didlebundle/openwait_test.go"
  - "cmd/didlebundle/background.go"
  - "cmd/didlebundle/background_test.go"
  - "cmd/didlebundle/main.go"
  - "cmd/didlebundle/monitor.go"
  - "cmd/didlebundle/orphans_test.go"
  - "cmd/didlebundle/run_test.go"
  - "cmd/didlebundle/tray_model.go"
  - "docs/probes/open-wait-2026-12-05.md"
  - "docs/standalone-bundle.md"
evidence: "merge 6b9dc27213 on origin/main changed files under the card owns (git diff --name-only 6b9dc27213^1 6b9dc27213); drift.py code D before; board-drift-1229d"
result: "merged, not verified live: open box needs a live or lab run (timing checked live on the Mac); closed by board-drift-1229d after a git check of the merge. Earlier result: Every dashboard open path waits (bounded 90 s) for the first HTTP answer: openwait.go used by announce and cmdOpen; tray row off while starting; unit tests with a late server. Verified on Linux with the real binary, NOT on the Mac or Windows. The launcher didle changes, so a new bundle and app build is needed; main.swift is unchanged. Cleanup 2026-12-20: stays Verify; Linux run is V, Mac and Windows are not."
exclusive: []
contracts: []
lane_note: "deferred 2026-12-25 (owner approved test-scope plan section 7.4, coordinator relay): Mac mini hands-on; reopen at the next tagged release checklist"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the owner saw a page that did not load until refreshed. Done when: every open path waits for the first HTTP answer.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 didle open, --open and the tray open the page only after the dashboard answers HTTP (bounded 90 s)
- [x] #2 unit tests with a late server fail before the fix
- [ ] #3 timing checked live on the Mac
<!-- AC:END -->
