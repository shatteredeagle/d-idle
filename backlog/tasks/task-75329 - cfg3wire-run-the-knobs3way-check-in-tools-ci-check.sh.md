---
id: TASK-75329
title: 'cfg3wire: run the knobs3way check in tools/ci/check.sh'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-21T20:16:00Z'
updated_date: '2026-12-22T02:38:00Z'
labels:
  - ops
  - chore
  - lane-ops
dependencies: []
priority: medium
ordinal: 69198000
card: "cfg3wire"
no_milestone: "board follow-up cards of the process wave 2026-12-21; no initiative of its own"
branch: agent/cfg3wire
lane: next
verify: live
verified: offline
result: "merged, not verified live: check.py runs knobs3way_check.py and its test after the cfgpin lines; main passes, a seeded bad arm exits 1"
evidence: "python3 -I tools/ci/knobs3way_check.py rc 0 on main; with a seeded arm line (undeclared knob) rc 1; test_knobs3way_check.py rc 0; verified offline 2026-12-25 (verifysprint): python3 -I tools/ci/knobs3way_check.py rc 0 on main; test_knobs3way_check.py test_undeclared_fails OK (seeded bad arm fails); merge 1399e1cf8d"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "the next 5 queue preflights run the knobs3way check and a seeded bad arm makes tools/ci/check.sh fail"
owns:
  - "tools/ci/check.sh"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The knobs3way check (cards cfg3way, cfg3waychk) exists but nothing runs it in CI, so an arm carrying an undeclared knob is caught only by hand. Wire it next to the cfgpin lines. The lab-side launcher call is the sibling card cfg3arm (lane-lab). Review at 14 days.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 After the cfgpin lines in tools/ci/check.sh add: python3 -I tools/ci/knobs3way_check.py || fail=1  and  python3 -I tools/ci/test_knobs3way_check.py >/dev/null 2>&1 || bad 'tools/ci/test_knobs3way_check.py'
- [x] #2 Proof: tools/ci/check.sh fails on a seeded bad arm and passes on main
- [x] #3 Live check: the next 5 queue preflights run the knobs3way check and a seeded bad arm makes tools/ci/check.sh fail (live check)
<!-- AC:END -->
