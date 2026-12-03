---
id: TASK-1441
title: 'bundleargs: bundle d2d default args and didle --check without a hero'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-01T05:05:00Z'
updated_date: '2026-12-01T05:25:00Z'
labels:
  - container
  - bug
milestone: m-12
dependencies: []
priority: medium
ordinal: 673000
card: "bundleargs"
branch: agent/bundleargs
lane: next
owns:
  - "cmd/didlebundle/"
  - "docs/standalone-bundle.md"
exclusive: []
contracts: []
result: "d2d args --item-verbs --vault-verbs (one --d2d-args word, --lockstep in front for lab clock), drift test states the sandbox difference, --check validates the folder only (new test). go test -p 1 ./cmd/didlebundle ./cmd/didlepack ok, GOOS=windows build ok. NOT verified live with the flags."
evidence: "TestEntrypointDriftFlags, TestRunDryRunJSON, TestRun --check without --name"
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: the bot logged "vault is inert" because the bundle passed no verbs flags; `didle --check` exited 64 without --name and --class.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Launcher passes d2d --item-verbs --vault-verbs (no --vault-pay, no --lab-verbs), --lockstep kept; drift test states the sandbox difference
- [x] #2 didle --check needs no --name or --class
- [x] #3 --dry-run --json shows the new args
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Tests run and named in result: (the exact commands)
- [x] #2 Checks clean: backlog check.py, contracts check, leakcheck, ownscheck (tools/ci/check.sh)
- [x] #3 Docs of the area updated (or: no doc change needed, say why)
- [x] #4 result: line filled
- [x] #5 evidence: line names the log line, scenario or drill
- [x] #6 Live-check status stated: verified live (how), or verify: live set
<!-- DOD:END -->
