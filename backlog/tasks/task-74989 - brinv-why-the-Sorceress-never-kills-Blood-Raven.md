---
id: TASK-74989
title: 'brinv: why the Sorceress never kills Blood Raven'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-17T21:28:00Z'
updated_date: '2026-12-17T21:41:00Z'
labels:
  - docs
  - research
  - lane-bot
dependencies: []
priority: high
ordinal: 68984000
card: "brinv"
no_milestone: "docs-only investigation for lane-bot"
branch: agent/brinv
lane: next
result: "Research doc written: preset 805 miss is a fallback only; runs end on safety (portal at 50 percent life, belt healing 0 emergency trip, back-off onto the level exit) while she is at 53 to 100 percent; Paladins kill her at clvl 8 and 9; ranked fix list in the doc. Docs only, not verified live. | Closed Done offline 2026-12-20 (bclean-verify8): docs/research/finding card: its output is the named doc or probe, nothing runs live (verify-matrix 2026-12-17 class X/D)"
evidence: "bot.log lines of recert runs 6132, 6133, 6121, 6123 (night 12-17, read only) cited with line numbers in the doc; tools/preflight-local.sh | closing basis: docs/research/finding card: its output is the named doc or probe, nothing runs live; tests/commits as listed above, not re-run in the cleanup"
verified: "offline"
owns:
  - "docs/research/blood-raven-sorc-2026-12-17.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Read-only investigation of recert runs 6132/6133 (Sorceress) vs 6121/6123 (Paladin).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Doc answers the four questions with file:line and V/U tags
- [x] #2 Ranked fix list (data vs code, risk)
<!-- AC:END -->
