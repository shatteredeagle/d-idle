---
id: TASK-45800
title: >-
  g5tool: G5 evidence tool from the owner's pasted update-drill output
status: Done
verified: offline
assignee:
  - live-agent
created_date: '2026-12-10T12:00:00Z'
updated_date: '2026-12-10T12:00:00Z'
labels:
  - docs
  - chore
  - lane-ops
milestone: m-24
dependencies: []
priority: medium
ordinal: 458000
card: "g5tool"
branch: agent/g5tool
owns:
  - "tools/updatedrill-evidence.sh"
  - "tools/updatedrill-evidence_test.sh"
  - "docs/process/update-drill-neo.md"
  - "backlog/tasks/task-45800 - g5tool-g5-evidence-tool-from-the-owners-pasted-update-drill-output.md"
exclusive: []
contracts: []
result: "tools/updatedrill-evidence.sh parses the owner's pasted Neo output into docs/probes/update-drill-real-<date>-<host>.md (MET only when all checks hold, token lines redacted); paste block in docs/process/update-drill-neo.md. Offline self-test only; not run on a real Neo."
evidence: "merged to main, merge commit a2234a693 (board-close sweep 2026-12-17: status from the card and git, no new run)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S. No G5 generator exists for a real client; this builds the parser and the owner's paste block. Tools and docs only, hash-neutral.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Tool writes MET only when every required check matches, else PARTIAL with the list; token lines redacted
- [x] #2 Self-test covers good, missing rollback, shasum mismatch, token line
- [x] #3 Paste block with real paths documented in docs/process/update-drill-neo.md
<!-- AC:END -->
