---
id: TASK-74614
title: 'earnedfixes: earned Paladin Andariel run on main with stageretreat and gatekitwait, collect per-seed table (lane-lab request)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-16T16:15:00Z'
labels:
  - docs
  - chore
  - lane-lab
milestone: m-14
dependencies: []
priority: high
ordinal: 68865000
card: "earnedfixes"
branch: agent/earnedfixes
verified: U
owns:
  - "docs/probes/earned-andariel-fixes-2026-12-17.md"
exclusive: []
result: "obsolete (part 1 kept): part 1 (12-16 drain) is in docs/probes/earned-andariel-fixes-2026-12-17.md; part 2 was overtaken: stageretreat (74f563c70d) and gatekitwait (09bc8a2eb7) are inside pin 6c033f5d1, on which the Paladin killed Andariel in EARNED runs 6140 and 6141 (docs/probes/earned-andariel-f6140-2026-12-18.md). Whether 'boss decision kind=hold' ever fired stays U and belongs to the Verify cards stageretreat TASK-74603 and gatekitwait TASK-74604. Closed by bclean-todo1 2026-12-20."
evidence: "docs/probes/earned-andariel-fixes-2026-12-17.md; git merge-base --is-ancestor 74f563c70d 6c033f5d1 and 09bc8a2eb7; docs/probes/earned-andariel-f6140-2026-12-18.md"
partial: true
partial_reason: "part 1 (12-16 drain, doc merged); part 2 needs tonight's earned runs (spares 6120-6123, Sorceress 6116-6118)"
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: stageretreat and gatekitwait merged 2026-12-16 as 'merged, not verified live'; a behaviour change is Done only with an earned zero-write run (AGENTS.md). Worker host time: owner-approved window until 09:00 2026-12-17; later runs need his word.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 lane-lab ran Paladin seeds on a tip that contains #3388 and #3389 (spares 6120-6123, plus 6108/6109 of the 12-16 drain), results outside the repo, per-seed table with tip, run_label, writes after start, kills (obsolete: obsolete (part 1 kept): part 1 (12-16 drain) is in docs/probes/earned-andariel-fixes-2026-12-17.md; part 2 was overtaken: stageretreat (74f563c70d) and gatekitwait (09bc8a2eb7) are inside pin 6c033f5d1, on which the Paladin ...)
- [x] #2 the probe doc greps 'boss phase heroLife', 'boss decision kind=hold', 'act gate wall' and says whether each fired; written by a worker the coordinator briefs (obsolete: obsolete (part 1 kept): part 1 (12-16 drain) is in docs/probes/earned-andariel-fixes-2026-12-17.md; part 2 was overtaken: stageretreat (74f563c70d) and gatekitwait (09bc8a2eb7) are inside pin 6c033f5d1, on which the Paladin ...)
<!-- AC:END -->
