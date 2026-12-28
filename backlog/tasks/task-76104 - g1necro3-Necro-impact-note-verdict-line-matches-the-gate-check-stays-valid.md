---
id: TASK-76104
title: 'g1necro3: Necro impact note verdict line matches the gate check (stays valid)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-28T20:29:00Z'
labels:
  - docs
  - probe
  - lane-lab
milestone: m-14
dependencies: []
priority: high
ordinal: 69490000
card: "g1necro3"
serves: "evidence"
branch: agent/g1necro3
lane: next
verified: U
controls: 'free: read-only analysis'
result: 'Verdict lines updated to stays valid (docs only). tools/didle-gate-check.sh didle-v0.1.11 shows Necromancer PARTIAL, not MET; criterion #1 left unticked.'
evidence: 'tools/didle-gate-check.sh didle-v0.1.11 | grep -i necro -> G1 Necromancer PARTIAL (exit 0)'
owns:
  - "docs/probes/g1-impact-necro-d07a200e9c-2026-12-28.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: keep the Necromancer impact note verdict consistent with the gate check. Done when: the banner and VERDICT line read stays valid and the gate check shows Necromancer MET (currently PARTIAL, so not done).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 banner line reads 'Verdict: stays valid (behaviour-neutral retirement of the default-off knob combat.missileDodge; ...)' and tools/didle-gate-check.sh didle-v0.1.11 shows Necromancer MET
<!-- AC:END -->
