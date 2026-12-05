---
id: TASK-1639
title: >-
  releasepath: release path review, real-launcher update e2e, signing approval
  summary
status: Done
assignee:
  - live-agent
created_date: '2026-12-04T18:38:00Z'
updated_date: '2026-12-05T04:56:00Z'
labels:
  - ops
  - research
dependencies: []
priority: medium
ordinal: 737000
card: "releasepath"
no_milestone: "owner-requested review 2026-12-04"
branch: agent/releasepath
lane: next
verified: V
result: "Review doc docs/research/release-path-review-2026-12-04.md. Real 0.1.4 release verified with the production key and updated on Linux over the real network (copy with VERSION faked to 0.1.3); real-launcher e2e plus 10 refusals pass on Linux and both macOS minis; build summary before the signing gate and tag-still-built-commit check added to the workflow (never run on GitHub). Not proved: any real update between two different builds, anything on Windows, Gatekeeper/notarization."
evidence: "go test -p 1 ./cmd/didlebundle ./internal/didleupdate (TestE2E*, TestDarwinExtract*); cross-built test binaries run on the macOS minis; didle --update on the real didle-v0.1.4 release"
owns:
  - "docs/research/release-path-review-2026-12-04.md"
  - "cmd/didlebundle/e2e_real_test.go"
  - "internal/didleupdate/darwin_extract_test.go"
  - "tools/ci/release-review.sh"
  - ".github/workflows/didle-release.yml"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the owner asked for an end-to-end review of the release path (2026-12-04): the update path had only fixture tests and the signing approval showed no build summary. Done when: the review doc, the local end-to-end runs and the workflow summary are on the branch.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Update path traced per OS with V/S/U evidence
- [x] #2 Local end-to-end with real launchers run on Linux and both macOS minis
- [x] #3 Build summary shown before the signing gate; sign job checks the built commit
- [x] #4 Review doc with ranked risks, owner rc steps and Windows checklist
<!-- AC:END -->
