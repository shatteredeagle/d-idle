---
id: TASK-75062
title: 'andyzst: compress journals and bot logs after the judge'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-18T14:59:00Z'
updated_date: '2026-12-18T16:02:00Z'
labels:
  - bot
  - chore
  - lane-lab
milestone: m-23
dependencies: []
priority: high
ordinal: 69015000
card: "andyzst"
branch: agent/andyzst
lane: now
verified: live
result: "Closed 2026-12-20 (cleanup TASK-75229): journals and bot logs compress after the judge: arms run on pins containing it (RN6180, RK6186C, RG6186) hold MANIFEST, *.jnl.zst and *.bot.log.zst in night-2026-12-18-L (V, directory listing). Original result: merged, not verified live: run_one compresses *.jnl and *.bot.log after the final RUN.txt line (MANIFEST, zstd -3 -T1, zstd -t before delete); readers read .zst; compress DIR [--go] verb; tested with fake data only"
evidence: "bash tools/provingground/andyrecert_drain_test.sh and rowmetrics_test.sh (fake files); tools/preflight-local.sh; cleanup 2026-12-20: arm dirs RN6180, RK6186C, RG6186 (MANIFEST + .zst); merge da3afd6e60 (agent/andyzst)"
owns:
  - "tools/provingground/andyrecert.sh"
  - "tools/provingground/andyrecert_drain_test.sh"
  - "tools/provingground/rowmetrics.py"
  - "tools/provingground/rowmetrics_test.sh"
  - "tools/provingground/levelfresh.sh"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From docs/probes/fable-review-fblab-2026-12-18.md (review E, branch agent/fblab). Finding 1 (V): .jnl files are 60.5 of 68 GB under the andyrecert cache; Sorceress journals are 1.1-1.5 GB; zstd -3 took a 1.09 GB journal to 93 MB in 2.9 s (11.7x, lossless); root disk at 97-98%. Acceptance: (1) after the rc, VOID, ttl or STALLED line, run_one writes a MANIFEST with sha256 and size of each *.jnl and *.bot.log, compresses them with zstd -3 -T1 at nice 19 and removes the originals only when zstd -t passes; (2) a missing zstd leaves the files plain and prints one WARN; (3) rowmetrics.py and levelfresh.sh report read .zst (through zstd -dc); (4) a 'compress DIR' verb does the same for an old night, dry by default; (5) the drain test covers the manifest and the kept-on-failure path.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 manifest + zstd with verify before delete, readers read .zst, dry-run compress verb, drain test
<!-- AC:END -->
