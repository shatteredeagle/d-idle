---
id: TASK-75136
title: 'dxlabcut: the lab default binary moves to the scenario-runner line'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-19T18:11:00Z'
updated_date: "2026-12-24T18:00:00Z"
labels:
  - d2d
  - d2d-measure
  - lane-lab
milestone: m-8
dependencies:
  - TASK-75128
priority: medium
ordinal: 69063000
card: "dxlabcut"
branch: agent/dxlabcut5
lane: next
verified: U
partial: true
partial_reason: 'AC2 met (8 scenarios, old vs new equal, 404a771333). Open: AC1 wirecheck after wirefix #3994 merges, AC3 the flip at the paired-batch boundary (lab idle, about 16:00) with the coordinator told first; the clean candidate is installed, NOT flipped. See docs/probes/dx-labcut.md'
result: 'flipped 23:06 EST 2026-12-22 by night.sh flip --go: d2d.current -> d2d.cmdfeed-ff1c0d9c-clean-linuxbuild (sha256 a04d14a4dd95), old line20261209 binary beside it, wirecheck on the link exit 0, pinned arms untouched (36 of 36 named the pin); rollback in the fork bin directory: ln -sfn d2d.line20261209-e882f88b-linuxbuild d2d.current. Nothing earned or gated ran on it; product pin unchanged. Verified: link and wirecheck (V); not verified live: a first night run on the new default'
evidence: "docs/probes/dx-labcut.md; input_items_diff_d2d.py and d2ddet wirecheck on 6 binaries; merge 5b8e1eb8eb of agent/dxlabcut5 on origin/main (groomapply1224, TASK-75744, 2026-12-24)"
controls: "free: tooling card (binary default moves to the scenario runner line), no measured run on it; the flip is recorded in docs/probes/dx-labcut.md"
owns:
  - "docs/probes/dx-labcut.md"
  - "docs/probes/dx-wirelive.md"
exclusive:
  - "d2d-lab-binary"
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Plan item 16, GATE D4 (owner decision: lab default at the next paired-batch boundary once dxwirelive is green; product pin only after the earned Andariel gate is re-run). NOT started until the owner confirms D4. 4 h plus a night window. Off-switch: the default link. Bot-repo prerequisites are the Fable review cards lockstepclocks2, runendsave, t6stretch (TASK-75117, on agent/sctail, not yet on main so not a native dependency) and d2ddetfloor (plan item 9). Full text: docs/research/devctl-exit-cards-2026-12-19.md (position in docs/research/devctl-exit-plan-2026-12-19.md section 5.1). Records tagged V, S or U.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 wirecheck on the runner line and the clean candidate is no worse than on the shipped default: every FAIL is classified (lockstep `hash` and `events-since-0` expected, verbs only on the runner line; `items-recorded` one extra tooltip line `+50% Damage to Undead` from upstream 571b627a2); no wire regression; the bot parser copes on fresh Sorceress, Paladin and Necromancer (docs/probes/dx-labcut.md, AC1 after wirefix). The input.txt blocks of verbs that live only on fork branches fail on every binary, shipped included (section 1b)
- [x] #2 scripted scenario-runner arms, 5 or more scenarios, old runner-line build (16d447f33) against the clean candidate: events and statehash equal, or every difference classified (expected hash-column change, engine change from upstream, unexplained); unexplained differences block the flip. The same-binary pair.sh divergence at record 73 tick 15 (shipped default, seed 101) is recorded as a known pre-existing property, filed as its own lab card
- [x] #3 the default link is switched at a paired-batch boundary; the old binary stays beside it; the record gives the one command that switches back
- [x] #4 nothing earned or gated runs on the new binary under this card; the product pin does not move
<!-- AC:END -->
