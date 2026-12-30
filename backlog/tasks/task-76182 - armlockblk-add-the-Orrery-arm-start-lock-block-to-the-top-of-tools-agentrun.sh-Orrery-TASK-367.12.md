---
id: TASK-76182
title: 'armlockblk: add the Orrery arm start-lock block to the top of tools/agentrun.sh (Orrery TASK-367.12)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-30T08:16:00Z'
labels:
  - ops
  - chore
  - lane-ops
dependencies: []
priority: medium
ordinal: 69527000
card: "armlockblk"
serves: "infra"
no_milestone: "Orrery arm start lock: infra chore requested by the Orrery session, no initiative milestone"
branch: agent/lab-cards-1230
lane: next
verified: U
owns:
  - "tools/agentrun.sh"
  - "tools/agentrun_test.sh"
exclusive: []
result: 'not started: card only'
partial: true
partial_reason: "card only; the ops lane writes the block"
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: Orrery TASK-367.12 (arm fault proof): a start lock per outer arm name stops a duplicate start of the same seed (this lab hit it once: seed 129466 started twice, both died in setup). Orrery released its hold after lane-lab-g1s ended (2026-12-30 03:12). Node side is ready on the worker host: ARM_LOCK_DIR the lab locks dir on the worker host, ARMLOCK_PY the lab dir on the worker host (copy of scripts/arms/armlock.py in the Orrery repo, sha256 prefix 8746855f1355c46f, python3 3.9+ stdlib). The block text and contract are in docs/arm-fault-proof.md of the Orrery repo (section 'Lines for lane-lab's start path'): for names andyrecert-ROW-SEED (andyrecert-eng-* and every other name skip) it execs python3 $ARMLOCK_PY hold --name NAME --via ${ARM_START_VIA:-hand} [--ttl-s T] --prefix andyrecert: -- bash agentrun.sh args; busy lock exits 23 and starts nothing; missing ARMLOCK_PY exits 64. HAZARD: every arm start script and launcher must export ARMLOCK_PY/ARM_LOCK_DIR before this merges; lane-lab's start scripts already do (source ~/.cache/tick/armlock.env); other lanes that start andyrecert-* arms (lane-ops, merge/night scripts) need the same two exports or their arms exit 64. Done when: the block is in, agentrun_test.sh covers it, preflight clean.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 tools/agentrun.sh carries the block between the '# >>> orrery arm start lock' and '# <<< orrery arm start lock' markers at its top, text identical to docs/arm-fault-proof.md in the the Orrery repo repo (lines 54 to 72), before it parses anything or writes its registry
- [ ] #2 tools/agentrun_test.sh covers it: an andyrecert-ROW-SEED outer name without ARMLOCK_PY exits 64 and starts nothing; a held lock exits 23 with the ARMLOCK refused line; andyrecert-eng-* and other names skip the block; ARMLOCK_HELD=NAME skips the second pass
<!-- AC:END -->
