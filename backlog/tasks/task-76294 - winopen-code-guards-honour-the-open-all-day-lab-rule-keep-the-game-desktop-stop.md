---
id: TASK-76294
title: 'winopen: code guards honour the open-all-day lab rule (keep the game/desktop stop)'
status: Proposed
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
evidence: nightly.sh --exec runs at 12:00 EST in a test; game/desktop stop kept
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
  - "docs/process/pg-ops-pgnightly.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner rule 2027-01-01: lab host open all day, nice 19, hidden, stop only for a game or owner at the desktop. Audit findings C1-5, B1-11, C1-3, M1-1 in ~/.cache/tick/decisions-audit-draft.md. Docs under docs/adr and GLOSSARY are not this card (provedec).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Every code guard that refuses daytime runs or enforces a load/window rule is either changed to the rule (open all day, hidden, nice 19, through any load, stop only for a Steam game or the owner at the desktop) or listed on the card with the reason it must stay
- [ ] #2 nightly.sh --exec no longer exits 75 outside 23:00-07:00 and internal/scenario/nightly.go accepts a different window; tests updated; the game/desktop stop is kept
- [ ] #3 Ops-repo guards (pg-nightly.sh, nightly_race.py, d2dslot) and AGENTS.private.md are listed in the report, not edited; tools/preflight-local.sh clean
<!-- AC:END -->
