---
id: TASK-1344
title: >-
  loadoutchips: condition-word chips with a picker showing owned, Learn and
  not-yet-earned words
status: Done
assignee:
  - credit-runner
created_date: '2026-11-30T04:19:00Z'
updated_date: '2026-11-30T04:49:00Z'
labels:
  - watch
  - feature
milestone: m-6
dependencies: []
priority: medium
ordinal: 637000
card: "loadoutchips"
branch: agent/loadoutlanes
lane: next
ship: on
evidence: go test ./internal/loadout -run TestAmountWords; click flows lanes
result: "Built and tested offline (Paladin and Sorceress), not live. Chips and the word picker (owned, Learn, not yet earned with caption) in web/loadoutlanes.js; amount words in data/loadout/words.json (n.words); older bot hides what it lacks; blocked skills named per lane."
wireframe: https://claude.ai/artifact/BECvToDMweHEnQjWoyGFuW
owns:
  - "data/loadout/"
  - "internal/loadout/"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Each row shows its words as chips; the picker lists words with state (owned, revealed with Learn, not yet earned with the caption); add and remove work
- [x] #2 Blocked skills refused with 'not supported yet'; an older bot hides what it lacks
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
