---
id: TASK-76263
title: 'riskmapapply: apply decomp-trace replacement text to the risk map, findings-2 and the PR07 row'
status: Verify
assignee:
  - credit-runner
created_date: '2027-01-01T00:43:00Z'
labels:
  - docs
  - chore
  - lane-hero
dependencies: []
priority: medium
ordinal: 69553000
card: "riskmapapply"
serves: "infra"
no_milestone: "docs follow-up of the decomp traces"
branch: agent/riskmapapply
lane: next
verify: live
verified: offline
result: "docs only, nothing verified live. Files: docs/research/d2d-fidelity-riskmap.md (todo 26, line 127, line 137), docs/sme/d2decomped-findings-2.md (town portal row, MonEquip row), docs/research/fidelity-matrix.md (PR07, MA06). Map: mipct->riskmap todo 26 + findings-2 MonEquip row; umoddeath->riskmap todo 26 + line 127; tppos->riskmap 26/137 + findings-2 + PR07; immcap->MA06. Not landed: bossaura, ammomulti, opanim, hirelist2 trace, critd1. hire-list-once, shrine-roll-d4 propose text only for other files (pack-inventory, decomp-queue, shrine-trace), not applied."
live_check: "none: docs only"
started: 2026-12-31
owns:
  - "docs/research/d2d-fidelity-riskmap.md"
  - "docs/sme/d2decomped-findings-2.md"
  - "docs/research/fidelity-matrix.md"
exclusive: []
contracts: []
evidence: git diff; tools/preflight-local.sh; tools/prequeue.sh
updated_date: '2027-01-01 01:41'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Risk map todo 26, line 127 and line 137 carry the replacement text of mipct, tppos and umoddeath, each tagged with trace and V/S/U
- [x] #2 findings-2 rows for town portal and MonItemPercent updated from tppos and mipct
- [x] #3 fidelity matrix PR07 (tppos) and MA06 (immcap) updated, tags copied not upgraded
- [ ] #4 Live check: none: docs only (live check)
<!-- AC:END -->
