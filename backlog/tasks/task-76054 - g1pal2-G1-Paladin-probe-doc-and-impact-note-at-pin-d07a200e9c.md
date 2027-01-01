---
id: TASK-76054
title: 'g1pal2: G1 Paladin probe doc and impact note at pin d07a200e9c'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-28T03:41:00Z'
labels:
  - docs
  - probe
  - lane-lab
dependencies: []
priority: high
ordinal: 69465000
card: "g1pal2"
serves: "evidence"
no_milestone: "G1 per-class evidence, owner gate"
branch: agent/g1pal2
lane: next
verified: U
result: 'docs written: Paladin 8 of 10 kills at pin d07a200e9c (8 GREEN Earned of 8 judged, 0 RED, 129368 and 129369 stopped and not judged, writes after start 0 on every judged arm by ledger and by d2cheat); impact note: verdict stays valid, Paladin row hash 0f60cad55c76 identical at pin and origin/main, 0 default-on value changes, J on code paths; no game run, not verified live'
evidence: "read results.json, ledger.jsonl, cheats.jsonl, effcfg dumps and bot logs of arms 129370-129377; ran d2cheat ledger --since-run per judged arm (0 on all eight); go run ./cmd/effcfg Paladin row and --app at pin and origin/main in detached worktrees (removed)"
controls: "1 claim: G1 Paladin 8 of 10 earned Andariel kills at pin d07a200e9c; 2 event: Andariel killtime line, runner status GREEN; 3 entry: fresh Paladin, row level.fresh-andariel-b-recert; 4 gear: free, earned in run; 5 seeds: 129368-129377 fresh, 129368 and 129369 stopped and not judged, n 10; 6 code: d07a200e9c, engine e882f88b, row hash 0f60cad55c76, arm hash 6e9168a67c57 with knob bot.deathPauseResumeMin=30; 7 clock: cap 4000 vmin, parallel 1; 8 judge: runner verdict from the committed row; 9 can fail: stop-loss 3 RED, none occurred; 10 rule: 8 of 10, one attempt per class per pin (ARM.txt, written before the first seed). This card is a doc; the run was made by the lab lead"
owns:
  - "docs/probes/g1-paladin-2026-12-27.md"
  - "docs/probes/g1-impact-paladin-d07a200e9c-2026-12-27.md"
exclusive: []
contracts: []
updated_date: '2026-12-28 03:48'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Coordinator 2026-12-27: Paladin G1 8 of 10 at d07a200e9c, row hash 0f60cad55c76; supersedes the STALE note at cf5d8010d9. Model on docs/probes/g1-sorceress-2026-12-27.md and g1-impact-sorceress-2026-12-27.md.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 docs/probes/g1-paladin-2026-12-27.md with per-seed table incl. writes after start from d2cheat ledger --since-run, the line 'Result: 8 of 10 kills ...', 129368/129369 named not judged
- [x] #2 docs/probes/g1-impact-paladin-d07a200e9c-2026-12-27.md: touched paths since pin d07a200e9c, effcfg diff of the Paladin row, verdict, ladderkinds/andyquest/playcap30/ladderspend named
<!-- AC:END -->
