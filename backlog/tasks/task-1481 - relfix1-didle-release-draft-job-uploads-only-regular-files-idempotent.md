---
id: TASK-1481
title: 'relfix1: didle-release draft job uploads only regular files, idempotent'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-01T21:38:00Z'
updated_date: '2026-12-01T21:52:00Z'
labels:
  - ops
  - bug
dependencies: []
priority: medium
ordinal: 691000
card: "relfix1"
no_milestone: "stand-alone self-update line"
branch: agent/relfix1
lane: next
owns:
  - ".github/workflows/didle-release.yml"
  - "docs/self-update-didle.md"
exclusive: []
contracts: []
result: "Output dir renamed didle-out; draft job uploads six named files, refills a draft with --clobber, refuses a published release. YAML and bash -n clean; not run on GitHub (U)."
evidence: "run 46749960094 draft log"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: run 46749960094 failed in draft: the repo tracks assets/branding/, which the sign job's checkout put into the artifact dir. Done when: output dir renamed didle-out, draft job names six files and is idempotent.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 draft job uploads the six named top-level files, refills a draft, refuses a published release
- [x] #2 docs carry the lesson and the re-run steps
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
