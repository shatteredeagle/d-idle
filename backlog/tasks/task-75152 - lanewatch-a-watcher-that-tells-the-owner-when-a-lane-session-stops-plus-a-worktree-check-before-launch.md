---
id: TASK-75152
title: >-
  lanewatch: a watcher that tells the owner when a lane session stops, plus a
  worktree check before launch
status: Deferred
assignee:
  - credit-runner
created_date: '2026-12-19T19:49:00Z'
updated_date: '2026-12-20T05:04:00Z'
labels:
  - ops
  - feature
  - lane-ops
milestone: m-23
dependencies: []
priority: high
ordinal: 69076000
card: "lanewatch"
branch: agent/lanewatch
lane: parked
lane_note: "owner 2026-12-26 (popup): never closable by oracle or arm, left Verify; process: reopen when the observed practice (the next worker cards or queue adds named in live_check) shows the line in the queue log"
verified: U
owns:
  - "tools/lanes/lanewatch.sh"
  - "tools/lanes/lanewatch_test.sh"
exclusive: []
contracts: []
result: "lanewatch.sh written and tested offline against fake status and handoff files; not installed, not run against real lanes (not verified live)"
evidence: "bash tools/lanes/lanewatch_test.sh -> lanewatch_test: ok; cleanup 2026-12-20: kept Verify, offline test against fake status files only; never run against real lanes."
live_check: "Install lanewatch.sh on the lane host and let one lane session stop: the owner is told once, and the worktree check refuses a launch from a dirty worktree."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: lane-ops (stopped 2026-12-19 10:38 EST) and lane-decomp (2026-12-18 09:14 EST) died the same way: claude exited at once on every launch (about every 40 s), the supervisor hit its limit of 3 restarts per hour and wrote STOPPED to the lane handoff file, and nobody was told for hours; the lane worktrees (~/code/d2lod-wt/lane-ops, lane-decomp) no longer exist, so claude had no directory to start in (U: why the worktrees vanished). Today only the coordinator tick reads supervise.sh status.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 tools/lanes/lanewatch.sh reads supervise.sh status and the lane handoff files; for a lane with no running loop or a STOPPED line it writes one line (lane, since when, the reason) to docs/needs-you.md or the owner's notification channel and does not repeat it until the state changes; tested against fake status output
- [x] #2 a user timer (like the existing merge-queue watchdog, every 5 minutes) runs it; the unit is documented in docs/process/lane-supervisor.md by the lanetag follow-up or a note in the card result
- [x] #3 follow-up card text (not code here, supervise.sh is owned by lanetag and laneworker): supervise.sh refuses to launch when the lane worktree does not exist and says 'worktree missing' in the STOPPED line
<!-- AC:END -->

## Result

Channel: `$LANEWATCH_NOTIFY "<line>"` if set, else `tools/needs-you.sh add lane-<lane>-down now ...` (docs/needs-you.md is a symlink into the ops repo, so the shell helper is the safe writer; `NEEDS_YOU_FILE` redirects it). Clears with `needs-you.sh done` when the lane runs again. State: `$LANESUP_STATE_DIR/watch/<lane>.alert` (holds the reason; same reason, no repeat). `--dry-run` prints only. A lane "stopped on request" is not alarming.

Timer units for the owner or lane-ops to install (not installed here), modelled on d2-mergeq-watchdog (`~/.config/systemd/user/`; then `systemctl --user daemon-reload && systemctl --user enable --now d2-lanewatch.timer`):

```
# d2-lanewatch.timer
[Unit]
Description=lane session watcher every 5 minutes

[Timer]
OnBootSec=3min
OnUnitActiveSec=5min
AccuracySec=30s

[Install]
WantedBy=timers.target

# d2-lanewatch.service
[Unit]
Description=lanewatch (tell the owner when a lane session is down)

[Service]
Type=oneshot
Environment=PATH=%h/.local/bin:/usr/local/bin:/usr/bin:/bin
ExecStart=%h/code/d2lod-bot/tools/lanes/lanewatch.sh
TimeoutStartSec=60
Nice=10
```

Follow-up card text (AC3, for lanetag or laneworker, owns tools/lanes/supervise.sh): "supervise.sh start and run refuse to launch when the lane worktree $WT_BASE/lane-<lane> does not exist: no launch, no counter increment, and the STOPPED/handoff line says 'worktree missing: <path>'. Test in supervise_test.sh (the existing 'start nolane' case already exits 1; add the handoff line assertion for a loop that loses its directory mid-run). Why: lane-ops and lane-decomp crash-looped on a missing directory and nobody was told."
