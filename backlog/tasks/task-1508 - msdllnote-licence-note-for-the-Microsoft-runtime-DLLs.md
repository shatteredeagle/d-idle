---
id: TASK-1508
title: 'msdllnote: licence note for the Microsoft runtime DLLs'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-02T14:24:00Z'
updated_date: '2026-12-02T14:50:00Z'
labels:
  - docs
  - chore
dependencies: []
priority: medium
ordinal: 702000
card: "msdllnote"
no_milestone: "docs chore"
branch: agent/msdllnote
lane: next
owns:
  - "release/licenses/"
  - "release/licenses/README.txt"
  - "docs/standalone-licences.md"
exclusive: []
contracts: []
result: "Licence note added to release/licenses/README.txt and docs/standalone-licences.md with V/S/U tags; docs only, not verified live; checks: check.sh, leakcheck, contracts, backlog."
evidence: "docs/probes/bundle-drill-0.1.2.md (app-local DLLs load first)"
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Document the basis for bundling the three MS VC runtime DLLs (user decision 2026-12-02). Done when both docs carry the V/U-tagged note.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 README.txt and standalone-licences.md state the basis for bundling msvcp140/vcruntime140/vcruntime140_1 with V/U tags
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
