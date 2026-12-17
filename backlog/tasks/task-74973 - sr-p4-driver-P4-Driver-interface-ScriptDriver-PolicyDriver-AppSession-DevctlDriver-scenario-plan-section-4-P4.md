---
id: TASK-74973
title: 'sr-p4-driver: P4 Driver interface, ScriptDriver, PolicyDriver, AppSession, DevctlDriver, --scenario (plan section 4 P4)'
status: Proposed
assignee:
  - live-agent
created_date: '2026-12-17T17:34:00Z'
labels:
  - d2d
  - feature
  - lane-lab
dependencies:
  - TASK-74972
priority: high
ordinal: 68977000
card: "sr-p4-driver"
no_milestone: "owner order 2026-12-17 scenario runner"
branch: agent/sr-p4-driver
lane: next
epic: epic-scenariorunner
verified: U
partial: true
partial_reason: "card-only branch, work not started"
result: "card filed 2026-12-17 (owner order scenario runner), work not started; not verified live"
owns:
  - "docs/probes/sr-p4-driver.md"
exclusive:
  - "fork-branch:scenario-runner"
  - "d2d-lab-binary"
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Plan section 4 P4 and 2.1, size M to L. Touches the app loop; needs the Go client against a real binary. Kill K2 applies (hold P4 if more than one time seam). Fork code is NOT in this repo (private d2d fork, GPL, no patch text here); this card owns only its record doc. Fork work is committed and pushed to the fork's private remote THE SAME DAY (scratch clones allowed, same-day push still applies); a doc may cite only a commit that is on that remote. Builds: nice -n 19, ninja -j4, every process through tools/agentrun.sh. Tag every claim V (verified, say how), S or U. Nothing is posted to GitHub or to the maintainer without the owner's go. Owner order 2026-12-17: build the headless scenario runner, all five asks, prove identical hashes. Plan: docs/research/scenario-runner-build-plan.md
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 the Go client drives a session-tier run with today's verbs; hash equals the world-tier hash for the same scenario when no client-only input is used, else session-against-session test (U whether reachable, say which)
- [ ] #2 fork-only verbs hash and events added; wire unchanged otherwise; exclusion list of 2.5 (d) written with reasons (R2)
- [ ] #3 record docs/probes/sr-p4-driver.md written with V/U tags, cites only commits on the fork's private remote, sha256 of outputs
<!-- AC:END -->
