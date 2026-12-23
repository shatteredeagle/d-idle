---
id: TASK-75703
title: 'jnlcap: size cap for the d2dctl command journal of a running arm (lean from the start, auto-lean at a soft cap)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-23T17:03:00Z'
labels:
  - d2d
  - chore
  - lane-core
dependencies: []
priority: high
ordinal: 69307000
card: "jnlcap"
no_milestone: "disk pressure on the worker host, coordinator 2026-12-23"
partial: true
partial_reason: "card only: work not started"
result: "not started: card only"
branch: agent/jnlcap
lane: now
verified: U
owns:
  - "internal/d2dctl/journal.go"
  - "internal/d2dctl/journal_test.go"
  - "docs/d2d-determinism.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: on 2026-12-23 the live arm journals are the main disk writer on the worker host: one journal reached 0.5 to 1.4 GB per arm within hours, about 7 GiB per 10 minutes over the arms together, free space was heading below the 40 GB stop line. The journal header of a live arm reads 'every=250 verbs=...' with no lean mode, so lab arms run FULL. The lean mode (TASK-75363, D2DCTL_JOURNAL_MODE=lean) skips pure reads and keeps every write, so the cheat ledger count (journalWrites) is unaffected. Done when: a running arm's journal stays under the hard cap without changing results.json or the judge.

Proposal for N (the owner decides): soft cap 1 GB (switch to lean mid-file), hard cap 2 GB (writes and checkpoints only). Fallback if the cap is not wanted: raise D2DCTL_JOURNAL_EVERY from 250 to 1000 ticks (checkpoint replies are hashed so this saves little; the reads are the bulk).

Option (owner go 2026-12-23, standing use of the cold store): the journal file itself can live on the cold store: D2DCTL_JOURNAL points at a path under the cold dir (explicit dir, never a Wine prefix or the game dir), so the arm's writes leave the root disk. The arm dir keeps a stub file naming the real path. lane-lab is piloting one arm; the cold disk is slower, so the card checks the arm speed with the journal there before it becomes the default.

Where the arms set the journal env is NOT in this card's paths: the launcher that sets D2DCTL_JOURNAL for arms is outside internal/d2dctl (internal/d2denv/env.go is the bot lane, the arm launch scripts are the lab lane). The coordinator splits those: one line to set D2DCTL_JOURNAL_MODE=lean for lab arms (never for determinism runs, which set D2DCTL_JOURNAL_FULL=1), which alone cuts most of the growth if the cap code is late.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 journal.go has a soft cap D2DCTL_JOURNAL_SOFT_MB (default 1024): when the journal file passes it the writer switches to lean mode mid-file (pure reads skipped, writes and checkpoints kept, same rules as LeanRead) and writes one marker line; a hard cap D2DCTL_JOURNAL_HARD_MB (default 2048) stops recording pure reads and checkpoints replies but still records every mutating command, so the cheat ledger count (journalWrites in cmd/d2scenario) is unchanged; offline tests with a fake writer prove both caps, the marker line, and that CheckComparable refuses to compare a capped journal with a full one
- [ ] #2 results.json and the judge are unchanged: a scenario run with the cap forced low (soft 1 MB) gives the same journalWrites count and the same verdict as the same run uncapped (offline replay test on a recorded journal)
- [ ] #3 docs/d2d-determinism.md documents the caps, the marker, the fallback D2DCTL_JOURNAL_EVERY larger (a checkpoint every 1000 ticks) and that determinism runs set D2DCTL_JOURNAL_FULL=1 and are never capped
<!-- AC:END -->
