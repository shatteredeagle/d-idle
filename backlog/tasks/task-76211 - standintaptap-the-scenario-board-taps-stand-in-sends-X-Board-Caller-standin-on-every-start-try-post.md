---
id: TASK-76211
title: 'standintaptap: the scenario board-taps stand-in sends X-Board-Caller: standin on every start/try post'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-31T00:59:00Z'
labels:
  - bot
  - feature
  - lane-lab
dependencies: []
priority: medium
ordinal: 69540000
card: "standintaptap"
serves: "infra"
no_milestone: "scenario runner epic TASK-74968"
branch: agent/standintaptap
lane: next
verified: U
result: 'merged-ready, not verified live: every stand-in board post (start, try, choose, needs-row verb) is built by tapper.newPost in cmd/d2scenario/tap.go, which sets X-Board-Caller: standin; unit test TestStandinPostsCarryCallerHeader'
evidence: 'go vet ./cmd/d2scenario; go test -short -count=1 -p 1 ./cmd/d2scenario ok'
owns:
  - "cmd/d2scenario/"
exclusive: []
contracts: []
updated_date: '2026-12-31 01:23'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner decision 2026-12-30: a human Start tap must always work; the bot's board stand-in tap must be distinguishable (TASK-76210 standintap, api lane, adds the header handling in internal/watch/questsapi.go). This is the lab-side half: cmd/d2scenario/tap.go t.post (~lines 267-441) sets the header on every stand-in post. Merge order: api card, then this, then lane-bot's andgatehold rework.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 every post of the stand-in in cmd/d2scenario/tap.go carries header X-Board-Caller: standin
- [x] #2 unit test: a stand-in start/try post carries the header; non-board posts do not need it
<!-- AC:END -->
