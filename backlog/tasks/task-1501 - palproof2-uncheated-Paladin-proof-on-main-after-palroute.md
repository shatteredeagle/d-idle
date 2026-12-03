---
id: TASK-1501
title: 'palproof2: uncheated Paladin proof on main after palroute'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-02T12:37:00Z'
updated_date: '2026-12-02T19:19:00Z'
labels:
  - docs
  - probe
milestone: m-26
dependencies: []
priority: medium
ordinal: 699000
card: "palproof2"
branch: agent/palproof2
lane: next
owns:
  - "docs/probes/"
exclusive: []
contracts: []
result: "Seeds 11/12/13 of loadout.paladin-example-fresh on main e5b051641, uncheated, writes after start 0, 1200 of 1200 virtual minutes each, all RED (Hammer, Concentration, Holy Shield, Charge). Modestly better than the palproof1 baseline (end clvl 19/17/20 vs 18/17/19, 0 deaths vs 2, clvl 17 earlier) but flips unmet: 4/5/6 share 46.5/33.6/50.4 percent (need 20), clvl 19 at minute 938 on seed 13 (need 800). Not solid: 0 of 3 green. Run on the lab d2d slot, no game instance; verified by result JSON and bot logs (V)."
evidence: "docs/probes/paladin-uncheated-proof2-2026-12-02.md"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Seeds 11, 12, 13 run uncheated zero-write
- [x] #2 Probe doc compares with baseline and gives verdict
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Tests run and named in result: (the exact commands)
- [x] #2 Checks clean: backlog check.py, contracts check, leakcheck, ownscheck (tools/ci/check.sh)
- [x] #3 Docs of the area updated (or: no doc change needed, say why)
- [x] #4 result: line filled
- [x] #5 evidence: line names the log line, scenario or drill
- [x] #6 Live-check status stated: verified live (how), or verify: live set
<!-- DOD:END -->
