---
id: TASK-74970
title: >-
  sr-p1b-clock: P1b tick stepping and one injected clock source (plan section 4
  P1b)
status: Done
assignee:
  - live-agent
created_date: '2026-12-17T17:33:00Z'
updated_date: '2026-12-17T20:01:00Z'
labels:
  - d2d
  - feature
  - lane-lab
dependencies:
  - TASK-74969
priority: high
ordinal: 68974000
card: "sr-p1b-clock"
no_milestone: "owner order 2026-12-17 scenario runner"
branch: agent/sr-p1b-clock
lane: next
epic: epic-scenariorunner
verified: "offline"
partial: true
partial_reason: "session-tier determinism shown with a text-dump digest over 400 ticks, not the engine hash (P3); held-input timers and screenshot spacing not exercised; the fork branch is not yet merged into a deployable line"
result: "P1b done on fork branch scenario-runner, pushed to the private remote as 906522c31 (apps/d2d/time_source.hpp, lockstep.cpp, main.cpp, tests/game/test_sr_p1b_stepping.cpp): stepping source = one tick per requested frame, idle lockstep passes are not frames (frame == tick), default source unchanged; world-tier and new stepping tests pass; 5 parallel processes give identical hash streams across 3 level changes (sha 63ac775d...) and 5 parallel headless lockstep sessions give identical digests; K1 and K2 not triggered; offline fork test run only, not verified live in a game window; ctest: 973 tests, 3 fail (test_mpq, item_create_identified_d2d, coop_d2d), the same 3 failed before the change | Closed Done offline 2026-12-20 (bclean-verify8): lab/fork/seed record: output is the named probe doc, fork commit or registered seed list; nothing to verify live"
evidence: "docs/probes/sr-p1b-clock.md: fork sha 906522c319ddd09e9cb61ab63d926153bc3755fd on the private remote branch scenario-runner (git ls-remote proof); test_sr_p1b_stepping ok; 5 processes sha256 63ac775d51c2d22b31da4a7ac5be452d5aaf222fa14f9b10886bad54ad96453c; 5 sessions 316265883b55...; Go client Clock/Step run against the binary | closing basis: lab/fork/seed record: output is the named probe doc, fork commit or registered seed list; nothing to verify live; tests/commits as listed above, not re-run in the cleanup"
owns:
  - "docs/probes/sr-p1b-clock.md"
exclusive:
  - "fork-branch:scenario-runner"
  - "d2d-lab-binary"
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Plan section 4 P1b and 2.2, size M. One time source in main.cpp, stepping source runs one tick per requested frame, builds waited in id order, lockstep.cpp shrinks to verbs. Kill K2 (section 6): a wall read outside main.cpp that feeds a command or World field -> finish world tier (P2, P3, world rows of P5), hold P4 for an owner decision. Fork code is NOT in this repo (private d2d fork, GPL, no patch text here); this card owns only its record doc. Fork work is committed and pushed to the fork's private remote THE SAME DAY (scratch clones allowed, same-day push still applies); a doc may cite only a commit that is on that remote. Builds: nice -n 19, ninja -j4, every process through tools/agentrun.sh. Tag every claim V (verified, say how), S or U. Nothing is posted to GitHub or to the maintainer without the owner's go. Owner order 2026-12-17: build the headless scenario runner, all five asks, prove identical hashes. Plan: docs/research/scenario-runner-build-plan.md
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 existing lockstep tests pass unchanged; new test: N steps give N ticks and frame == tick (V, fork commit)
- [x] #2 the Go client Step/Clock work unchanged against the binary (V, run named)
- [x] #3 record docs/probes/sr-p1b-clock.md written with V/U tags, cites only commits on the fork's private remote, sha256 of outputs
<!-- AC:END -->
