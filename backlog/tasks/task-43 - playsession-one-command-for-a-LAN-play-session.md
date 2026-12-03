---
id: TASK-43
title: 'playsession: one command for a LAN play session'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-06T16:02:00Z'
updated_date: '2026-11-27T20:31:00Z'
labels:
  - ops
  - feature
  - ladder
  - T0
milestone: m-1
dependencies: []
priority: medium
ordinal: 43000
card: "playsession"
owns:
  - "tools/play-session.sh"
  - "tools/play-session-test.sh"
  - "docs/play-session.md"
exclusive: []
contracts: []
lane: next
result: "tools/play-session.sh (start, stop, --dry-run; refuses without the ops checkout; prints watch URL and token file path, never the token), tools/play-session-test.sh (dry-run + refusal, passes), docs/play-session.md with stop, cleanup and a ready-to-run live checklist. NOT verified live (offline only). The test is not yet in tools/ci/scripts.sh (not owned)."
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S

The 'level 1 friend on the LAN' item: bring up a hidden instance and start the bot with -ladder -watch -watch-video so the user can watch and answer from another device. The instance bring-up goes through tools/ops.sh (private stubs).

Done when: tools/play-session.sh: one command; prints the watch URL and token file path (never the token); refuses...; A dry-run mode prints the exact commands; a shell test covers dry-run and the refusal;...; Says verified live or not; any live check is a ready-to-run checklist (acceptance criteria below).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 tools/play-session.sh: one command; prints the watch URL and token file path (never the token); refuses without the ops checkout with a one-line message
- [x] #2 A dry-run mode prints the exact commands; a shell test covers dry-run and the refusal; docs/play-session.md has stop and cleanup
- [x] #3 Says verified live or not; any live check is a ready-to-run checklist
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Closed as superseded in the 2026-11-10 true-up: folded into the sessions card (see TASK-246).

Driftfix 2026-11-11: reopened; Done had open offline boxes that no live-check row covers and the card result does not show them built.
<!-- SECTION:NOTES:END -->
