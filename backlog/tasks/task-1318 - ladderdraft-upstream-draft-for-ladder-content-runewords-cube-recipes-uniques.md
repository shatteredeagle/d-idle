---
id: TASK-1318
title: >-
  ladderdraft: two upstream PRs L1 (fidelity: ladder cube recipes and uniques on
  by default) and L2 (feature: --ladder-runewords)
status: Done
assignee:
  - credit-runner
created_date: '2026-11-29T19:29:00Z'
updated_date: '2026-11-30T00:22:00Z'
labels:
  - docs
  - upstream-pr
milestone: m-8
dependencies: []
priority: medium
ordinal: 595000
card: "ladderdraft"
branch: agent/ladderdraft
lane: next
owns:
  - "docs/upstream/"
exclusive: []
contracts: []
result: "two PR texts: docs/upstream/prs/L1.md (fidelity: ladder cube recipes and uniques on by default, fork prep/L1 tip 733ac11f8) and L2.md (feature: --ladder-runewords, prep/L2 tip 658179da7), both on upstream 52b4e211d, pushed to the private remote only; oracle drops.py items at game type 3: 19,962 -> 19,988 of 19,990; found and fixed Cerebus skill-name case bug; single player game-type claim is from a disassembly read, NOT verified live (live check: pending); nothing posted"
evidence: "fork branches prep/L1 and prep/L2 (private remote), test_ladder_content, test_runeword, drops.py items oracle 1-20000 at game type 3 and 0; live check pending"
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S

The user told the upstream maintainer the ladder switch should cover all ladder-only content. Decision 2026-11-29 (option A): two upstream PRs. L1 = fidelity (ladder cube recipes and ladder uniques on by default, no flag, standard fidelity text); L2 = feature (`--ladder-runewords` only, off by default, text with the plain top section). Fork branches prep/L1 and prep/L2 on upstream main, private remote only. The old single draft is superseded.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 docs/upstream/prs/L1.md and L2.md are true to the pushed fork branches prep/L1 and prep/L2; the old draft is marked superseded and the index lists L1, L2
- [x] #2 leakcheck, gamecode guard, contracts and backlog checks clean
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 Tests run and named in result: (the exact commands)
- [ ] #2 Checks clean: backlog check.py, contracts check, leakcheck, ownscheck (tools/ci/check.sh)
- [ ] #3 Docs of the area updated (or: no doc change needed, say why)
- [ ] #4 result: line filled
- [ ] #5 evidence: line names the log line, scenario or drill
- [ ] #6 Live-check status stated: verified live (how), or verify: live set
<!-- DOD:END -->
