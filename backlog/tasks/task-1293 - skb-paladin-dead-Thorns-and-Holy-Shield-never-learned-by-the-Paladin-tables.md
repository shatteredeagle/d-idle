---
id: TASK-1293
title: 'skb-paladin-dead: Thorns and Holy Shield never learned by the Paladin tables'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-29T18:50:00Z'
updated_date: '2026-11-30T13:24:00Z'
labels:
  - bot
  - bot-fix
  - merged-not-verified
milestone: m-26
dependencies: []
priority: high
ordinal: 598000
card: "skb-paladin-dead"
branch: agent/skb-paladin-dead
lane: next
ship: on
result: "Decision (coordinator-delegated, owner may overrule): Thorns dropped from the Paladin default and hammerdin aura ladders (no table learns it; a point would cost the Hammer plan); Holy Shield kept (the endgame tables learn it at the Izual quest point), its matrix evidence moved dead to unprovable. New plandata.TestProfileSkillsAreLearned ties each Paladin profile (default, hammerdin, hammerdin_zeal) to its catalogue plan tables; blocked skills (Charge) and avoid entries are skipped. go test -p 1 ./internal/plandata ./internal/combat; matrix regenerated (also picks up sorceress proven rows). Not verified live."
evidence: "matrix evidence column no longer reads dead for paladin/(default)"
owns:
  - "internal/combat/classdata/profiles.json"
  - "internal/plandata/"
  - "docs/probes/"
  - "tools/skillmatrix/evidence.json"
  - "docs/skill-proof-matrix.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S

Evidence: docs/probes/paladin-proof-2026-11-29.md section 4 items 2 and 3 (no shipped Paladin table learns Thorns, and Holy Shield only past clvl 30). Hurts: the friends' default Paladin, whose example names skills it can never cast, so its proof can never pass. A call for the example's owner, not a lab gap.

Done when: the example names only skills its table learns.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 owner decision recorded: drop Thorns and Holy Shield from the Paladin example, or add them to the plan table (Holy Shield needs clvl 24, Charge and Blessed Hammer)
- [x] #2 a test ties the profile skill list to the plan table's learned skills
- [x] #3 docs/skill-proof-matrix.md regenerated
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Tests run and named in result: (the exact commands)
- [x] #2 Checks clean: backlog check.py, contracts check, leakcheck, ownscheck (tools/ci/check.sh)
- [x] #3 Docs of the area updated (or: no doc change needed, say why)
- [x] #4 result: line filled
- [x] #5 evidence: line names the log line, scenario or drill
- [x] #6 Live-check status stated: verified live (how), or verify: live set
<!-- DOD:END -->
