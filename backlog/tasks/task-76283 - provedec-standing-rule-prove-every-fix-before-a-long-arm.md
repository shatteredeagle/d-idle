---
id: TASK-76283
title: 'provedec: record the 2027-01-01 owner decisions'
status: Done
assignee:
  - credit-runner
created_date: '2027-01-01T17:28:00Z'
labels:
  - docs
  - chore
  - lane-ops
dependencies: []
priority: medium
ordinal: 69559000
card: "provedec"
serves: "infra"
no_milestone: "owner standing rule record"
branch: agent/provedec
lane: next
verified: offline
result: "Docs only, not verified live (nothing to run): the ten 2027-01-01 owner answers recorded in docs/decisions.md with pointers beside the old lines, ADRs 0039/0042/0043/0044 accepted, ADR 0024 amended, ADR README fixed, wording updated in AGENTS.md, run-labels, labels-and-claims, test-heroes, proving-ground, backlog-hygiene, backlog-howto and GLOSSARY. Code follow-ups (setup.go tag split, mergeq hygiene warn-only, runeword pins re-check) are named, not done. Round 2 (decisions audit): pointers, Current truth consolidation, ADR status notes, README, GLOSSARY and AGENTS.md wording, owner answers Q1 to Q24 (Q11, Q15, Q17 in part, Q18, Q21, Q23 recorded as OPEN) and 40 late-recorded decisions; docs only, not verified live."
evidence: "docs/decisions.md section 2027-01-01"
allow-adr: true
owns:
  - "docs/decisions.md"
  - "docs/adr/0024-ladder-runewords-in-didle-mode.md"
  - "docs/adr/0039-free-rogue-auto-claim.md"
  - "docs/adr/0042-softcore-boss-room-reflex.md"
  - "docs/adr/0043-ui-cpu-gate-with-video.md"
  - "docs/adr/0044-lanes-first-revision.md"
  - "docs/adr/README.md"
  - "docs/adr/*.md"
  - "GLOSSARY.md"
  - "AGENTS.md"
  - "docs/process/run-labels.md"
  - "docs/process/labels-and-claims.md"
  - "docs/process/test-heroes.md"
  - "docs/process/proving-ground.md"
  - "docs/process/backlog-hygiene.md"
  - "docs/backlog-howto.md"
exclusive: []
contracts: []
updated_date: '2027-01-01 20:51'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner decision review 2027-01-01: record the ten answers (CHEATED split, lab host rule, per-act freeze, coordinator appends, ADRs 0039/0042/0043/0044 accepted, hygiene warn-only, D:237 retired, G1 Earned only, ladder runewords everywhere, the unrecorded batch including prove-before-long-arms and verify_by). Docs only; code and ops follow-ups are named in the report.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 docs/decisions.md has dated 2027-01-01 owner lines for answers 1 to 10 and 'superseded by' pointers beside the old lines (night window, G1 evidence, D:171/176/199, D:237, freeze)
- [x] #2 ADRs 0039, 0042, 0043, 0044 accepted with their source cited; docs/adr/README.md fixed; ADR 0024 carries an amendment banner
- [x] #3 AGENTS.md A:58 and the freeze lines, run-labels, labels-and-claims, test-heroes, proving-ground, backlog-hygiene and GLOSSARY carry the new wording
- [x] #4 Code and ops follow-ups (setup.go tag split, mergeq hygiene warn-only, runeword pins re-check) are named in the report, not done here
- [x] #5 Decisions audit round 2: S1/S2/S3 findings in decisions.md, ADRs, README, GLOSSARY and AGENTS.md applied; audit answers Q1 to Q24 recorded (open points marked OPEN); earlier unrecorded decisions recorded late
<!-- AC:END -->
