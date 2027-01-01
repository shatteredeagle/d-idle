---
id: TASK-239
title: "packfight2: basic Attack fallback when gear rules out the build skill, fight.tick telemetry"
status: Done
assignee:
  - credit-runner
created_date: '2026-11-10T01:36:00Z'
updated_date: '2026-11-10T16:54:00Z'
labels:
  - bot
  - bot-fix
  - lane-hero
milestone: m-17
dependencies: []
priority: medium
ordinal: 180000
card: "packfight2"
verified: offline
result: "merged, not verified live: offline: basic Attack fallback tested offline, the live remainder was never run. Earlier result: closecards3 Remaining (live): #1 need the live game, a browser or a worker-host run; not verified here. Board pass 2026-12-17: moved Done to Verify, merged with the live check still open: Paladin without a shield still attacks; fight.tick logged. Backlog cleanup 2026-12-20 (bclean-verify1): stays Verify, the only open item is the live check named in live_check."
evidence: "2026-12-24 verifybatch1, tip 8c98abb7e5: not evaluated from the stored Earned logs in this batch (needs a join of backoff/fight.tick/cast lines with monster kind or a death with 0 durability armor, medium effort); stays Verify"
partial: true
partial_reason: "closed as merged, not verified live (board-drift-1229c): the unticked box needs a live or earned run, tracked in docs/live-checks.md"
owns:
  - "internal/combat/"
exclusive: []
contracts: []
lane: "next"
live_check: "Paladin without a shield (build skill refused by gear): success = fight.tick lines logged with the basic Attack fallback and kills continue; earned drain night (tools/night.sh, andyrecert row, writes after start 0), close rule section 4 of docs/probes/verify-matrix-2026-12-17.md"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Paladin without a shield still attacks; fight.tick logged
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Closed in the 2026-11-10 true-up (docs/research/project-review-2026-11-10.md section 3.1): merged, offline acceptance proven; open live checks moved to docs/live-checks.md (TASK-253).
<!-- SECTION:NOTES:END -->

Verify batch 2026-12-24 (verifybatch1, tip 8c98abb7e5): not evaluated from the stored Earned logs in this batch (needs a join of backoff/fight.tick/cast lines with monster kind or a death with 0 durability armor, medium effort); stays Verify
