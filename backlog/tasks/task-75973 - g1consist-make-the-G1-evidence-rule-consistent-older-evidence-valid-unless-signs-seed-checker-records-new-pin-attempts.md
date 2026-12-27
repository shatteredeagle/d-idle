---
id: TASK-75973
title: >-
  g1consist: make the G1 evidence rule consistent (older evidence valid unless
  signs; seed checker records new-pin attempts)
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-27T16:01:00Z'
updated_date: '2026-12-27T17:06:00Z'
labels:
  - ops
  - chore
  - lane-ship
dependencies: []
priority: medium
ordinal: 69439000
allow-adr: true
card: "g1consist"
no_milestone: "docs and checker, follows owner order"
branch: agent/g1consist
lane: next
verify: live
verified: offline
result: G1 older-pin-evidence rule applied to variable-control, gates note, two docs (banners), seed register and checker; not verified live
live_check: "owner sees the G1 wording consistent in the named docs; seed checker accepts a fresh attempt on a new pin"
started: 2026-12-27
owns:
  - "docs/process/variable-control.md"
  - "release/gates.json"
  - "docs/probes/andariel-gate-readiness-2026-12-10.md"
  - "docs/process/barbarian-0.1.9-card-spec-2026-12-10.md"
  - "data/seeds/heldout.json"
  - "data/seeds/check.py"
  - "data/seeds/test_check.py"
exclusive: []
contracts: []
evidence: python3 -I data/seeds/check.py; python3 -I data/seeds/test_check.py (8 OK); jq gates.json shape
finish_note: the 2026-12-10 dates are the names of the two docs that got the banner
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner popup 2026-12-27 via coordinator brief: YES update all. allow-adr as briefed. GLOSSARY.md:321 NOT edited (grill-session only): proposed text goes in the report.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 docs/process/variable-control.md:22, gates.json note, the two 2026-12-10 docs (dated status banners) match decisions.md line 273 as amended
- [x] #2 data/seeds/heldout.json, check.py, test_check.py: a fresh attempt on fresh seeds on a new pin is recordable, older-pin evidence can be carried forward with an impact note path; both cases tested; otherwise strict
- [ ] #3 Live check: owner sees the G1 wording consistent in the named docs; seed checker accepts a fresh attempt on a new pin (live check)
<!-- AC:END -->
