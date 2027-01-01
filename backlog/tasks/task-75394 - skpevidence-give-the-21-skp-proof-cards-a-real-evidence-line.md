---
id: TASK-75394
title: 'skpevidence: give the 21 skp-* proof cards a real evidence line'
status: Deferred
assignee:
  - credit-runner
created_date: '2026-12-22T17:37:00Z'
updated_date: '2026-12-22T18:57:00Z'
labels:
  - docs
  - chore
  - lane-ops
dependencies: []
priority: low
ordinal: 69231000
card: "skpevidence"
no_milestone: "follow-up of planmerged (TASK-75361) AC2; Fable gap closure tracker TASK-75278"
branch: agent/skpevidence
lane: parked
lane_note: "owner 2026-12-26 (popup): never closable by oracle or arm, left Verify; owner-read: reopen when the owner reads the doc or diff and gives a go"
owns:
  - "backlog/tasks/"
exclusive: []
contracts: []
result: "Offline, not verified live. 10 of 21 skp cards (1291 1292 1295 1298 1300 1302 1303 1304 1308 1309) now carry an evidence: line naming a real Proving Ground run and its docs/probes doc (all CHEATED one-seed mechanics runs except 1292, which is earned 3 of 3; none is a 2-of-3 zero-write GREEN, so the old prefilled GREEN text is gone). 11 cards have no run in git or docs/probes: no evidence found for 1296 1297 1299 1301 1305 1306 1307 1310 1311 1312 1313. Their prefilled ship: on and evidence: lines were removed (not shipped dark, no knob; they are lab proof cards with no code to ship); each still needs its scenario row and zero-write runs."
evidence: "python3 tools/backlog/check.py: 0 findings; sources docs/probes/skill-proof-*-2026-12-01.md, sorceress-proof-2026-11-29.md, paladin-default-proof-2026-11-29.md"
verified: offline
partial: true
partial_reason: "11 skp cards (1296 1297 1299 1301 1305 1306 1307 1310 1311 1312 1313) have no run to cite; they need the lab proof runs themselves (their own acceptance criteria), not an evidence edit"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
planmerged AC2: prefilled skp-* evidence lines read as results. Clearing them fails check.py (ship on needs evidence). Decide per card: real evidence or ship dark; coordinator order: do not relax the rule, do not bulk-ship dark. Found by planmerged on 2026-12-22.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Each skp-* card with ship on has an evidence: line naming a real command, log or run, or the card ships dark; check.py clean
<!-- AC:END -->

## Verify notes

Verify note 2026-12-25 (logreadB): not a log-read card; 11 skp cards still have no run to cite (partial). Left in Verify.
