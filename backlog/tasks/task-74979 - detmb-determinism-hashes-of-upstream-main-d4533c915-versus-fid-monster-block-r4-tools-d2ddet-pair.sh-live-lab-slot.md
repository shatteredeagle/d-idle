---
id: TASK-74979
title: 'detmb: determinism hashes of upstream main d4533c915 versus fid/monster-block-r4 (tools/d2ddet pair.sh, live lab slot)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-17T19:28:00Z'
labels:
  - d2d
  - drill
  - lane-lab
dependencies: []
priority: medium
ordinal: 68980000
card: "detmb"
no_milestone: "decomp standing mode, owner decision 2026-12-17"
branch: agent/detmb-note
lane: next
verify: live
verified: U
result: "obsolete: the live-slot pair.sh comparison was parked (same-binary pairs diverged at tick 15, r4 never compared); the 'nothing else moved' evidence for monster-block r4 came instead from the world-tier scenario runner gate srgate (TASK-74993 Done, GO melee at Normal) and srnext/mbmissile (TASK-74995, TASK-74997, bow GO at Normal), cited by the packs (gatepack TASK-74994). Closed by backlog cleanup 2026-12-20. Not verified live."
evidence: "docs/probes/detmb-monster-block-r4.md"
controls: "free: the live pairs of this card were parked (same-binary pairs diverged at tick 15); the measured gate is on TASK-74993 with its own controls"
partial: true
partial_reason: "closed Done by the 2026-12-20 backlog cleanup on the evidence recorded in result: and evidence:; the unticked acceptance boxes were not individually verified"
owns:
  - "docs/probes/detmb-monster-block-r4.md"
exclusive:
  - "d2d-lab-binary"
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: upstream-pr contract 'Nothing else moved' for monster-block r4 (private remote tip 87b31853b, tree d41281baab37). Done when: the probe doc has the evidence line; commands: build the lab binary twice from the same patch set (on d4533c915 and on r4), then in ~/d2d-lab/det run tools/d2ddet/pair.sh TAGMAIN BOT_MAIN SEED 50000 12m 2 and pair.sh TAGR4 BOT_R4 SEED 50000 12m 2 with D2D_BIN per binary (lab lock /tmp/d2d-lab.lock, slot via d2dslot.sh, D2D_AGENT set), compare journals with go run ./cmd/d2ddet TAGMAIN-A.jnl TAGR4-A.jnl. Cost: four games of the lab slot pool, about 15 minutes each; exclusive resources d2d-lab-binary and an instance. Expected and evidence line: docs/research/pr-monster-block-evidence-pack.md section 14.1. Writes after start: 0 (earned run, no cheats). Nothing is posted.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 four journals (main A/B, r4 A/B) with the same seed and at least 50,000 ticks, cmd/d2ddet verdict lines recorded; hashes equal within a binary (obsolete: the live-slot pair.sh comparison was parked (same-binary pairs diverged at tick 15, r4 never compared); the 'nothing else moved' evidence for monster-block r4 came instead from the world-tier scenario runner gate srgate ...)
- [x] #2 between binaries: equal up to the first tick a claim-changed monster row is struck and the block roll applies; first differing tick, unit and roll named; no other field moved (obsolete: the live-slot pair.sh comparison was parked (same-binary pairs diverged at tick 15, r4 never compared); the 'nothing else moved' evidence for monster-block r4 came instead from the world-tier scenario runner gate srgate ...)
<!-- AC:END -->
