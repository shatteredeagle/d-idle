---
id: TASK-75967
title: >-
  rel0111prep: didle 0.1.11 release mechanics, what a cut needs today and the
  owner-go checklist
status: Done
assignee:
  - credit-runner
created_date: '2026-12-27T15:27:00Z'
updated_date: '2026-12-27T16:19:00Z'
labels:
  - docs
  - research
  - lane-ship
dependencies: []
priority: high
ordinal: 69438000
card: "rel0111prep"
no_milestone: "release prep, docs only"
branch: agent/rel0111prep
lane: next
verified: U
owns:
  - "docs/process/cut-0.1.11-checklist.md"
  - "docs/releases/0.1.11.md"
exclusive: []
contracts: []
result: "docs only, nothing published or dispatched: docs/process/cut-0.1.11-checklist.md (CI of main green, no red; builds are GitHub-hosted; labmac-1 runner OFFLINE and DIDLE_UI_PACK false; app-release has no reviewer; pubspec 0.1.8+1 is stale because the UI BUILD stamp reads it, not the tag; G1 earned gate has no 5-of-10 aggregate and needs an owner waiver or a run) and docs/releases/0.1.11.md (DRAFT notes, almost all merged-not-verified-live). Not verified live."
evidence: "gh run list/variable list/api runners/rulesets/environments (read-only), labrun hosts, go run ./cmd/effcfg --app --check (62af564c9e15), tools/didle-gate-check.sh didle-v0.1.10, reading workflows, macsign.sh, mac.sh, connection.dart, card result lines"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Coordinator request 2026-12-27 (owner decision: focus earned Andariel kills + release didle v0.1.11; last tag didle-v0.1.10). Read-only research plus one doc; nothing published, nothing pushed, no tag.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 docs/process/cut-0.1.11-checklist.md: state of main CI, build hosts, notes generation, signing/publish steps with owner points, exact ordered checklist with an owner go point before anything is published
<!-- AC:END -->
