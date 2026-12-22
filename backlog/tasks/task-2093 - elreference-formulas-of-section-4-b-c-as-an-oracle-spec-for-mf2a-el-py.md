---
id: TASK-2093
title: 'elreference: formulas of section 4 b, c as an oracle spec for `mf2a_el.py`'
status: To Do
assignee:
  - credit-runner
created_date: '2026-12-05T18:30:00Z'
updated_date: '2026-12-05T18:30:00Z'
labels:
  - docs
  - research
  - lane-decomp
dependencies: []
priority: medium
ordinal: 2093000
no_milestone: "research side card"
card: "elreference"
owns:
  - "docs/research/priorart/el-rows-reference.md"
exclusive: []
branch: agent/elreference
verified: U
partial: true
partial_reason: "AC2 (review by the emulator owner) is a later human review"
result: "Oracle spec written: docs/research/priorart/el-rows-reference.md (F1 to F8, worked examples, source file:line, differences X1 to X8 against mh_rows.py and monster_hit.py). mf2a_el.py does not exist yet, so the comparison is against the plan and the existing helpers. Read-only evidence (V read), nothing run; verified: U."
evidence: "read of D2MOO MonsterMode.cpp, SUnitDmg.cpp, MonsterTbls.cpp, d2-recon damage.md and delivery.md; no emulator or game run"
contracts: []
remaining: "AC 2 review by the emulator owner (a human review). (hygsweep 2026-12-22: no unmerged agent branch and not in the merge queue (hygiene in_progress_idle); set In Progress when work restarts.)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Consumer: the fidelity open items card. Why: proposed by docs/research/priorart/engine-knowledge-2026-12-05.md (card priorartengine). Done when: reviewed by the emulator owner.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 formulas of section 4 b, c as an oracle spec for `mf2a_el.py`
- [ ] #2 reviewed by the emulator owner
<!-- AC:END -->
