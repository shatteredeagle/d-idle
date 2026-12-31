---
id: TASK-75869
title: 'evalclose: close Verify cards the evaluator PASSed on AF'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-26T04:14:00Z'
labels:
  - docs
  - chore
  - lane-lab
dependencies: []
priority: low
ordinal: 69400000
card: "evalclose"
no_milestone: "board hygiene"
branch: agent/evalclose
lane: next
verified: U
result: "board hygiene only: TASK-75778 closed on the evaluator PASS (night-2026-12-24-AF, Earned, writes 0, pin contains the merge). TASK-75299 waits on the TASK-75300 dependency edit. Other PASS cards stay Verify: their live check names a hand read, an outcome or a line that does not prove the fix. Not verified live by this card; no code"
evidence: "~/.cache/tick/evaluate-AF-full.txt; tools/provingground/asserts/asserts.jsonl; python3 -I tools/backlog/check.py; tools/preflight-local.sh"
controls: "none; board edit only"
owns:
  - "backlog/tasks"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: lane-lab ran the assert evaluator over night-2026-12-24-AF (Earned arms only); owner decision 2026-12-25: a mechanism card closes on the mechanism assert in an Earned arm whose pin contains the merge. Done when: the card whose live check is exactly that assert is Done. TASK-75299 also PASSed (5 of 5 arms, pin ff797a3a55) but closing it makes TASK-75300 (Proposed, depends on it) a dead dependency, so the coordinator closes it together with that edit.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 TASK-75778 closed on evaluator PASS with a verified line
- [x] #2 other PASS cards left in Verify with the reason in the report
<!-- AC:END -->
