---
id: TASK-76192
title: 'scenpre-corpse: scenario pre.corpse (stage a corpse via deathlog record + dropped gear)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-30T14:44:00Z'
labels:
  - bot
  - feature
  - lane-lab
dependencies: []
priority: medium
ordinal: 69533000
card: "scenprecorpse"
serves: "infra"
no_milestone: "scenario runner epic TASK-74968"
branch: agent/scenprecorpse
lane: next
verified: U
partial: false
result: 'merged-not-verified-live: pre.corpse writes one unretrieved death record (value >= 1000, up to 100 min old) into <instance>/deaths.json before the bot starts; run is CHEATED (mechanics only; the game holds no body, so it answers does-the-save-point-defer, not does-the-bot-fetch). pre.senses is now seeded by prepHero (profile human). Not run against a live bot.'
evidence: 'go test -p 1 ./internal/scenario ./cmd/d2scenario (TestCorpseSeed*, TestPreCorpse*); cmd test decodes the file into bot.DeathRecord'
owns:
  - "internal/scenario/"
  - "cmd/d2scenario/"
  - "tools/provingground/golden/setup-played.tsv"
exclusive: []
contracts: []
updated_date: '2026-12-30 17:09'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Asked by lane-bot 2026-12-30 (savepointlog TASK-76191 unblocks the TASK-1597 row).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 scenario pre.corpse stages a corpse (deathlog record plus dropped gear) or loads a corpse-bearing earned save
- [x] #2 TASK-1597 row can assert 'save point: deferred.*corpse' min 1 and 'saving and re-entering' max 0
- [x] #3 cmd/d2scenario calls Pre.Senses.Seed(state, profile, nil, nil) before the bot starts (prepHero)
<!-- AC:END -->
