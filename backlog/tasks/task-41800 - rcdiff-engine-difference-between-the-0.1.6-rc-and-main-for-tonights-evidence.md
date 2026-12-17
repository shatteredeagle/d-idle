---
id: TASK-41800
title: 'rcdiff: how the engine under tonight''s Andariel recert and soak (main) differs from the 0.1.6 rc'
status: Done
assignee:
  - live-agent
created_date: '2026-12-10T22:00:00Z'
updated_date: '2026-12-10T22:00:00Z'
labels:
  - research
  - docs
  - lane-lab
dependencies: []
priority: medium
ordinal: 4180000
card: "rcdiff"
no_milestone: "evidence write-up for the 0.1.7 stable claim; a one-off diff audit"
branch: agent/rcdiff
lane: next
verified: offline
owns:
  - "docs/probes/rc-vs-main-engine-diff-2026-12-10.md"
exclusive: []
contracts: []
evidence: "git diff 1767faa24..63b1c3c18 over internal/ cmd/ data/ release/ .github/; go run ./cmd/effcfg --app --check and --digest on both trees"
result: "Every changed non-test, non-doc path of main versus the rc (1767faa24) is listed with its card, behaviour change and a verdict for the Andariel kill run and the soaks. Config hash bfaf8094fdc6; shipped-closure digest rc 96788aa88162 vs main 074b695315be (41 paths differ). Docs only, no game, nothing verified live."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Per-file table of what differs between the engine under tonight's recert and the 0.1.6 rc contents, so the evidence claim is exact.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria

<!-- AC:BEGIN -->
- [x] #1 One row per changed non-test, non-doc file with card, change and verdicts
- [x] #2 Config hash and shipped-closure digests stated
- [x] #3 The exact honest claim and the could-affect list stated
<!-- AC:END -->
