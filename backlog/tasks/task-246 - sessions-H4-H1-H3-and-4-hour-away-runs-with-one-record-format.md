---
id: TASK-246
title: 'sessions: H4/H1, H3 and 4-hour away runs with one record format'
status: Deferred
assignee:
  - live-agent
created_date: '2026-11-10T16:55:00Z'
updated_date: '2026-12-10T13:54:00Z'
labels:
  - ops
  - drill
  - lane-lab
milestone: m-4
dependencies: []
priority: high
ordinal: 184000
card: "sessions"
owns:
  - "docs/session-record.md"
exclusive: []
contracts: []
lane: parked
lane_note: "owner 2026-12-26 (popup): never closable by oracle or arm, left Verify; platform: reopen when the soak or away-run slot is scheduled by the platform work (a bundle soak or the owner's 4-hour away run)"
result: "Board pass 2026-12-17: moved Done to Verify, merged with the live check still open: three runs (H4/H1, H3, 4-hour away) share docs/session-record.md; replaces TASK-43, 110 and 134. Backlog cleanup 2026-12-20 (bclean-verify1): stays Verify, the only open item is the live check named in live_check."
live_check: "run one H1 session and one 4-hour away run through the session recorder: success = docs/session-record.md files (four files under sessions/<id>/) written for each run with one record format; follows the live smoke checklist at the end of docs/session-record.md"
controls: "pending: the ten lines of docs/process/variable-control.md are filled by the lab lead when the run is scheduled (zero-write fresh hero, shipping engine pin, registered seed, night window)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S

Why: three overlapping session cards. Done when: one card and one record format cover all runs.
<!-- SECTION:DESCRIPTION:END -->

Retired 2026-12-10 by owner decision: superseded (session set retired).


## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 three runs (H4/H1, H3, 4-hour away) share docs/session-record.md; replaces TASK-43, 110 and 134
<!-- AC:END -->
