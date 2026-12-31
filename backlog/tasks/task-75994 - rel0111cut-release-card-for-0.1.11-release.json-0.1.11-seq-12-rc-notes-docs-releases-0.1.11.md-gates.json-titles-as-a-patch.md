---
id: TASK-75994
title: 'rel0111cut: release card for 0.1.11 (release.json 0.1.11 seq 12 rc, notes, docs/releases/0.1.11.md; gates.json titles as a patch)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-27T20:14:00Z'
labels:
  - ops
  - chore
  - lane-ship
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
result: "Done offline, not verified live (no tag, no dry run on GitHub). release.json is 0.1.11 seq 12 rc; notes and docs/releases/0.1.11.md finalised; gates title fixes in docs/process/rel0111-gates-titles.patch (git apply --check clean). config hash 54e671621ef6 equals gates.json, no re-pin. didle-gate-check for didle-v0.1.11: MISSING G2 G3 G4 G5 (soak Linux/Mac, Windows smoke, update drill), PARTIAL G6 G8."
evidence: "tools/didle-release-meta.sh didle-v0.1.11 --dry-run (version=0.1.11 seq=12); tools/didle-gate-check.sh didle-v0.1.11; go run ./cmd/effcfg --app --check"
contracts: []
updated_date: '2026-12-27 21:04'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Dry run 52163160377 failed in build: release.json version differs from the tag. Coordinator relay 2026-12-27. Do not touch the G1 entry or soaked_version.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 release/release.json is version 0.1.11, seq 12, channel rc, prerelease true, notes paragraph rewritten (window ships via the hosted build, Authenticode not applicable); docs/releases/0.1.11.md finalised with preview wording, rc kept as the wire value
- [x] #2 release/gates.json is NOT edited on the branch: the 0.1.9 title fixes (G1 entry and soaked_version untouched) are in docs/process/rel0111-gates-titles.patch, git apply --check clean
- [x] #3 Checklist step 5 checks pass and are pasted: didle-release-meta.sh didle-v0.1.11 --dry-run, didle-gate-check.sh didle-v0.1.11 (MISSING list), the two release tests, tools/preflight-local.sh, go run ./cmd/effcfg --app --check (config hash equals gates.json config_hash, or the mismatch is reported)
<!-- AC:END -->
