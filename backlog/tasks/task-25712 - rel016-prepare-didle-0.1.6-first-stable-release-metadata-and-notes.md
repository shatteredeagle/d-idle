---
id: TASK-25712
title: 'rel016: prepare didle 0.1.6 (first stable) release metadata and notes'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-09T02:32:00Z'
updated_date: '2026-12-10T13:37:00Z'
labels:
  - docs
  - chore
dependencies: []
priority: high
ordinal: 25609000
card: "rel016"
no_milestone: "release prep"
branch: agent/rel016
lane: next
verified: U
result: "0.1.6 prepared (release.json seq 7 stable, CHANGELOG, docs/releases/0.1.6.md with cut steps); didle-release-meta dry-run gives prerelease=false; workflow reads overlay for all three OS. Nothing tagged or published; not verified live."
evidence: "closed by cardclose 2026-12-10 from docs/research/proposed-cards-triage-2026-12-10.md: every acceptance box ticked or cited merge hash is an ancestor of origin/main (git merge-base --is-ancestor)"
owns:
  - "release/release.json"
  - "CHANGELOG.md"
  - "docs/releases/0.1.6.md"
  - "docs/releases/0.1.6-draft.md"
  - "tools/didle-release-meta_test.sh"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Prepare the first stable release 0.1.6 (user decision D1). Done when the metadata and notes are on main; the coordinator tags.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 release.json 0.1.6 seq 7 stable
- [x] #2 notes and changelog written, nothing tagged
<!-- AC:END -->
