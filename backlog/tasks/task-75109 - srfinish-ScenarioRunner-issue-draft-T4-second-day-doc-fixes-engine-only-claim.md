---
id: TASK-75109
title: >-
  srfinish: ScenarioRunner issue draft: T4 second day, doc fixes, engine-only
  claim
status: Done
assignee:
  - live-agent
created_date: '2026-12-19T16:11:00Z'
updated_date: '2026-12-19T16:28:00Z'
labels:
  - docs
  - probe
  - lane-lab
milestone: m-14
dependencies: []
priority: high
ordinal: 69038000
card: "srfinish"
branch: agent/srfinish
lane: next
verified: U
result: "T4 day 2 GREEN (headless, not in the live game): all world-tier (5 procs) and session-tier (3 procs) hashes and event files equal day one. Status line and re-run 2 run-end range corrected (save 12300 to 12363, D and E differ). Issue draft written, DRAFT, not posted."
evidence: "docs/probes/sr-p5-t4-day2.md; sha256sum of all H and event files in the lab run dir; grep save in det-p7 journals"
controls: "free: docs-only repeat of recorded headless runs; binaries, scenarios and seeds fixed by sha256, host load noted in the doc"
owns:
  - "docs/probes/sr-p5-opus-review.md"
  - "docs/probes/sr-p5-proof.md"
  - "docs/probes/sr-p5-t6-rerun2.md"
  - "docs/probes/sr-p5-t4-day2.md"
  - "docs/upstream/scenariorunner-issue-draft.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From docs/probes/sr-p5-opus-review.md (Opus review 2026-12-19). Nothing is posted to GitHub: owner reviews the draft first.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 T4 second day run (about 15 min, no build) recorded in docs/probes/sr-p5-t4-day2.md with the verdict
- [x] #2 sr-p5-proof status line corrected (T6 no longer red; camera-smoothing cause dropped) and the re-run 2 run-end range corrected to ticks 12300-12363 with D and E differing; the Opus review doc cherry-picked from agent/srreview commit 1dcf9f37c
- [x] #3 docs/upstream/scenariorunner-issue-draft.md: one-page issue draft with the engine-only claim of the Opus review (T7 and T6 and the bot left out), marked DRAFT, not posted
<!-- AC:END -->
