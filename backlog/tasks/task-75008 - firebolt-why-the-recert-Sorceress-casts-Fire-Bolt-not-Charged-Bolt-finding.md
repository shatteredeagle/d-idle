---
id: TASK-75008
title: 'firebolt: why the recert Sorceress casts Fire Bolt not Charged Bolt (finding)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-18T00:15:00Z'
updated_date: '2026-12-18T01:00:00Z'
labels:
  - docs
  - research
  - lane-bot
dependencies: []
priority: medium
ordinal: 68990000
card: "firebolt"
no_milestone: "finding only"
branch: agent/firebolt
lane: next
verified: "offline"
result: "finding only, not verified live: fire combat profile (Fire Bolt first) vs normal30 allocator (Charged Bolt points); fix 1 is row data | Closed Done offline 2026-12-20 (bclean-verify8): docs/research/finding card: its output is the named doc or probe, nothing runs live (verify-matrix 2026-12-17 class X/D)"
evidence: "logs recert cache day-2026-12-17-X/level.fresh-andariel-sorc-b-recert-6132/-6133 bot.log (python3 -I counts), mpqcat Skills.txt, SoloLeveling clone e938a70, tools/preflight-local.sh | closing basis: docs/research/finding card: its output is the named doc or probe, nothing runs live; tests/commits as listed above, not re-run in the cleanup"
owns:
  - "docs/research/sorc-firebolt-vs-chargedbolt-2026-12-17.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the recert Sorceress put points in Charged Bolt but cast Fire Bolt. Done when: the doc names the cause, the timeline, the SoloLeveling comparison and a ranked fix list.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Doc answers the five questions with file:line and tags
- [x] #2 Ranked fix list with one live check each
<!-- AC:END -->
