---
id: TASK-76137
title: 'pgcapture: portal-guard refusal episodes on the Sorceress lightning arm'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-29T08:27:00Z'
labels:
  - docs
  - probe
  - lane-lab
milestone: m-14
dependencies: []
priority: medium
ordinal: 69489000
card: "pgcapture"
serves: "evidence"
branch: agent/pgcapture
lane: next
verified: U
controls: "n/a: read of the kept logs of an existing run, no new measured run; counts, not a certified rate"
owns:
  - "docs/probes/portal-guard-capture-2026-12-29.md"
exclusive: []
contracts: []
result: "Read of the kept logs of the four earned Sorceress arms (not a new live run): 255 refusal episodes in 122.12 vh, 2.09 per vh pooled (arms 2.09, 1.99, 2.88, 1.76), 162 deaths, 30 episodes followed by a death within 10 s. Gate of 2 not met pooled; lever is the owner's choice. RED arm 129452: one potion-not-drunk hit in a crowd, unrelated to refusals (J). Not verified live."
evidence: "zstd -dc out/*.bot.log.zst through a python3 -I script over seeds 129451-129454 (pin f7fafdfd41); docs/probes/portal-guard-capture-2026-12-29.md"
updated_date: '2026-12-29 14:01'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Doc counts portal cast refused episodes per vh and the sum of prevRepeats for seeds 129451-54 (pin f7fafdfd41), with per-episode life, obsDps, exposure and whether a portal cast followed within 10 s, and deaths per arm
- [x] #2 Doc states episodes per vh against the gate of 2 and the RED arm 129452 cause (invariant potion-not-drunk)
<!-- AC:END -->
