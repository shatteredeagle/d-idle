---
id: TASK-75247
title: 'panel2: fixed-age pre-boss panel in one command'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-21T01:39:00Z'
updated_date: '2026-12-21T15:11:00Z'
labels:
  - ops
  - feature
  - lane-lab
dependencies: []
priority: medium
ordinal: 69138000
card: "panel2"
no_milestone: "architecture review R3 plan, day-1 card (owner approved 2026-12-20)"
branch: agent/lab-cards-2026-12-22c
lane: next
verified: U
result: "merged, not verified live: `python3 -I tools/provingground/rowmetrics.py --panel DIR...` (a run, arm or night folder; .bot.log, .gz or .zst by stream) prints per arm the build cast (top 3 by engage attack lines), window age 300..600 and cumulative age to 300: life lost per kill, healing, mana and scroll buys per vh, deaths and deaths by area, clvl, purse, yields, refused portal casts; pause register, first Andariel attempt (age, clvl, maxLife, gold, lowest boss life), kitgate trips and rate, mode-no-exit and refused-per-vh gate flags. Not computed: leavefall and manatripgate gates (need the previous group or a per-trip scroll balance), per-attempt purse at hour 10 is the gold of the last minute row. Cross-checked on one real arm against pre.py: kills, life lost per kill, potion and scroll counts, deaths, clvl identical lane-lab group read 2026-12-22 on the old-pin lightning arms (row level.fresh-andariel-sorc-b-recert, pin acbdbb7324, seeds 6113 6114 6116, ages 2175/2043/2194, no pauses; raw panel and counters in the lab group read file): rowmetrics --panel ran on the three arms (window h5-10 hp/kill 2.73/2.33/2.32, hp/vh 40.4/49.4/35.2; first hp drink at life 73 percent in all three; boss runs per arm table, pause column present, deaths by area table). The panel output is cited here as the group read; no box ticked by lane-lab."
live_check: "lane-lab reads one real arm folder with the command and its numbers match the hand read"
evidence: "python3 -I tools/provingground/rowmetrics_test.py (5 tests, synthetic logs, plain and zstd); bash tools/provingground/rowmetrics_test.sh (old mode unchanged); one real arm compared with the R3 pre.py snapshot logic by hand; tools/preflight-local.sh"
owns:
  - "tools/provingground/rowmetrics.py"
  - "tools/provingground/rowmetrics_test.py"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
R3 section 5.1 card 8 and section 6.1, Sonnet, size M. The lab lead has no workers and writes no code: worker briefed by the coordinator. Owner approved the NOW set 2026-12-20. result: planned, not done.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 One command over a run or night folder prints, per arm: the build actually cast (top 3 skills by count); for the window game hour 5 to 10 and cumulative to hour 5: life lost per kill, healing and mana potions bought per vh, scrolls per vh, deaths, clvl at hour 5 and 10, purse at hour 10; per Andariel attempt: clvl, gold, lowest boss life. Reads .zst by stream
- [x] #2 Reproduces the pre.py snapshot logic (window and cumulative cut, counters, shop classes) on synthetic fixtures and on one real arm, exactly
- [ ] #3 LIVE: lane-lab reads one real arm folder with the command and its numbers match the hand read (and the named arms fire 3007, GS4, RN6180, Paladin 6140 within 2 percent of pre.json)
<!-- AC:END -->

## Verify notes

Verify note 2026-12-25 (logreadB): left. rowmetrics --panel runs on stored Earned arm SXN26709 (night-2026-12-24-AF) and its boss-run counts match a hand grep, but AC3 names arms 3007, GS4, RN6180 and Paladin 6140 within 2 percent of pre.json: those logs are not stored. Needs: a hand read of kills, hp/kill and potion counts on one stored arm, or the named arms restored.
