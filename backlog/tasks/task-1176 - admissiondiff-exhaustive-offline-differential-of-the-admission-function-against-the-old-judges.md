---
id: TASK-1176
title: >-
  admissiondiff: exhaustive offline differential of the admission function
  against the old judges
status: Done
assignee:
  - credit-runner
created_date: '2026-11-29T00:38:00Z'
updated_date: '2026-11-29T01:09:00Z'
labels:
  - bot
  - probe
milestone: m-9
dependencies: []
priority: medium
ordinal: 558000
card: "admissiondiff"
lane: next
ship: on
evidence: "TestAdmissionDifferentialExhaustive (internal/bot/admission_differential_test.go): 5.8M cases, 3 builds, 0 acted-on disagreements"
owns:
  - "internal/bot/admission_differential_test.go"
  - "docs/probes/admission-differential-2026-11-28.md"
exclusive: []
result: "offline only, not live: 5.8M cases over 3 builds, 0 acted-on disagreements, 1 intended shadow-only class (lean town-exit line); no bug; bot.admission can graduate (docs/probes/admission-differential-2026-11-28.md)"
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: ledger-proof-review 3.13 says bot.admission is provable offline. Done when: the differential passes and the doc lists each class.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 differential test written and green
- [x] #2 doc lists every disagreement class
<!-- AC:END -->
