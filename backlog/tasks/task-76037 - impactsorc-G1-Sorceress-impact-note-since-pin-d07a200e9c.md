---
id: TASK-76037
title: 'impactsorc: G1 Sorceress impact note since pin d07a200e9c'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-28T01:04:00Z'
labels:
  - docs
  - probe
  - lane-lab
dependencies: []
priority: high
ordinal: 69461000
card: "impactsorc"
no_milestone: "G1 per-class carry-forward evidence"
branch: agent/impactsorc
lane: next
verified: U
serves: evidence
result: 'note written: verdict stays valid (206 non-merge commits, none on combat/town/bot/resource/plandata paths, row hash 0140026caf78 identical at pin and main, 0 default-on value changes); not run on the game; path-level read pending lane-hero/lane-bot (J)'
evidence: 'git log --no-merges d07a200e9c..origin/main; go run ./cmd/effcfg --scenario level.fresh-andariel-sorc-b --class Sorceress at both commits; --app at both'
controls: "free: docs-only impact note from git and effcfg, no run. 1 claim: carry-forward of the 8 of 10 Sorceress reading on pin d07a200e9c. 2 event: n/a. 3 hero: n/a. 4 gear: n/a. 5 seeds: none drawn. 6 code: pin d07a200e9c vs origin/main 779448465b. 7 clock: n/a. 8 judge: effcfg hashes. 9 can fail: the Paladin note shows the same method flagging changes. 10 rule: owner 2026-12-27 carry-forward principle."
owns:
  - "docs/probes/g1-impact-sorceress-2026-12-27.md"
exclusive: []
contracts: []
updated_date: '2026-12-28 01:20'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Coordinator 2026-12-27: Sorceress G1 gate reads PARTIAL for lack of an impact_note. Model on docs/probes/g1-impact-paladin-2026-12-27.md.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Impact note docs/probes/g1-impact-sorceress-2026-12-27.md in the shape of g1-impact-paladin-2026-12-27.md: touched paths since pin d07a200e9c, effcfg diff for the Sorceress row over the full range, verdict stays valid or must be re-run
<!-- AC:END -->
