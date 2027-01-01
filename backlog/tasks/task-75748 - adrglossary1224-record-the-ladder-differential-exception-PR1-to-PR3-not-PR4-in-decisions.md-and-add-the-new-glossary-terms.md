---
id: TASK-75748
title: >-
  adrglossary1224: record the ladder differential exception (PR1 to PR3, not
  PR4) in decisions.md and add the new glossary terms
status: Done
assignee:
  - credit-runner
created_date: '2026-12-24T18:24:00Z'
updated_date: '2026-12-24T19:05:00Z'
labels:
  - docs
  - chore
  - lane-ops
dependencies: []
priority: medium
ordinal: 69365000
allow-adr: true
card: "adrglossary1224"
no_milestone: "board work, backlog hygiene (owner 2026-12-24)"
branch: agent/adrglossary1224
lane: parked
lane_note: "owner 2026-12-26 (popup): never closable by oracle or arm, left Verify; owner-read: reopen when the owner reads the doc or diff and gives a go"
verify: live
partial: true
live_check: "owner reads the diff before merge"
started: 2026-12-24
owns:
  - "docs/decisions.md"
  - "GLOSSARY.md"
exclusive: []
contracts: []
result: "decisions.md has the 2026-12-24 ladder exception line (PR1 to PR3 covered, PR4 needs a real differential); GLOSSARY.md has the eight terms with V/S/U tags; owner accepted as merged 2026-12-28 (drift triage Q12); diff of 4ab51cc441 read by the board worker and matches the card."
evidence: "git show 4ab51cc441 (docs/decisions.md +1 line, GLOSSARY.md +8 terms); owner decision 2026-12-28, drift triage Q12"
verified: offline
partial_reason: "owner read-and-accept done 2026-12-28 (drift triage Q12); the live-check box is a diff read, no run"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner decisions 2026-12-24: (1) the game.exe differential gate is covered by the ladder exception (two runs, five parallel processes, mutation cases) for PR1, PR2 and PR3; PR4 (headless runner, setup ops embed game rules) needs a real differential. Record as one index line in docs/decisions.md and, if the Current-truth block needs it, a line there. (2) Glossary terms, from the research docs: talk join and object seed (docs/upstream/hirepack-assessment-2026-12-23.md and corpseshrine-assessment-2026-12-23.md), kit self-heal and belt trigger (docs/research/sl-kit-floor-2026-12-24.md), retreat line and door gate (docs/research/sl-andariel-retreat-2026-12-24.md), town hold and broke rule (docs/research/sl-resupply-stall-2026-12-24.md). Keep each entry to two sentences with its V/S/U tag. The owner reads the diff before merge.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 decisions.md has one index line for the ladder exception and its PR3 extension and the PR4 no; GLOSSARY.md has entries for the eight terms with the evidence tags
- [ ] #2 Live check: owner reads the diff before merge (live check)
<!-- AC:END -->
