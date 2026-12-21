---
id: TASK-444
title: >-
  verifyp03p05: independent verifier for upstream candidates P03 (hit-recovery
  modes) and P05 (load gold clamp)
status: Done
assignee:
  - credit-runner
created_date: '2026-11-14T21:28:00Z'
updated_date: '2026-11-27T02:02:00Z'
labels:
  - docs
  - research
  - lane-decomp
milestone: m-18
dependencies: []
priority: medium
ordinal: 259000
card: "verifyp03p05"
branch: agent/board-1220n
owns:
  - "docs/upstream/verifier-p03-p05-2026-11-14.md"
exclusive: []
result: "Verifier pass done (P05 pass with changes, P03 pass with changes, not postable). The emulator differential on the worker host is owned by the decomp lane (lane-decomp); nothing posted; posting needs the owner's go. Owner 2026-12-20."
contracts: []
lane: "later"
live_check: "run the emulator differential on the worker host for P03 and P05 per docs/upstream/verifier-p03-p05-2026-11-14.md, success = 0 differences game side"
lane_note: "needs-triage: are upstream candidates P03 (hit recovery modes) and P05 (load gold clamp) still wanted? Verdict was PASS WITH CHANGES, not postable (clang-tidy 3 errors, restart claim lacks an oracle); the emulator runs of AC5 were blocked on worker-host access"
partial: true
partial_reason: "closed or moved by the coordinator on the owner answers of 2026-12-20 (Verify walk-through); the unticked live boxes were not run"
evidence: "owner answer in chat 2026-12-20 (Verify walk-through)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S

Opus verifier pass before posting; docs only; nothing posted. Consumer: decomp21 (TASK-440) and the S6 post step of docs/upstream/pipeline-2026-11-14.md.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Verdict per item (PASS / PASS WITH CHANGES / FAIL) with required changes
- [x] #2 Builds and d2d tests rerun on the NAS builder for oracle, claim and head commits
- [x] #3 Proven vs unproven split, game.exe side vs our docs
- [x] #4 Required worker-host emulator runs listed with exact commands
- [ ] #5 Emulator runs done on the worker host (live/emulator; blocked today, the worker host off limits)
<!-- AC:END -->
