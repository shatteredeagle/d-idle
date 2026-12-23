---
id: TASK-75711
title: 'pierceclose: close the pierce pack as refuted, corrected r5pierce expectation'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-23T20:25:00Z'
updated_date: '2026-12-23T20:49:00Z'
labels:
  - docs
  - research
  - lane-decomp
dependencies: []
priority: medium
ordinal: 69345000
card: "pierceclose"
no_milestone: "closes the refuted pierce pack"
branch: agent/pierceclose
lane: next
verified: offline
result: "Docs only: pack bannered refuted, corrected r5pierce expectation written, harness lesson in docs/emu-image.md, lab card TASK-75710 filed; not verified live (no game)"
evidence: "verifier report docs/upstream/verifier-pierce-2026-12-23.md (agent/verifypp 37d8dc1cb2); tools/preflight-local.sh"
owns:
  - "docs/research/pr-pierce-evidence-pack.md"
  - "docs/probes/r5pierce-corrected-expectation.md"
  - "docs/emu-image.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Docs-only closure after the NO-GO verifier report.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 pack carries a status banner: claim refuted, pointer to the verifier report
- [x] #2 corrected r5pierce expectation doc written
- [x] #3 harness lesson added to docs/emu-image.md
- [x] #4 harness-fix card filed for lab (pierceharness)
<!-- AC:END -->
