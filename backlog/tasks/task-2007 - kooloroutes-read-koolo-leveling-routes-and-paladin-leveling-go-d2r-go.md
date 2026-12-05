---
id: TASK-2007
title: 'kooloroutes: read Koolo leveling routes and paladin_leveling.go (D2R, Go)'
status: To Do
assignee:
  - pro-runner
created_date: '2026-12-05T12:00:00Z'
updated_date: '2026-12-05T12:00:00Z'
labels:
  - docs
  - research
dependencies: []
priority: high
ordinal: 1813000
card: "kooloroutes"
no_milestone: "from the prior art audit (priorartaudit)"
lane: next
owns:
  - "docs/research/priorart/kooloroutes.md"
result: "Read the Koolo 2023 clone act 1 to 5 routes and Paladin and Sorceress files and the 2026 fork Andariel, sequence, Sorceress and Necromancer files; note section 2. Static Field opener, merc antidotes, staged restock became cards 2251, 2252, 2255 to 2258. Other class files of the fork not read. Not run in game."
verified: U
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: register row P008 is a High relevance source we only skimmed or never opened (docs/research/priorart/REGISTER.md). Done when: a note answers the questions below. Read: dulingzhi/koolo internal/run/leveling_act1.go to leveling_act5.go, leveling.go, internal/character/paladin_leveling.go, config/pickit_leveling. Questions: per act step order and bail-outs, per level skill and attack choices of the Paladin, what differs from our act progression table and Paladin plan; mark D2R-only facts. Rules: docs/process/prior-art-sweep.md. Paraphrase only, no code copied, D2R facts marked.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The real files named in the card were read and the note answers each question with V, S or U tags (file and line or URL)
- [x] #2 The note ends with the proposed register row changes (read status, owner, new rows found) and says what was not read
<!-- AC:END -->
