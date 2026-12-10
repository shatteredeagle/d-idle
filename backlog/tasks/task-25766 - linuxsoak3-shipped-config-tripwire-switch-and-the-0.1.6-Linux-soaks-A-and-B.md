---
id: TASK-25766
title: 'linuxsoak3: shipped-config tripwire switch and the 0.1.6 Linux soaks A and B'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-09T22:30:00Z'
updated_date: '2026-12-10T13:37:00Z'
labels:
  - ops
  - chore
dependencies: []
priority: medium
ordinal: 25630000
card: "linuxsoak3"
no_milestone: "soak harness follow-up"
branch: agent/linuxsoak3
lane: next
verified: U
result: "macsoak: TRIP_SHIPPED=1 (shipped config: skip gear, merc, Blood Raven and post-cap floors), a playcap line and SOAK_TAP_S stand-in tap per sample, and the Linux ps fix (comm is the bare name: the 12-09 soaks never saw d2d, so criteria 3 and 5 were blind). Tested offline (tools/macsoak_test.sh); soaks A and B of didle-v0.1.6 started on the lab host, verified live to the first samples only, not to the end."
evidence: "closed by cardclose 2026-12-10 from docs/research/proposed-cards-triage-2026-12-10.md: every acceptance box ticked or cited merge hash is an ancestor of origin/main (git merge-base --is-ancestor)"
owns:
  - "tools/macsoak.sh"
  - "tools/macsoak_test.sh"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the 12-09 soaks tested a hero the shipped app cannot drive; soak A runs the shipped config, soak B the DIDLE_DEV stand-in with a sampler tap against the play-time cap. Done when: both soaks are started and healthy and the harness switch is tested.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 TRIP_SHIPPED=1 skips the gear, merc, quest and post-cap progress tripwires in tools/macsoak.sh and keeps the rest (tested in tools/macsoak_test.sh)
- [x] #2 Soaks A (shipped config) and B (DIDLE_DEV stand-in) of the didle-v0.1.6 Linux tarball started and healthy
<!-- AC:END -->
