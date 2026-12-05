---
id: TASK-2024
title: 'antidotestack: antidote drink on poison in ordinary Normal combat, and a probe of stacked antidote duration'
status: In Progress
assignee:
  - credit-runner
created_date: '2026-12-05T18:00:00Z'
labels:
  - bot
  - probe
milestone: m-21
dependencies: []
priority: medium
ordinal: 2024000
card: "antidotestack"
branch: agent/bossdrink
lane: later
evidence: docs/research/priorart/kolbot-ecosystem-deep-read-2026-12-05.md
verified: U
owns:
  - "internal/combat/hard.go"
  - "internal/resource/hell.go"
  - "docs/probes/drink-thresholds-2026-12-05.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Andariel is the poison boss and the clips lost 40 to 100 life to poison before the pull; ordinary combat drinks no antidote in Normal (hard.go:84-87) and SoloPlay drinks a dozen at once before her (core/Town.js:1295-1306). Done when: the Normal reactive drink exists behind a test and the stacking probe states yes or no.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 probe on a throwaway hero: three antidotes in a row, read the state timer and poison resist twice, record the ledger line
- [ ] #2 mem.Fake poisoned Normal hero drinks once per duration; the Hell test is unchanged
<!-- AC:END -->
