---
id: TASK-1345
title: 'loadoutamounts: choosing a word''s amount in words is its own earned unlock'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-30T04:20:00Z'
updated_date: '2026-11-30T04:49:00Z'
labels:
  - watch
  - feature
milestone: m-6
dependencies: []
priority: medium
ordinal: 638000
card: "loadoutamounts"
branch: agent/loadoutlanes
lane: next
ship: on
evidence: go test ./cmd/d2bot -run TestLoadoutAmountsUnlock; click flows lanes, lanesopen
result: "Built and tested offline (Paladin and Sorceress), not live. Unlock row loadout_amounts (seen loadout_saves_5, the fifth own save); locked by default: select disabled with the earned caption, PUT refuses non-default amounts (word_amount_locked); advisor view gains amounts and amountsTeaser (additive)."
wireframe: https://claude.ai/artifact/BECvToDMweHEnQjWoyGFuW
owns:
  - "data/unlocks/"
  - "internal/loadoutwords/"
  - "cmd/d2bot/loadoutpanelswire.go"
  - "cmd/d2bot/loadoutpanelswire_test.go"
  - "internal/watch/loadoutpanels.go"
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
- [x] #1 Amount words in data/loadout/words.json (a quarter, half, three quarters; a few, several, many), never numbers
- [x] #2 Unlock row loadout_amounts (fifth own save), locked by default; PUT refuses a non-default amount with word_amount_locked; amounts field on the advisor view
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
