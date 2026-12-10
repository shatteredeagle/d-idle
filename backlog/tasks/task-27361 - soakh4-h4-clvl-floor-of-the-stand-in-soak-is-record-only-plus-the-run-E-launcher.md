---
id: TASK-27361
title: 'soakh4: h4 clvl floor of the stand-in soak is record-only, plus the run E launcher'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-10T13:59:00Z'
labels:
  - ops
  - chore
milestone: m-23
dependencies: []
priority: medium
ordinal: 27311000
card: "soakh4"
branch: agent/soakh4
lane: next
verified: U
owns:
  - "tools/macsoak.sh"
  - "tools/macsoak_test.sh"
  - "docs/probes/standin-soak-tonight-2026-12-10.md"
exclusive: []
contracts: []
result: "tools/macsoak.sh h4 clvl floor is record-only (warning plus verdict note), the h8 floor stays hard; launch sheet and launcher for run E. Tested offline with tools/macsoak_test.sh; nothing run live."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: two rc builds reached clvl 9 at 4 h and run D aborted. Done when: h4 level is record-only and run E has a launch sheet.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 tools/macsoak.sh: the h4 clvl tripwire records a warning and a verdict note, abort stays for crash, stall, memory, death, disk, h4 area and the h8 floor
- [x] #2 tools/macsoak_test.sh covers the record-only h4 and the hard h8 floor
- [x] #3 docs/probes/standin-soak-tonight-2026-12-10.md has the launch commands for run E
<!-- AC:END -->
