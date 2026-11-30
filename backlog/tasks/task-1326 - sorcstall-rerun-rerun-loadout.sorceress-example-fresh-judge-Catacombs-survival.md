---
id: TASK-1326
title: 'sorcstall-rerun: rerun loadout.sorceress-example-fresh, judge Catacombs survival'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-29T22:28:00Z'
labels:
  - bot
  - drill
milestone: m-26
dependencies: []
priority: medium
ordinal: 622000
card: "sorcstall-rerun"
branch: agent/sorcrerun
lane: next
ship: on
evidence: "sorcstall rerun: 3 zero-write seeds, writes after start 0, clvl and Catacombs 4 death and XP-rate lines"
owns:
  - "tools/provingground/scenarios/loadout.json"
  - "data/capabilities/proven.json"
  - "docs/probes/"
exclusive:
  - "d2d-lab-binary"
contracts: []
result: "Verified live (worker host, 3 seeds, writes after start 0, rebase-20261130 d2d): the stall is fixed, clvl 16 in 1275 to 1650 virtual min with 223k to 253k xp (about 3.5 times the old 44k per 700 min); no hero reached clvl 17 or 18 and none entered Catacombs 4, so Teleport and Catacombs survival are NOT proven; no promotion row. Deaths 0, 8, 0 (all of seed 12 outside the Catacombs). Follow-up: farm-area choice at clvl 16 and the Cloister deaths. docs/probes/sorceress-proof-2026-11-29.md section 9."
partial: true
partial_reason: "merged on origin/main (e9d1abcbc Merge agent/sorcrerun: Merge branch 'main' into so); open box(es) not proven by the 2026-11-30 card sweep, check live or in a follow-up: #3 (c) promotion rows for Teleport if proven; #1 Tests run and named in result: (the exact commands); #2 Checks clean: backlog check.py, contracts check, leakcheck, ownscheck ; #3 Docs of the area updated (or: no doc change needed, say why); #4 result: line filled; #5 evidence: line names the log line, scenario or drill; #6 Live-check status stated: verified live (how), or verify: live set"
merge_hash: "e9d1abcbc"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: L

Why: TASK-1325 (sorcstall, route-guard mid-route verdict for field hops) is not on main yet, so this card has no --after; add the dependency when it lands. Lab window 23:00 to 07:00 EST, hidden slots.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 (a) 3 seeds on a quiet worker host, writes after start 0 in every run
- [x] #2 (b) report whether the heroes reach clvl 18 (Teleport) and whether the 63-mana cold Sorceress survives Catacombs 4 (deaths per hour, XP rate before 44k per 700 min)
- [ ] #3 (c) promotion rows for Teleport if proven
- [x] #4 (d) if it dies, a follow-up card with the numbers
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 Tests run and named in result: (the exact commands)
- [ ] #2 Checks clean: backlog check.py, contracts check, leakcheck, ownscheck (tools/ci/check.sh)
- [ ] #3 Docs of the area updated (or: no doc change needed, say why)
- [ ] #4 result: line filled
- [ ] #5 evidence: line names the log line, scenario or drill
- [ ] #6 Live-check status stated: verified live (how), or verify: live set
<!-- DOD:END -->
