---
id: TASK-75187
title: 'genparity: generators byte-identical across envs (CI matrix test + lint)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-20T21:48:00Z'
updated_date: '2026-12-20T21:49:00Z'
labels:
  - ops
  - chore
  - lane-ops
dependencies: []
priority: medium
ordinal: 69102000
card: "genparity"
no_milestone: "red-main prevention chore"
branch: agent/genparity
lane: next
verified: U
owns:
  - "tools/ci/test_generators_env.py"
  - "tools/ci/check.sh"
  - "docs/probes/red-main-statusgen-2026-12-20.md"
exclusive: []
contracts: []
result: "CI test runs status.py, cards_md.py and sharedgen regen under 7 env combos (abbrev, TZ, locale, hash seed) and lints generator sources; not a live-game change (offline tooling)"
evidence: "python3 -I tools/ci/test_generators_env.py: 3 tests OK; tools/ci/check.sh --hygiene-only"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Prevents the 2026-12-20 red main (git short-hash length). Done when the test is in CI.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 tools/ci/test_generators_env.py runs every generator under an env matrix and asserts identical output
- [x] #2 lint rejects %h, --abbrev, --short, clocks, locale sorting without env-ok marker
- [x] #3 wired into tools/ci/check.sh
<!-- AC:END -->
