---
id: TASK-75060
title: 'readlean: leaner snapshot read, no duplicate Present, sized slices, slabbed monster and item structs'
status: Queued
assignee:
  - credit-runner
created_date: '2026-12-18T14:58:00Z'
labels:
  - bot
  - bot-fix
  - lane-core
milestone: m-21
dependencies: []
priority: medium
ordinal: 69016000
card: "readlean"
branch: agent/readlean
lane: next
verified: U
owns:
  - "internal/d2dsrc/report.go"
  - "internal/d2dsrc/items.go"
  - "internal/d2dsrc/source.go"
  - "internal/d2dsrc/cursor.go"
  - "internal/d2dctl/verbs.go"
  - "internal/d2dsrc/readlean_bench_test.go"
exclusive: []
contracts: []
updated_date: '2026-12-18 16:17'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From docs/probes/fable-review-fbpipe-2026-12-18.md (review A, branch agent/fbpipe). Finding 2 (V benchmark): a fight-sized Source.Read (122 monsters, 80 items) is 413 KB and 1030 allocs, the largest remaining allocator; Report.Present duplicates are 58 KB (14%), slices regrown from nil about 60 KB, the unchanged item dump is re-decoded every read (up to 160 KB). Card 3 of the review: no duplicate Present, presized slices, slabbed MonsterInfo and d2.Item, hoisted act-class table. Acceptance: reflect.DeepEqual of the whole Result against the old builder over every fixture; fight-sized read at or under 300 KB and 750 allocs (U targets, set by the first run); a checked-in fight-sized benchmark; go test -p 1 ./internal/d2dsrc ./internal/d2dctl ./internal/d2dmerc green. Core files: lane-core card, name them in owns (done).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 DeepEqual of Result over every fixture, fight-sized bench at or under target
<!-- AC:END -->
