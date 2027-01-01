---
id: TASK-76090
title: 'g1necro2: Necromancer impact note re-run at current main (missiledodge retirement)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-28T20:05:00Z'
labels:
  - docs
  - probe
  - lane-lab
milestone: m-14
dependencies: []
priority: high
ordinal: 69488000
card: "g1necro2"
serves: "evidence"
branch: agent/g1necro2
lane: next
verified: U
result: 'Note re-run at origin/main e4843819f3: Necro row hash moved 2a03d1f7653c to c5ee7b16c7f8 only because the default-0 knob combat.missileDodge left the dump; verdict valid as behaviour-neutral retirement (read-only analysis, not a played run; not verified live).'
evidence: 'go run ./cmd/effcfg --scenario level.fresh-andariel-necro-b --class Necromancer at d07a200e9c and e4843819f3, diff of dumps (2 hunks); git diff d07a200e9c..origin/main on combat/env files'
controls: 'free: read-only analysis'
owns:
  - "docs/probes/g1-impact-necro-d07a200e9c-2026-12-28.md"
exclusive: []
contracts: []
updated_date: '2026-12-28 20:12'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 docs/probes/g1-impact-necro-d07a200e9c-2026-12-28.md re-run at origin/main e4843819f3: effcfg Necro row hash and dump, the combat changes named (missiledodge retirement, default-off knob combat.missileDodge, behaviour-neutral), verdict
<!-- AC:END -->
