---
id: TASK-75911
title: 'cloudgates: MERGEQ_GATE_HOST switch (default OFF) runs go-whole/race gates on the labrun cloud box with a per-gate cost counter (ops repo)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-26T16:09:00Z'
labels:
  - ops
  - chore
  - lane-ops
dependencies: []
priority: high
ordinal: 69412000
card: "cloudgates"
no_milestone: "ops hygiene"
branch: agent/cloudgates
lane: next
verified: U
owns:
  - "backlog/tasks/"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 ops repo branch agent/cloudgates-ops: MERGEQ_GATE_HOST=cloud (default unset = today's host) routes ONLY the go-whole and go-race gates (code diffs; never preflight) to labrun cloud --type c7i.4xlarge; falls back to the usual gate host when the cloud refuses (cap/AWS error/no capacity) via the existing gate-fallback path; idle_secs 180 documented for cloud.json
- [ ] #2 per-gate cost counter: queue events record gate host, wall seconds and estimated USD (rate table in one place, 4xlarge 0.71/h, 8xlarge 1.43/h) and a monthly roll-up command prints month-to-date and projection vs the 20 USD cap; tests next to the scripts; documented in docs/merging.md; ready for owner hand merge, tip in the result
<!-- AC:END -->
