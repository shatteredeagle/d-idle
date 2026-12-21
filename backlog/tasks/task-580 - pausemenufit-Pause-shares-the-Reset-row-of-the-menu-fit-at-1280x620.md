---
id: TASK-580
title: 'pausemenufit: Pause shares the Reset row of the menu (fit at 1280x620)'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-17T03:05:00Z'
updated_date: '2026-11-27T02:02:00Z'
labels:
  - watch
  - bug
  - lane-api
milestone: m-19
dependencies: []
priority: medium
ordinal: 300000
card: "pausemenufit"
partial: true
partial_reason: "closed Done by the 2026-12-20 backlog cleanup on the evidence recorded in result: and evidence:; the unticked acceptance boxes were not individually verified"
owns:
  - "internal/watch/web/pauseui.js"
  - "internal/watch/web/shell.css"
exclusive: []
contracts: []
result: "Pause moved into the Reset row of the menu; default-pause* fit pages green on Tower (all sizes incl. 1280x620). Full fit result in the merge report. closecards3 Remaining (live): #2 need the live game, a browser or a worker-host run; not verified here. Board pass 2026-12-17: moved Done to Verify, merged with the live check still open: full fit green. Backlog cleanup 2026-12-20 (bclean-verify1): closed Done. Box 2 (full fit green) is the headless fit already reported green in the card result."
verified: offline
evidence: "default-pause* fit pages green on all sizes including 1280x620 (card result 2026-11, builder); full fit box is the same headless fit run, ADR 0031 point 1"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

The Pause item at the top of the menu added a row and covered the last item at 1280x620; it now shares the Reset row.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 default-pause-menu fits at 1280x620 and every size
- [ ] #2 full fit green
<!-- AC:END -->
