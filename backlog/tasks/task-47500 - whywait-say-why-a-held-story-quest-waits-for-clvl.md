---
id: TASK-47500
title: "whywait: say why a held story quest waits (road guard clvl floor)"
status: Verify
assignee:
  - live-agent
created_date: '2026-12-10T20:00:00Z'
labels:
  - bot
  - feature
dependencies: []
priority: high
card: "whywait"
branch: agent/w-whywait
ship: on
evidence: "GET /api/glance needs row id training:<quest>, kind info"
no_milestone: "0.1.8 follow-up of the Neo barb stall finding"
verified: U
result: "Needs-you info row 'Training: Sisters to the Slaughter opens at clvl 10 (you are clvl 4)' while the board holds a quest with no ready chunk and the road guard is closed on level grounds; numbers from task.RouteLevelClosed (route.monasteryMinLevel), no literals; clears with the hold. Park banner unchanged. Red before: TestTrainingNeedWordsTheGuardNumbers (cmd/d2bot), TestNoReadyHold (questboard) and the needs-you training golden do not compile or exist on old code (undefined trainingNeed/noReadyHold, no row). Not verified live."
owns:
  - "cmd/d2bot/traininghold.go"
  - "cmd/d2bot/traininghold_test.go"
  - "cmd/d2bot/glancewire.go"
  - "internal/task/route.go"
  - "internal/bot/routeguard.go"
  - "internal/questboard/auto.go"
  - "internal/questboard/parkhint.go"
  - "internal/questboard/parkhint_test.go"
  - "internal/watch/testdata/glancepanels"
---

## Acceptance Criteria
- [x] #1 Info need shown while the guard holds a quest; cleared when it opens
- [x] #2 Tests with fakes; golden only gains the new file
