---
id: TASK-74971
title: >-
  sr-p2-loader: P2 runner library, WorldSession, JSON scenario reader, setup
  operations and seal (plan section 4 P2)
status: Done
assignee:
  - live-agent
created_date: '2026-12-17T17:34:00Z'
updated_date: '2026-12-17T20:11:00Z'
labels:
  - d2d
  - feature
  - lane-lab
dependencies:
  - TASK-74970
priority: high
ordinal: 68975000
card: "sr-p2-loader"
no_milestone: "owner order 2026-12-17 scenario runner"
branch: agent/sr-p2-loader
lane: next
epic: epic-scenariorunner
verified: "offline"
partial: true
partial_reason: "merc and object setup operations, set_level experience and the --scenario app entry (P4) not done; the runner, reader, seal, include check and CLI are"
result: "world-tier runner built and pushed to the private remote (37b8f4dd7, daf65c1de on scenario-runner); reader, 8 setup operations, seal, include check, d2d-not-linked check and 5 equal CLI streams pass; merged only as a record, not verified live | Closed Done offline 2026-12-20 (bclean-verify8): lab/fork/seed record: output is the named probe doc, fork commit or registered seed list; nothing to verify live"
evidence: "test_sr_p2_json, test_sr_p2_includes, test_sr_p2_runner, scenario_not_in_d2d pass; five scenario-run processes give one stream sha256 f700f125...235c; docs/probes/sr-p2-loader.md | closing basis: lab/fork/seed record: output is the named probe doc, fork commit or registered seed list; nothing to verify live; tests/commits as listed above, not re-run in the cleanup"
owns:
  - "docs/probes/sr-p2-loader.md"
exclusive:
  - "fork-branch:scenario-runner"
  - "d2d-lab-binary"
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Plan section 4 P2 and 2.1, 2.3, 2.4, size L. New components/scenario/, tools/scenario-run/, one line each in two CMakeLists.txt. Risk R6: setup operations must not leak into play. Fork code is NOT in this repo (private d2d fork, GPL, no patch text here); this card owns only its record doc. Fork work is committed and pushed to the fork's private remote THE SAME DAY (scratch clones allowed, same-day push still applies); a doc may cite only a commit that is on that remote. Builds: nice -n 19, ninja -j4, every process through tools/agentrun.sh. Tag every claim V (verified, say how), S or U. Nothing is posted to GitHub or to the maintainer without the owner's go. Owner order 2026-12-17: build the headless scenario runner, all five asks, prove identical hashes. Plan: docs/research/scenario-runner-build-plan.md
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 reader tests pass (bad key names the path); each setup operation has a test that reads the state back; a sealed setup call is refused (V, fork commit)
- [x] #2 include check of plan 2.1 (no socket, thread, clock or SDL in the runner) enforced and the plain app target cannot reach a setup operation without --scenario (R6)
- [x] #3 record docs/probes/sr-p2-loader.md written with V/U tags, cites only commits on the fork's private remote, sha256 of outputs
<!-- AC:END -->
