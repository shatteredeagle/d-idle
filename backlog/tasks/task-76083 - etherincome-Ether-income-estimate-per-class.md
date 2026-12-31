---
id: TASK-76083
title: 'etherincome: Ether income estimate per class'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-28T18:33:00Z'
labels:
  - bot
  - research
  - lane-bot
dependencies: []
priority: medium
ordinal: 69484000
card: "etherincome"
serves: "evidence"
no_milestone: "one-off pricing input for ladder Ether prices (ladderprices follow-up)"
branch: agent/etherincome
lane: next
verified: U
result: "Replay of the shipped earn rules over 64 existing G1 and Amazon arm logs: first hero Act 1 pool 713 to 2067 Ether per class, later heroes 457 to 960, repeatable trickle 10 per day; the credit path never fired (measured runs switch the wallet off); not verified live"
evidence: "docs/probes/ether-income-estimate-2026-12-28.md; read-only zstdcat scan of the G1 arm bot logs on the worker host"
owns:
  - "docs/probes/ether-income-estimate-2026-12-28.md"
exclusive: []
contracts: []
updated_date: '2026-12-28 18:38'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: Ether prices are placeholders; the owner wants them set as hours-to-afford like the gold prices. Done when: a doc derives Ether income per class from existing lab runs, tagged V or U, with the unknowns and one live check.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 estimate doc written, every number tagged V or U
- [x] #2 unknowns stated, one live check listed
<!-- AC:END -->
