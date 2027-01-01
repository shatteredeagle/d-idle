---
id: TASK-76029
title: 'relnotesfix: 0.1.11 notes tell the truth about the gaps (G1 not met, G2-G5 not run, Mac window notarized launch unproven)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-27T22:19:00Z'
labels:
  - ops
  - chore
  - lane-ship
dependencies: []
priority: high
ordinal: 69458000
card: "relnotesfix"
no_milestone: "0.1.11 cut path, owner GO 1 2026-12-27 (tag as rc/preview with gaps stated)"
branch: agent/relnotesfix
lane: next
verified: U
owns:
  - "release/release.json"
  - "docs/releases/0.1.11.md"
result: "notes in release.json and 0.1.11.md state G1 not met and not waived, G2-G5 not run, Mac notarized launch unproven; notes only, not verified live"
evidence: "didle-release-meta dry-run, didle-gate-check, two release tests pass"
exclusive: []
contracts: []
updated_date: '2026-12-27 22:35'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Coordinator relay 2026-12-27 before the tag. Notes only.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 release/release.json notes no longer say the owner has not decided on the waiver: they state G1 (8 of 10 earned Andariel kills per class) is NOT met for this preview (Paladin 10 of 10 from an earlier build, marked stale and to be re-run; Sorceress being re-run; other classes no recorded evidence yet), G2-G5 (soaks, Windows smoke, update drill) not run, the Mac window is the first hosted build and its notarized launch is unproven; same tone and length as before, 'preview' wording, channel rc
- [x] #2 docs/releases/0.1.11.md has the same truth and a plain 'Known gaps' list; didle-release-meta.sh didle-v0.1.11 --dry-run, didle-gate-check.sh didle-v0.1.11, the two release tests and preflight pass; the version, seq 12, channel rc and prerelease true are unchanged
<!-- AC:END -->
