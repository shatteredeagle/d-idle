---
id: TASK-25744
title: 'engline1209: pin the 20261209 engine line (didle-line-20261209) for 0.1.6'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-09T17:16:00Z'
updated_date: '2026-12-10T13:37:00Z'
labels:
  - ops
  - chore
dependencies: []
priority: medium
ordinal: 25619000
card: "engline1209"
no_milestone: "release pin bump, no milestone"
branch: agent/engine-line-1209
lane: next
verified: U
evidence: "closed by cardclose 2026-12-10 from docs/research/proposed-cards-triage-2026-12-10.md: every acceptance box ticked or cited merge hash is an ancestor of origin/main (git merge-base --is-ancestor)"
owns:
  - "release/fork-pins.json"
exclusive: []
result: "Line didle/line-20261209 (e882f88bd = rebase-20261208 e1c33aac0 + 11 release CI picks), tag didle-line-20261209 on shatteredeagle/d2d-didle; CI run 48359079011 green (d2d-Linux, d2d-Windows, d2d-macOS); mac run 48359102245 on didle/line-ci-mac-20261209 (a2b3c0442) green. Pins bumped; release.sh --dry-run ci OK. Not verified live; lab default not flipped. Release note: Engine: Andariel, Fetish, Arach, Foul Crow Nest think and Fallen Shaman raise now match the original game."
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Pins the new engine line (rebase-20261208 e1c33aac0 plus release CI). Release note line for docs/releases/0.1.6.md: 'Engine: Andariel, Fetish, Arach, Foul Crow Nest think and Fallen Shaman raise now match the original game.' Lab default (tools/fork/current-line) NOT flipped.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Fork line didle/line-20261209 and tag didle-line-20261209 pushed; Linux and Windows CI artifacts exist
- [x] #2 release/fork-pins.json carries the new tag, commit, run_id and mac block
- [x] #3 tools/preflight-local.sh clean and release.sh --dry-run ci passes
<!-- AC:END -->
