---
id: TASK-74941
title: 'slecongates: audit of our Act 1 gates and kits vs SoloLeveling, keep/drop'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-17T16:19:00Z'
updated_date: '2026-12-17T16:47:00Z'
labels:
  - docs
  - research
  - lane-bot
dependencies: []
priority: high
ordinal: 68966000
card: "slecongates"
no_milestone: "owner priority 1 SL economy"
branch: agent/slecongates
lane: now
epic: epic-slecon
verified: "offline"
result: "docs/research/slecon-gates-audit.md: 11 of our Act 1 additions judged against SoloLeveling, none HELPFUL on earned evidence; Andariel clvl 18 gate, Blood Raven caster gate, road kit loop, Andariel kit, merc kit-first OVERTUNED; Tools of the Trade tap DROP; tower, Sorceress build, Underground Passage UNPROVEN; Den and Paladin BR KEEP (cheap). Finding: recert rows' build key does not reach the auto-allocator (sorceress_normal30 played). Top-3 next arms in section 5. Docs only, not verified live. | Closed Done offline 2026-12-20 (bclean-verify8): docs/research/finding card: its output is the named doc or probe, nothing runs live (verify-matrix 2026-12-17 class X/D)"
evidence: "read-only greps of 20 earned andyrecert bot logs and results.json (nights 12-12, 12-15, 12-16, 12-17), section 2 table; code and data lines cited V; SL Globals.js:16,219-258 re-read | closing basis: docs/research/finding card: its output is the named doc or probe, nothing runs live; tests/commits as listed above, not re-run in the cleanup"
partial: true
partial_reason: "12-14 baseline and 12-16.run1 logs not in the table; minutes lost per gate not derivable (modes overlap), section 6"
owns:
  - "docs/research/slecon-gates-audit.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner 2026-12-17: scrutinize our additions, keep or drop.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 docs/research/slecon-gates-audit.md has one row per gate with source, evidence class, blocks count, SL behaviour, knob, recommendation, and the top-3 next arms
<!-- AC:END -->
