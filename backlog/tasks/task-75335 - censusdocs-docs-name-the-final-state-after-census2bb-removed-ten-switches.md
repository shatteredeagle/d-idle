---
id: TASK-75335
title: 'censusdocs: docs name the final state after census2bb removed ten switches'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-21T22:09:00Z'
labels:
  - docs
  - chore
  - lane-bot
dependencies:
  - TASK-75332
priority: low
ordinal: 69203000
card: "censusdocs"
no_milestone: "census2bb follow-up; coordinator 2026-12-21 22:50"
branch: agent/censusdocs
lane: next
verify: live
verified: offline
partial: true
partial_reason: "docs only: the live box is a grep of the three files that moves to docs/live-checks.md at merge"
result: "docs only: the three files name the final state, grep for the removed knob names returns nothing; not verified live (docs)"
live_check: "lane-lab: none; docs only (grep of the three files for the removed knob names returns nothing)"
owns:
  - "docs/invariants.md"
  - "docs/splits.md"
  - "docs/campaign.md"
exclusive: []
contracts: []
evidence: "grep -nE 'boss\\.pullHold|boss\\.restockVisit|boss\\.mercShare|quests\\.gateOverWall|quests\\.talkVerb|bot\\.fieldPauseWatch|bot\\.corpseResetFirst|bot\\.saveAtSplit|bot\\.invariants|campaign\\.imbueNeedsMerc' docs/invariants.md docs/splits.md docs/campaign.md returns nothing; tools/preflight-local.sh clean; merge 52469fbcf3 of agent/censusdocs on origin/main; moved to Verify by groomapply1224 (TASK-75744, 2026-12-24), live check open; verified offline 2026-12-25 (verifysprint): grep -F of the ten removed knob names over docs/invariants.md docs/splits.md docs/campaign.md returns nothing; merge 52469fbcf3"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Prose in docs/invariants.md, docs/splits.md and docs/campaign.md still names knobs census2bb (TASK-75332, merged) removed: bot.invariants, bot.saveAtSplit, campaign.imbueNeedsMerc (and boss.pullHold, boss.restockVisit, boss.mercShare, quests.gateOverWall, quests.talkVerb, bot.fieldPauseWatch, bot.corpseResetFirst if mentioned). Rewrite those lines so the docs describe the final state (the behaviour is always on, no knob). Docs only, owns exactly the three files.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Live check: lane-lab: none; docs only (grep of the three files for the removed knob names returns nothing) (live check)
<!-- AC:END -->
