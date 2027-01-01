---
id: TASK-76031
title: 'g1sorc: G1 Sorceress probe doc (8 of 10 earned, pin d07a200e9c)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-27T23:46:00Z'
labels:
  - docs
  - probe
  - lane-lab
dependencies: []
priority: high
ordinal: 69459000
card: "g1sorc"
branch: agent/g1sorc
no_milestone: "G1 per-class evidence, owner gate"
lane: next
verified: U
result: 'doc written: 8 of 10 kills at pin d07a200e9c (8 GREEN Earned of 9 judged, RED 129355 by invariant potion-not-drunk with the boss killed, 129349 stopped and not judged, writes after start 0); built from run-dir files read on the worker host; no game run; impact note for later commits not written'
evidence: "read results.json, ledger.jsonl, cheats.jsonl and bot logs of the ten arms; ran d2cheat ledger --since-run per arm (0 on all ten); go run ./cmd/leakcheck -mode fail"
controls: "1 claim: G1 Sorceress 8 of 10 earned Andariel kills at pin d07a200e9c (Earned label); 2 event: Andariel killtime line, runner status GREEN; 3 entry: fresh Sorceress, scenario row level.fresh-andariel-sorc-b; 4 gear: free: earned in run, no setup gear; 5 seeds: 129348-129357, fresh, registered (seeds.json), n 10, 129349 stopped and not judged; 6 code: d07a200e9c, engine e882f88b, effcfg ae314ba347fb with knob bot.deathPauseResumeMin=30; 7 clock: cap 4000 vmin, parallel 1, load recorded in results.json; 8 judge: runner verdict from the committed row; 9 can fail: 129355 was RED on invariant potion-not-drunk; 10 rule: 8 of 10, one attempt per class per pin, stop-loss at 3 RED (ARM.txt, written before the first seed). This card is a doc; the run was made by the lab lead"
owns:
  - "docs/probes/g1-sorceress-2026-12-27.md"
exclusive: []
contracts: []
updated_date: '2026-12-28 00:00'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Coordinator 2026-12-27: G1 Sorceress PASS at pin d07a200e9c, effcfg 0140026caf78. Format follows docs/probes/g1-paladin-current-tip-2026-12.md. Data: ~/.cache/andyrecert/exp-g1-sorc-2026-12-27/ (g1-notes.md, level.fresh-andariel-sorc-b-<seed>/ with run.log, out/results.json, out/ledger.jsonl).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Doc docs/probes/g1-sorceress-2026-12-27.md with per-seed table (label, writes after start from d2cheat ledger --since-run, boss_killed, vmin, wall min, effcfg hash), the line 'Result: 8 of 10 kills ...', 129349 stopped and not judged, impact-note verdict for Sorceress
<!-- AC:END -->
