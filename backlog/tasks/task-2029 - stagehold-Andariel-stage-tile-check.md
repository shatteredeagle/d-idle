---
id: TASK-2029
title: 'stagehold: check our Andariel stage tile against the Rush script tile and the 3 second hold'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-05T18:00:00Z'
labels:
  - bot
  - probe
  - lane-lab
milestone: m-21
dependencies: []
priority: medium
ordinal: 2029000
card: "stagehold"
branch: agent/stagehold
evidence: "git show 2f2ebddc09; docs/research/andariel-staging-2026-12-05.md"
verified: U
partial: true
partial_reason: "closed Done by the 2026-12-20 backlog cleanup on the evidence recorded in result: and evidence:; the unticked acceptance boxes were not individually verified"
owns:
  - "docs/probes/stagehold-2026-12.md"
exclusive: []
contracts: []
result: "obsolete: the pre-pull hold at the stage point was built default-on by andystage (2f2ebddc09: boss.pullHold 1, pullHoldMs in internal/boss/encounters.json, docs/research/andariel-staging-2026-12-05.md) and the Paladin kills Andariel in earned runs (docs/probes/earned-andariel-f6140-2026-12-18.md); the tile comparison with the Rush script adds nothing actionable. No lab read was made. Closed by bclean-todo1 2026-12-20."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The Rush script stages at 22582,9612 and holds a radius 40 clear for 3 seconds before the pull (horde tools/RushThread.js:103-121); our stage world tile is read at run time and never recorded. Done when: the report holds our arrival tile, the distance to theirs, and whether the hold adds anything over the rings.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 one lab read of the arrival tile in three Andariel runs, no code (obsolete: the pre-pull hold at the stage point was built default-on by andystage (2f2ebddc09: boss.pullHold 1, pullHoldMs in internal/boss/encounters.json, docs/research/andariel-staging-2026-12-05.md) and the Paladin kills Andariel in ...)
<!-- AC:END -->
