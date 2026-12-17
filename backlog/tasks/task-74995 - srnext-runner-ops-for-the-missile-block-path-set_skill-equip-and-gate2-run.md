---
id: TASK-74995
title: 'srnext: runner ops for the missile block path (set_skill, equip) and gate2 run'
status: Proposed
assignee:
  - live-agent
created_date: '2026-12-17T22:45:00Z'
labels:
  - docs
  - probe
  - lane-lab
dependencies: []
priority: medium
ordinal: 68986000
card: "srnext"
no_milestone: "owner order 2026-12-17"
branch: agent/sr-next
lane: now
epic: epic-scenariorunner
verified: U
controls: TODO
owns:
  - "docs/probes/sr-next.md"
exclusive:
  - "fork-branch:scenario-runner"
contracts: []
result: "Runner ops set_skill and equip added and read back (fork scenario-runner 02536a4e3, pushed to the private remote). gate2-base 02536a4e3 and gate2-mb-r4 d359db441 built; same-binary pairs identical on all files; bow (missile) path: controls identical, first changed state the struck affected-row monster, first changed block outcome on an affected row (GO for the bow path at Normal); Fire Bolt identical (spell not touched). dc-band and dc-mid unchanged. Verified in the world-tier runner, not live, not an earned run. Open: session-tier hero.difficulty, shield-look choice (not needed), seed sweep, call-site attribution."
evidence: "docs/probes/sr-next.md (commands, shas with ls-remote proof, digests); test_sr_p2_runner and test_sr_p2_json pass."
partial: true
partial_reason: "session-tier hero.difficulty, a seed sweep and the call-site attribution of the missile hits are not done (documented in the record)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Follow-up to sr-gate.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 set_skill and equip read back; mb-missile base vs r4 verdict
<!-- AC:END -->
