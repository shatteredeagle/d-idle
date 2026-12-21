---
id: TASK-29400
title: 'g2rejudge: re-judge Linux soak run C with the current harness (2026-12-10)'
status: Done
assignee:
  - live-agent
created_date: '2026-12-10T20:00:00Z'
updated_date: '2026-12-10T20:00:00Z'
labels:
  - docs
  - readonly
  - lane-ops
dependencies: []
priority: medium
ordinal: 29400000
card: "g2rejudge"
branch: agent/g2rejudge
lane: next
no_milestone: "soak evidence record"
verified: offline
owns:
  - "docs/probes/linux-soak-0.1.6-rc-bound-2026-12-10.md"
  - "tools/macsoak.sh"
  - "tools/macsoak_test.sh"
exclusive: []
contracts: []
result: "offline-verified: tools/macsoak_test.sh ok 2026-12-20; the record docs/probes/linux-soak-0.1.6-rc-bound-2026-12-10.md carries GATE G2: MET."
evidence: "tools/macsoak_test.sh ok; docs/probes/linux-soak-0.1.6-rc-bound-2026-12-10.md (GATE G2: MET)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Re-judge run C of the rc bundle with the current harness and update the G2 line honestly.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 verdict-only output on a copy of run-C pasted into the doc
- [x] #2 the G2 line reflects the outcome (kept PARTIAL, reason stated)
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.

Backlog cleanup 2026-12-20 (bclean-verify5): Verify to Done (offline). offline-verified: tools/macsoak_test.sh ok 2026-12-20; the record docs/probes/linux-soak-0.1.6-rc-bound-2026-12-10.md carries GATE G2: MET.
