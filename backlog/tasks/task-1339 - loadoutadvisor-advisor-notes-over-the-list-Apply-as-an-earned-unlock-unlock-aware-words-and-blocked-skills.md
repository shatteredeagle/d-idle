---
id: TASK-1339
title: >-
  loadoutadvisor: advisor notes over the list, Apply as an earned unlock,
  unlock-aware words and blocked skills
status: Done
assignee:
  - credit-runner
created_date: '2026-11-30T03:26:00Z'
updated_date: '2026-11-30T04:26:00Z'
labels:
  - watch
  - feature
milestone: m-6
dependencies: []
priority: medium
ordinal: 634000
card: "loadoutadvisor"
branch: agent/loadoutui
lane: next
ship: on
evidence: go test ./internal/loadout -run TestAdvise; stub-DOM test TestLoadoutPanelsJS (apply locked and unlocked)
wireframe: https://claude.ai/artifact/BECvToDMweHEnQjWoyGFuW
result: "Built and tested offline (Paladin and Sorceress), not live. loadout.Advise with rules blocked, redundant, unreachable, melee_first, all_mana (texts in data/loadout/advisor.json, no numbers). Setting off by default per account, dismissals per hero, Apply is the earned unlock loadout_apply (trigger: seen loadout_saves_3, the third own-list save) and only edits the draft; locked Apply greyed with Not yet earned. Words list shows hidden words as Not yet earned with the how sentence, Learn for revealed ones; blocked skills greyed in tray and add picker (Sorceress Lightning and Chain Lightning). Proof: go test ./internal/loadout -run TestAdvise, ./cmd/d2bot -run TestLoadoutAdvisor, ./internal/loadoutwords, ./internal/watch -run TestLoadout; click flows panels, panelsapply, panelssorc PASS."
owns:
  - "internal/watch/loadoutwordsapi_test.go"
  - "internal/loadout/advisor.go"
  - "internal/loadout/advisor_test.go"
  - "data/loadout/advisor.json"
  - "data/unlocks/ladder.json"
  - "internal/loadoutwords/buy.go"
  - "internal/loadoutwords/words_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Wireframe v2 approved 2026-11-29 (user). Done when the boxes hold.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 loadout.Advise: a pure function over the list with data-driven rules (data/loadout/advisor.json): all attacks use mana, melee first with a ranged row below, redundant row, unreachable row, blocked skill; tests on Paladin and Sorceress
- [x] #2 Notes are read-only hints behind the account setting (off by default), dismiss per note persisted per hero; Apply is the earned unlock loadout_apply (trigger: three saves of an own list), locked Apply greyed with 'Not yet earned'
- [x] #3 Words list shows not-yet-earned words with their earned caption and Learn for revealed ones; blocked skills greyed 'not supported yet'; Sorceress shows Lightning and Chain Lightning blocked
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
