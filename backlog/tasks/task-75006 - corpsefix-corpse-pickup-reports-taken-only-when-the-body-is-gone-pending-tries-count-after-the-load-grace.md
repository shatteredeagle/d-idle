---
id: TASK-75006
title: >-
  corpsefix: corpse pickup reports taken only when the body is gone, pending
  tries count after the load grace
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-17T23:55:00Z'
updated_date: '2026-12-18T00:56:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
milestone: m-21
dependencies: []
priority: medium
ordinal: 68989000
card: "corpsefix"
branch: agent/corpsefix
lane: next
ship: on
result: "merged, not verified live. Owns widened, approved by the coordinator 2026-12-17. Item 3 (always reset) already holds in code: resetForCorpse runs for every unretrieved body worth chasing, boss and crowd rules only forbid the walk back. Item 4 (why the interact misses) U."
evidence: "bot log lines 'corpse: recovered in town' vs 'not found in town, giving up' in a Paladin death run"
verified: U
live_check: "earned row with a Paladin death: grep 'corpse: recovered in town' vs 'not found in town, giving up'; success: pickup reports taken only after the body is gone, no repeated pending count after the load grace"
owns:
  - "cmd/d2bot/corpsewire.go"
  - "cmd/d2bot/corpsewire_test.go"
  - "internal/bot/corpsereset.go"
  - "internal/bot/corpsereset_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owns widened, approved by the coordinator 2026-12-17. Evidence: docs/research/andariel-pal-gear-loss-2026-12-17.md (branch agent/gearB).
Live checklist (not run): new game after a field death with gear on the body; log `debug corpses` before and after the click; look for `corpse: recovered in town`.
Old-code check: the new bot test TestCorpseTownMissesInsideGraceDoNotSpendTheTries fails on origin/main code; the wire test does not compile there (needs the corpseAPI seam).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 TakeCorpse reports taken only when the body is gone from the corpse list (test, two kinds of body)
- [x] #2 town pickup tries count only after the load grace (Paladin and Sorceress test)
- [x] #3 preflight clean
<!-- AC:END -->
