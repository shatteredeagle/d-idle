---
id: TASK-75994
title: 'rel0111cut: release card for 0.1.11 (release.json 0.1.11 seq 12 rc, notes, docs/releases/0.1.11.md; gates.json titles as a patch)'
status: To Do
assignee:
  - credit-runner
created_date: '2026-12-27T20:14:00Z'
labels:
  - ops
  - chore
  - lane-ops
dependencies: []
priority: high
ordinal: 69447000
card: "rel0111cut"
no_milestone: "0.1.11 cut path; checklist Phase 2 step 4"
branch: agent/rel0111cut
lane: next
verified: U
owns:
  - "release/release.json"
  - "docs/releases/0.1.11.md"
  - "docs/process/rel0111-gates-titles.patch"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Dry run 52163160377 failed in build: release.json version differs from the tag. Coordinator relay 2026-12-27. Do not touch the G1 entry or soaked_version.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 release/release.json is version 0.1.11, seq 12, channel rc, prerelease true, notes paragraph rewritten (window ships via the hosted build, Authenticode not applicable); docs/releases/0.1.11.md finalised with preview wording, rc kept as the wire value
- [ ] #2 release/gates.json is NOT edited on the branch: the 0.1.9 title fixes (G1 entry and soaked_version untouched) are in docs/process/rel0111-gates-titles.patch, git apply --check clean
- [ ] #3 Checklist step 5 checks pass and are pasted: didle-release-meta.sh didle-v0.1.11 --dry-run, didle-gate-check.sh didle-v0.1.11 (MISSING list), the two release tests, tools/preflight-local.sh, go run ./cmd/effcfg --app --check (config hash equals gates.json config_hash, or the mismatch is reported)
<!-- AC:END -->
