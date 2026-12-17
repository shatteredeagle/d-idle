---
id: TASK-23700
title: 'attnlive: live check of attnfix on a Linux bundle'
status: Verify
assignee:
  - live-agent
created_date: '2026-12-08T20:50:00Z'
updated_date: '2026-12-08T20:50:00Z'
labels:
  - ops
  - chore
  - lane-lab
dependencies: []
priority: medium
ordinal: 735000
card: "attnlive"
no_milestone: "follows attnfix"
branch: agent/attnlive
lane: next
verified: live
owns:
  - "docs/probes/attnfix-live-2026-12-08.md"
evidence: "Linux bundle with attnfix binaries, hidden: healthy run attention 0 level running with an info row; SIGSTOP of d2d gave a stuck warn row, attention 1 with attention_items id/text/hint, level needs-attention; cleared after SIGCONT; didle stop clean"
result: "Verified live on a Linux bundle (hidden, loopback): attention counts only warn/danger rows and attention_items carries id, text and hint. Also answers the Linux smoke questions from code: /api/setup/state is the container wizard, not the bundle; no supported headless way to print the login link."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: attnfix's live criterion was unticked. Done when: the probe doc records the healthy and warn cases on a real bundle.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 healthy install: attention 0, level not needs-attention with only info rows
- [x] #2 provoked warn row: attention_items names it with text and hint, level changes
- [x] #3 setup 404 and login-link questions answered from code in docs/probes/attnfix-live-2026-12-08.md
<!-- AC:END -->
