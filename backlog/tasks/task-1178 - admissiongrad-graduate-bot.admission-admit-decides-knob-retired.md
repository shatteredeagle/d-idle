---
id: TASK-1178
title: 'admissiongrad: graduate bot.admission, admit decides, knob retired'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-29T00:53:00Z'
updated_date: '2026-11-29T16:51:00Z'
labels:
  - bot
  - chore
  - merged-not-verified
milestone: m-9
dependencies: []
priority: medium
ordinal: 559000
card: "admissiongrad"
lane: next
ship: on
evidence: "TestAdmissionDifferentialExhaustive (internal/bot/admission_differential_test.go): 5.8M cases, 3 builds, 0 acted-on disagreements; the shadow line 'admission shadow' is gone"
owns:
  - "internal/bot/admission.go"
  - "internal/bot/admission_test.go"
  - "internal/bot/admission_old_test.go"
  - "internal/bot/admission_differential_test.go"
  - "internal/bot/sweep2_test.go"
  - "internal/bot/earlyroute.go"
  - "internal/env/tuning.go"
  - "internal/env/tuning_bot.go"
  - "data/darklaunch/bot.admission.json"
  - "docs/knobs.md"
  - "docs/design/admission-p4.md"
  - "docs/probes/admission-differential-2026-11-28.md"
  - "backlog/tasks/task-1176 - admissiondiff-exhaustive-offline-differential-of-the-admission-function-against-the-old-judges.md"
exclusive: []
result: "offline, not verified live: internal/admit decides the entry rows and the quest-walk kit, knob bot.admission deleted (RetiredKnobs), ledger default-on; differential green (5.8M cases, only the intended lean exit line differs, never acted on); the admission shadow log line and agree/differ counters are gone; Barracks, tower, boss floors untouched"
contracts: []
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: card admissiondiff found 0 acted-on disagreements. Done when: bot.admission is default-on and deleted.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 admit decides, knob removed, RetiredKnobs entry
- [x] #2 ledger row default-on, knobs.md regenerated
- [x] #3 differential still green
<!-- AC:END -->
