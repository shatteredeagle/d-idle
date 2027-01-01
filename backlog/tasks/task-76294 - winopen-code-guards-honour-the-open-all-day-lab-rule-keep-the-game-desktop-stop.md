---
id: TASK-76294
title: 'winopen: code guards honour the open-all-day lab rule (keep the game/desktop stop)'
status: Done
assignee:
  - credit-runner
created_date: '2027-01-01T18:46:00Z'
labels:
  - ops
  - chore
  - lane-lab
dependencies: []
priority: medium
ordinal: 69564000
card: "winopen"
serves: "infra"
no_milestone: "owner decision 2027-01-01 via coordinator"
branch: agent/winopen
lane: next
ship: on
evidence: "bash tools/provingground/nightly_test.sh (exec at 12:00 EST), tools/night_test.sh, tools/night-precheck_test.sh, go test -p 1 ./internal/scenario ./cmd/d2scenario"
result: "Changed: nightly.sh clock gate and 07:00 cap-cut removed; nightly.json window 00:00-00:00; nightly.go accepts any window (zone EST only); night.sh and night-precheck.sh load gates now information only; pg-ops-pgnightly.md banner. Kept with reason: 3-job cap and nice 19 (resource rules, not window rules); night.sh drain 00:20 start-by (mirror of andyrecert.sh 08:30 window end and 490 min run, andyrecert.sh is outside this card's owns: follow-up card); precheck owner-game and play-container NO-GO rows (game/desktop stop). Not verified live."
verified: U
owns:
  - "tools/provingground/nightly.sh"
  - "tools/provingground/nightly.json"
  - "tools/provingground/nightly_test.sh"
  - "internal/scenario/nightly.go"
  - "internal/scenario/nightly_test.go"
  - "tools/night.sh"
  - "tools/night_test.sh"
  - "tools/night-precheck.sh"
  - "tools/night-precheck_test.sh"
  - "docs/process/pg-ops-pgnightly.md"
exclusive: []
contracts: []
updated_date: '2027-01-01 19:30'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner rule 2027-01-01: lab host open all day, nice 19, hidden, stop only for a game or owner at the desktop. Audit findings C1-5, B1-11, C1-3, M1-1 in ~/.cache/tick/decisions-audit-draft.md. Docs under docs/adr and GLOSSARY are not this card (provedec).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Every code guard that refuses daytime runs or enforces a load/window rule is either changed to the rule (open all day, hidden, nice 19, through any load, stop only for a Steam game or the owner at the desktop) or listed on the card with the reason it must stay
- [x] #2 nightly.sh --exec no longer exits 75 outside 23:00-07:00 and internal/scenario/nightly.go accepts a different window; tests updated; the game/desktop stop is kept
- [x] #3 Ops-repo guards (pg-nightly.sh, nightly_race.py, d2dslot) and AGENTS.private.md are listed in the report, not edited; tools/preflight-local.sh clean
<!-- AC:END -->
