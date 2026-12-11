---
id: TASK-26101
title: >-
  soakbind: macsoak binds the bundle's effective config hash and shows the
  planned duration
status: Done
assignee:
  - credit-runner
created_date: '2026-12-10T12:59:00Z'
updated_date: '2026-12-10T13:38:00Z'
labels:
  - ops
  - chore
dependencies: []
priority: medium
ordinal: 25640000
card: "soakbind"
no_milestone: "weekly review follow-up"
branch: agent/soakbind
lane: next
verified: U
result: "macsoak.sh: --effcfg-bin/--effcfg-repo/--bundle-sha256 write a binding line at start and end (bundle and didle sha256, bot commit, checkout commit, effcfg --app --state hash vs expected hash, features check) and verdict criterion 9-config (FAIL on mismatch, UNKNOWN if not taken); planned duration in header, BINDING.md and verdict (ran K of N). Offline tests (tools/macsoak_test.sh) only, not run on a Mac or a live bundle. Soak D stop at 03:54 was the h4 tripwire (clvl 9 < 10 at sample 24 of 48), not a TTL."
evidence: "closed by cardclose 2026-12-10 from docs/research/proposed-cards-triage-2026-12-10.md: every acceptance box ticked or cited merge hash is an ancestor of origin/main (git merge-base --is-ancestor)"
owns:
  - "tools/macsoak.sh"
  - "tools/macsoak_test.sh"
  - "docs/standalone-macos.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 macsoak records bundle sha256, bot commit and the effective config hash (effcfg --state) and compares it with the draft's expected hash; mismatch is FAIL
- [x] #2 planned duration visible in header, BINDING.md and the verdict (ran K of N)
<!-- AC:END -->
