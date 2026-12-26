---
id: TASK-75911
title: >-
  cloudgates: MERGEQ_GATE_HOST switch (default OFF) runs go-whole/race gates on
  the labrun cloud box with a per-gate cost counter (ops repo)
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-26T16:09:00Z'
updated_date: '2026-12-26T21:33:00Z'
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
result: "MERGEQ_GATE_HOST=cloud (default unset = today's host) runs only the go-whole, go-race and flake-retry gates on labrun cloud --type c7i.4xlarge (MERGEQ_CLOUD_TYPE); on a labrun cloud refusal (gate_infra.py cloud signature) merge.sh runs the same gate on the usual gate host and records it. Per-gate cost lines (host, wall, USD from one rate table) in the gate cost jsonl and a month roll-up command with a projection against the 20 USD cap; documented in the ops repo docs/merging.md with the cloud.json idle_secs 180 setting and the owner enable line. Offline tests with a fake labrun only; not verified live, no cloud box was launched. Ready for owner hand merge (ops repo branch agent/cloudgates-ops, tip 0f642256d)."
evidence: "ops repo: bash tools/tests/test_merge_sh.sh with env -u D2_LABRUN_HOST (case 24 passes; the 7 failures of cases 21 and 23 are identical on clean master), python3 tools/tests/test_gate_cost.py (4 ok), python3 tools/tests/test_mergeq.py (81 ok)"
live_check: "first queued code merge with MERGEQ_GATE_HOST=cloud: the merge notes and gate cost file show host cloud and a cost line; python3 tools/gate_cost.py month prints it"
owns:
  - "backlog/tasks/"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the 20 USD/month cloud cap lets code gates run on a fast box (about 0.023 USD per warm gate) while the usual gate host stays the fallback. Done when: the switch, fallback and cost counter exist in the ops repo, off by default.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 ops repo branch agent/cloudgates-ops: MERGEQ_GATE_HOST=cloud (default unset = today's host) routes ONLY the go-whole and go-race gates (code diffs; never preflight) to labrun cloud --type c7i.4xlarge; falls back to the usual gate host when the cloud refuses (cap/AWS error/no capacity) via the existing gate-fallback path; idle_secs 180 documented for cloud.json
- [x] #2 per-gate cost counter: queue events record gate host, wall seconds and estimated USD (rate table in one place, 4xlarge 0.71/h, 8xlarge 1.43/h) and a monthly roll-up command prints month-to-date and projection vs the 20 USD cap; tests next to the scripts; documented in docs/merging.md; ready for owner hand merge, tip in the result
- [ ] #3 live: first queued code merge with MERGEQ_GATE_HOST=cloud shows the cloud host and a cost line
<!-- AC:END -->
