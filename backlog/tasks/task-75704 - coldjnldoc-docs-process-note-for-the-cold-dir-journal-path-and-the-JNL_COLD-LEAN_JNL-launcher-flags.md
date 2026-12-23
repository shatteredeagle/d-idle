---
id: TASK-75704
title: "coldjnldoc: docs/process note for the cold-dir journal path convention and the JNL_COLD / LEAN_JNL launcher flags"
status: Proposed
assignee:
  - live-agent
created_date: '2026-12-23T17:05:00Z'
labels:
  - docs
  - chore
  - lane-lab
dependencies: []
priority: low
ordinal: 69307000
card: "coldjnldoc"
no_milestone: "lab process note from the 2026-12-23 disk incident"
branch: agent/coldjnldoc
lane: next
verified: U
partial: true
partial_reason: "card filed, work not started"
result: "not started: card only"
owns:
  - "docs/process/lab-cold-journals.md"
  - "docs/process/lab-lane.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: on 2026-12-23 the owner allowed the lab to use the cold dir (<cold dir>/, ntfs3, spinning disk) because live arm command journals (.jnl, 0.5-1.4 GB each) filled the NVMe (97% used). Rules: never Wine prefixes or the game dir on the cold dir; never find or grep from /mnt or a mount root (explicit dirs only). Convention in use (lab handoff 2026-12-23): journals of finished or stopped arms live at <cold dir>/andyrecert-journals/<night-dir>/<arm>/<name>.jnl(.zst); the arm dir keeps results.json, ARM.txt, effcfg.json, logs and a JOURNAL_MOVED.txt stub that names the new path. Launcher flags (local launcher sorcexp-launch-*.sh, outside the repo today): JNL_COLD=1 exports D2DCTL_JOURNAL=<cold dir>/andyrecert-journals/<night>/<arm>/<arm>.jnl and writes 'journal on cold dir' into ARM.txt (the runner honours a preset D2DCTL_JOURNAL; only run -journal overrides it, cmd/d2scenario/run.go); LEAN_JNL=1 exports D2DCTL_JOURNAL_MODE=lean (journal skips pure-read verbs, internal/d2dctl/journal.go LeanRequested; D2DCTL_JOURNAL_FULL=1 forces full) and labels ARM.txt. Pilot numbers (lean + the cold dir vs full + NVMe) are in the lab handoff and are added when the pilot arm ends (U until then). Done when: docs/process/lab-cold-journals.md states the convention, the two flags, the pilot result and the never-lists, and is linked from docs/process/lab-lane.md; no host names, IPs or home paths in the text (leakcheck: say 'the worker host' and 'the lab cache').
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 docs/process/lab-cold-journals.md written with the convention, flags, never-lists and the pilot result (U until the pilot ends)
- [ ] #2 linked from docs/process/lab-lane.md; leakcheck clean
<!-- AC:END -->
