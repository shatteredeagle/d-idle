---
id: TASK-75456
title: 'verifyrows3: TASK-75254 and 75359 Verify to Done (docs and tooling, not play)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-22T22:04:00Z'
updated_date: "2026-12-24T18:00:00Z"
labels:
  - docs
  - chore
  - lane-ops
dependencies: []
priority: medium
ordinal: 69247000
card: "verifyrows3"
no_milestone: "coordinator 2026-12-22 baseline prep"
branch: agent/verifyrows3b
lane: next
verify: live
verified: "offline"
result: "TASK-75254 (decisions.md line for the lever freeze: docs) and TASK-75359 (setup and bundle wizard error on a missing class: tooling, no bot play change) moved Verify to Done by the TASK-75325 rule; merged, hygiene verify_all_ticked measured 99 on origin/main 080edf79d8; not verified live."
live_check: "hygiene.py verify_all_ticked is at most 99 on main after merge"
owns:
  - "backlog/tasks/"
exclusive: []
contracts: []
evidence: "hygiene.report on origin/main 080edf79d8: verify_all_ticked 99; tools/preflight-local.sh clean on ba3fbb46b4; live check met: hygiene.py --json 2026-12-24: verify_all_ticked 96 (<=99); merge f70392fee0 on origin/main (groomapply1224, TASK-75744)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 TASK-75254 (lanedec-freeze decisions line) and TASK-75359 (silentsorc-ship setup wizard class error) are Done: neither is a play change under the TASK-75325 rule; reasons in result
- [x] #2 Live check: hygiene.py verify_all_ticked is at most 99 on main after merge (live check)
<!-- AC:END -->
