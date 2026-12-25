---
id: TASK-11400
title: 'corpseidea: five corpse-retrieval prior-art ideas in the bot'
status: Verify
assignee:
  - live-agent
created_date: '2026-12-07T20:45:00Z'
updated_date: '2026-12-07T20:45:00Z'
labels:
  - ops
  - chore
  - merged-not-verified
  - lane-bot
dependencies: []
priority: medium
ordinal: 736000
card: "corpseidea"
no_milestone: "follows corpseprior (TASK-11230)"
branch: agent/corpseidea
lane: next
live_check: "Ideas 1 to 3 and 5 are still unseen live. Death summary (idea 4) is verified live: 'death summary: hero=.. level=.. killer=.. mode=softcore ..' appears in Earned runs 6140 (1) and 3007 (7). Remaining check: in an Earned run with a corpse retrieval grep 'corpse attempt' / 'corpse: retrieving' for the load-grace and ring-nudge behaviour and the post-pickup buff before leaving town (run 3007 has 4 retrievals; read their lines)."
verified: U
owns:
  - "internal/bot/corpsereset.go"
  - "internal/bot/corpseprior_test.go"
  - "internal/bot/deathlog.go"
  - "internal/bot/observe.go"
evidence: "go vet and go test -p 1 ./internal/bot on the worker host at nice 19; offline fakes only, nothing run live | 2026-12-24 verifybatch1, tip 8c98abb7e5: P1 6140: 'corpse: retrieving' 3 lines (try 1 to 3 of 3, gearFirst true) but all 'corpse attempt' retrieved:false, so load grace, ring nudge and the post-pickup buff are not shown; P2 and S2 0 corpse lines; stays Verify"
result: "Five ideas of docs/research/priorart/corpse-retrieval-prior-art-2026-12-07.md: (1) a not-found corpse click in the first 3 game seconds in town is not a try; (2) nudge to a free ring cell after a failed click; (3,5) after a town pickup baseline, needBuff and a fighter Buff (state and timers) before leaving town; (4) one 'death summary' line per death, both modes, mode only in the text. No threshold reads hardcore, no SoloPlay chicken lines. Class-neutral (Sorceress and Paladin tests). NOT verified live. | Cleanup 2026-12-20 (bclean-verify4): live evidence so far: the death summary line fires in Earned runs 6140 and 3007; the other four ideas are not individually confirmed."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: owner rule, adopt proven prior-art ideas first, verify no regression after. Done when: tests for Sorceress and Paladin pass.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Load grace, nudge, post-pickup buff and death summary line implemented with tests on two classes
- [x] #2 No threshold changed per mode
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.

Verify batch 2026-12-24 (verifybatch1, tip 8c98abb7e5): P1 6140: 'corpse: retrieving' 3 lines (try 1 to 3 of 3, gearFirst true) but all 'corpse attempt' retrieved:false, so load grace, ring nudge and the post-pickup buff are not shown; P2 and S2 0 corpse lines; stays Verify
