---
id: TASK-2083
title: 'd2mooaip: the 111 AI enums as table, cross checked with d2-recon rows'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-05T18:30:00Z'
updated_date: '2026-12-17T16:02:00Z'
labels:
  - docs
  - research
  - lane-decomp
dependencies: []
priority: medium
ordinal: 2083000
no_milestone: "research side card"
card: "d2mooaip"
branch: "agent/d2mooaip"
verified: offline
owns:
  - "docs/research/data/aip-meanings-1.14d.tsv"
exclusive: []
contracts: []
result: "docs/research/data/aip-meanings-1.14d.tsv: 111 D2MOO AI parameter enums, 510 constants, each with aip column (value+1), AI table id, function, 1.14d address annotation and use count. 18 constants are declared but unused in D2MOO. Cross-check with d2-recon covers only the 8 rows quoted in docs/research/priorart/recon-intake.md (all agree); no d2-recon clone on this box, so the rest is UNVERIFIED against recon. Docs only, nothing run, not verified live. Cleanup 2026-12-20: closed as a finished docs deliverable (no behaviour to run live); offsets and deviation claims remain tagged UNVERIFIED inside the doc."
evidence: "Read D2MOO 4c74633 source/D2Game/src/AI/AiThink.cpp (enums, gpAiTable at line 17288, AI_GetParamValue line 223) via a throwaway extraction script; 10 rows sampled (seed 2083) and their use sites read (BigHead, SiegeBeast, NpcBarb, Megademon, MinionSpawner, ClawViper, Zombie, BaalTaunt, CorruptLancer, CorruptArcher): all agree with the decoded name. recon-intake.md read via git show agent/reconintake."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Consumer: the fidelity open items card. Why: proposed by docs/research/priorart/engine-knowledge-2026-12-05.md (card priorartengine). Done when: 10 sampled rows verified.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 the 111 AI enums as table, cross checked with d2-recon rows
- [x] #2 10 sampled rows verified
<!-- AC:END -->
