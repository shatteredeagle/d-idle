---
id: TASK-25724
title: >-
  summjournal: Summoner chunk ends at the town thanks talk (record 12 journal,
  record 13 bit 0)
status: Done
assignee:
  - credit-runner
created_date: '2026-12-09T05:32:00Z'
updated_date: '2026-12-10T13:37:00Z'
labels:
  - bot
  - bot-fix
  - merged-not-verified
milestone: m-16
dependencies: []
priority: medium
ordinal: 25611000
card: "summjournal"
branch: agent/summjournal
lane: next
verified: U
evidence: "closed by cardclose 2026-12-10 from docs/research/proposed-cards-triage-2026-12-10.md: every acceptance box ticked or cited merge hash is an ancestor of origin/main (git merge-base --is-ancestor)"
owns:
  - "data/questspec/act2.json"
  - "tools/provingground/scenarios/stepexec-act2chunks.json"
  - "internal/bot/stepexec_act2chunks_test.go"
  - "internal/task/act2.go"
  - "internal/talk/tables.go"
exclusive: []
contracts: []
result: "NOT verified live. Offline: go test internal/quest, questspec, talk, task, bot, cmd/d2scenario green (nice 19 via labrun). Journal post is record 12 bit 0 (V fork source ArcaneQuest::journal_credit); new step thanks_atma (Atma, pick thanks) ends the chunk at record 13 bit 0 (V fork source SummonerQuest::said, 0x2002 to 0x2001; U live that Atma's talk triggers the line). Task node: reward step in summonerNodes. Risk U: record 12 bit 0 may already be set on Sanctuary entry, skipping the journal click. LIVE RECHECK for the coordinator: tools/live.sh <agent> d2scenario drill.act2.summoner.stepexec on a hidden instance, Paladin and Sorceress seeds 3,7,11; expect record 12 set 1, record 13 set 1 (0x2001), writes after start 0."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 touch_journal post reads record 12, thanks_atma step ends the chunk at record 13 bit 0
<!-- AC:END -->
