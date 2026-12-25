---
id: TASK-75382
title: 'g1paldoc: probe doc table of the 10 earned Paladin Andariel kills (g1pal AC 2)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-22T15:06:00Z'
updated_date: '2026-12-22T18:18:00Z'
labels:
  - docs
  - probe
  - lane-lab
dependencies: []
priority: high
ordinal: 69228000
card: "g1paldoc"
no_milestone: "docs-only table for card g1pal"
branch: agent/g1paldoc
lane: next
verify: live
verified: offline
result: "doc written: 10 of 10 earned Paladin Andariel kills on pin cf5d8010d9 with per-seed table and the hash question explained (scenario-mode row hash vs effcfg --app pin, G1 does not require equal). Read from run dirs on the worker host, not a new live run."
partial: false
live_check: "none: reads run dirs of the worker host, no game"
evidence: "read results.json, ledger.jsonl, effcfg.json and bot logs of arms SXP6120 to SXP6145; go run ./cmd/effcfg --app; verified offline 2026-12-25 (verifysprint): docs/probes/g1-paladin-current-tip-2026-12.md present; merge d307f4dbd2; no game needed"
controls: "n/a: docs-only table, no run"
owns:
  - "docs/probes/g1-paladin-current-tip-2026-12.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 doc has the 10-seed table with V/U tags, tip, hashes
- [x] #2 Live check: none: reads run dirs of the worker host, no game (live check)
<!-- AC:END -->
