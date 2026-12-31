---
id: TASK-74975
title: 'sr-p6-split: P6 cut the work into upstream-shaped PRs (plan section 4 P6)'
status: Proposed
assignee:
  - live-agent
created_date: '2026-12-17T17:35:00Z'
labels:
  - d2d
  - research
  - lane-lab
dependencies: []
priority: high
ordinal: 68979000
card: "sr-p6-split"
no_milestone: "owner order 2026-12-17 scenario runner"
branch: agent/sr-p6-split
lane: next
epic: epic-scenariorunner
verified: U
partial: true
partial_reason: "reopened 2026-12-27: owner wants the outline answered 100%; work not started"
result: "card filed 2026-12-17 (owner order scenario runner), work not started; not verified live"
owns:
  - "docs/probes/sr-p6-split.md"
exclusive:
  - "fork-branch:scenario-runner"
  - "d2d-lab-binary"
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
OWNER DECISION 2026-12-27 (popup, relayed): the card is NOT closed. Goal: answer the maintainer's design outline 100%, every line of his text, unless there is a real reason not to (GPL, upstream-conflicting direction, impossible). A declined line needs that reason written down and the owner's sign-off. Source of the gap list: docs/probes/sr-fable-review-2026-12-20.md section 2 (11 rows) plus section 3 (missed items); re-check each row against current main and the fork first, some may be closed since. Gaps named 2026-12-27: C++ tests first (his shape) vs our JSON; key, click and pad input in scenarios; screenshots to a fixed folder; the debug setters moving into setup ops, merc and object ops; event kinds miss, block, state; server-owned seeds per unit and per room; GameSession ownership; the in-process claim; the three unjoined fork branches. Fork code stays private (GPL); this card owns only its record doc and the per-gap cards it files (one per lane, linked with dependencies). Nothing is posted to the maintainer or GitHub without the owner's go.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 docs/probes/sr-p6-split.md has one row per line of his outline: answered (evidence, V/U tag), open (card filed), or declined (real reason, owner sign-off)
- [ ] #2 every open row has a card (lane-labelled, linked), none is left as prose
- [ ] #3 upstream-shaped PR split listed (runner library and world tier; hash and log; scenario reader as a separate offer; build-wait change as a 1.5 item) and what stays ours
- [ ] #4 owner decision recorded on the card; nothing offered upstream without the owner's go
- [ ] #5 record cites only commits on the fork's private remote, sha256 of outputs
<!-- AC:END -->
