---
id: TASK-76428
title: 'slotguard: d2dslot load refusal becomes a machine guard only'
status: Done
assignee:
  - credit-runner
created_date: '2027-01-02T17:34:00Z'
labels:
  - ops
  - feature
  - lane-ops
dependencies: []
priority: medium
ordinal: 69612000
card: "slotguard"
serves: "infra"
no_milestone: "owner go via coordinator 2027-01-02, lab load policy"
branch: agent/slotguard
lane: next
verified: U
owns:
  - "tools/d2dslot.sh"
  - "tools/d2dslot-test.sh"
  - "docs/process/worker-capacity.md"
exclusive: []
contracts: []
result: "before: refuse above load1/core 2.0 (fixed); after: above 2.8 per core (about load1 45 on 16 cores), env D2D_LOAD_PER_CORE_MAX. Verified by bash tools/d2dslot-test.sh load (shell test), not live."
evidence: "bash tools/d2dslot-test.sh load PASS (default 2.8 refuses 3.0/core, 2.5/core admitted past load check, override 1.5 refuses 2.0/core, override 5 admits 4/core); ports PASS"
updated_date: '2027-01-02 18:27'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner rule (2026-12-20/27, 2027-01-01, relayed by the coordinator 2027-01-02): the worker host runs lab work at nice 19 through any load and stops only for a Steam game or the owner on the desktop; the coordinator manages load (gatecap merged, whole-repo gates take the gate slot at load below 45). d2dslot.sh load1 per core > 2.0 (about line 61) and the exit-75 host busy (load) path become a machine guard only: default about 2.8 per core, env D2D_LOAD_PER_CORE_MAX. This is a tool environment variable, NOT a knob in the bot's knob table (docs/knobs.md unchanged; knob freeze not affected). Note: docs/process/worker-capacity.md is a commons path, named by the coordinator in the brief.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 tools/d2dslot.sh refuses on load only above D2D_LOAD_PER_CORE_MAX per core, default 2.8 (about load1 45 on 16 cores), env-overridable; memory, iowait, PSI and idle+nice checks unchanged
- [x] #2 tools/d2dslot-test.sh covers default 2.8, the override, and a load of 2.0 to 2.8 per core no longer refused; the header comment and exit-75 message match
- [x] #3 docs/process/worker-capacity.md states the new threshold and that it is a machine guard, not a load policy; result line gives before and after thresholds
<!-- AC:END -->
