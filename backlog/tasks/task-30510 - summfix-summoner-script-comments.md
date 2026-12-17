---
id: TASK-30510
title: 'summfix: correct the Summoner script comments after decomp60 (B1 to B4), no behaviour change'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-10T16:30:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
dependencies: []
priority: low
card: "summfix"
no_milestone: "follow-up of decomp60"
branch: agent/summfix
lane: next
owns:
  - "internal/boss/act2.go"
  - "backlog/tasks/task-30510 - summfix-summoner-script-comments.md"
exclusive:
contracts: []
result: "Comments only: Summoner life 82/1417/5405 and resists 50/50/75 (V decomp60 Q7) replace the MonStats 129..172; the raised-adds hazard (B2) and the hero floors 24/50/70 (B3) carry an UNVERIFIED/WRONG BASIS comment, values unchanged. effcfg --app --check unchanged before and after; go test ./internal/boss passes. Not verified live. Measured-change candidates: B2 and B3, see the report."
evidence: "merged to main, merge commit 6fb9d04fe (board-close sweep 2026-12-17: status from the card and git, no new run)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S

Why: decomp60 found four wrong or missing claims in the Summoner script (B1 life figure, B2 hazard, B3 floors, B4 resists). Zero behaviour change: comments only. Done when: effcfg config hash unchanged and boss tests pass.

Measured-change candidates (not done here): B2 arm = hero with resist r takes Summoner casts (Normal Glacial Spike cold 51 to 61.5, Fire Ball fire 32 to 44, Frost Nova 10 to 14 plus chill; Hell 130 to 144 / 97.5 to 116.5 / 28 to 35.5); measure casts per minute and life lost per fight in the gate, arm = spell-damage hazard replacing RaisedAdds. B3 arm = floors 24/50/70 vs raised floors; measure deaths and retreats per Summoner kill by hero level in the survival gate.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 B1 and B4 corrected in comments (life 82/1417/5405, resists 50/50/75)
- [x] #2 B2 and B3 values unchanged, marked UNVERIFIED/WRONG BASIS
- [x] #3 effcfg --app --check bfaf8094fdc6 and go test ./internal/boss pass
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Tests run and named in result: go test ./internal/boss, effcfg --app --check
- [x] #2 Checks clean: preflight-local
- [x] #3 No doc change needed: comments only
- [x] #4 result: line filled
- [x] #5 evidence: docs/research/decomp60-summoner-skills-2026-12-10.md
- [x] #6 Live-check status stated: not verified live
<!-- DOD:END -->
