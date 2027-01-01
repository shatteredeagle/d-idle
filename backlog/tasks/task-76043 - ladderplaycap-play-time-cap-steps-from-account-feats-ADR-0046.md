---
id: TASK-76043
title: 'ladderplaycap: play-time cap steps from account feats (ADR 0046)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-28T02:25:00Z'
labels:
  - bot
  - feature
  - lane-bot
milestone: m-22
dependencies:
  - TASK-76005
priority: medium
ordinal: 69463000
card: "ladderplaycap"
serves: "player:unlock ladder"
branch: agent/ladderplaycap
lane: next
verified: U
partial: true
partial_reason: "steps for Duriel, Mephisto and Diablo cannot be earned until their kill words are read (quest.BossQuest knows only Andariel and Baal); the cap card shows the next step is card playcapunlock"
result: "playcap.json carries base 30 plus the seven feat steps (60, 90, 120, 150, 180, 360, 480 min); playcap.Steps validates them; the cap of the hero in play is the highest step the hero or the account (3 heroes) holds, read from the account ledger through Gate.HasFeat and applied by Cap.SetMinutesFn within 30 s, a raise never releases a parked hero; the ledger keeps the step feats (Gate.ExtraFeats). Earnable today: Andariel Normal, Baal Normal, Nightmare, Hell; Duriel, Mephisto and Diablo steps wait for kill words (U). Not an effcfg hash mover (playcap.json is outside the hash; checked). Merged gate-risk: none in cmd/d2scenario. Not verified live."
evidence: "go test -count=1 -p 1 ./internal/playcap ./internal/automation ok; ./cmd/d2bot -run PlayCap|Playcap|Automation|Synthetic ok; effcfg --app hash c2b1ba0fd83f equals the gates.json pin on origin/main (no hash move)"
owns:
  - "data/playcap/playcap.json"
  - "internal/playcap"
  - "docs/playcap.md"
  - "cmd/d2bot/playcapwire.go"
  - "cmd/d2bot/playcapwire_test.go"
  - "cmd/d2bot/d2dbackend.go"
  - "internal/automation/gate.go"
  - "internal/automation/automation_test.go"
exclusive: []
contracts: []
updated_date: '2026-12-28 04:13'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
ADR 0046 round 3. Extends the playcapunlock design (TASK-76005). Data first. Step amounts and feat ids from the ADR; anything the ADR leaves open is a marked placeholder.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 data/playcap/playcap.json: base 30 plus the feat step table (+30 per Normal act boss to 180, 6 h at Baal Nightmare, 8 h ceiling at Baal Hell); values are data
- [x] #2 internal/playcap reads the account ledger and returns the cap for the account; test against two classes
- [x] #3 docs/playcap.md says where the steps live; effcfg hash impact checked
<!-- AC:END -->
