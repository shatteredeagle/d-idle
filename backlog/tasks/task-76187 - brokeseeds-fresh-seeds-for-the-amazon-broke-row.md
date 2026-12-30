---
id: TASK-76187
title: 'brokeseeds: fresh seeds for the amazon-broke row'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-30T12:17:00Z'
labels:
  - bot
  - probe
  - lane-hero
dependencies: []
priority: medium
ordinal: 69531000
card: "brokeseeds"
serves: "evidence"
no_milestone: "scenario data row, lab runs it later"
branch: agent/brokeseeds
lane: next
verified: U
controls: "scenario data only, no run; CHEATED setup (level 8, gold 5, worn short bow, no quiver), mechanics not balance; fresh seeds 6244 6245 (6240 6241 spent); knob town.ammoMeleeExit 1 on; label Unverified; lab runs it later"
result: "data only, fresh seeds 6244 and 6245 for a mechanics-evidence row; not run"
evidence: "d2scenario setup-golden -write; go test ./internal/scenario ./cmd/d2scenario; data/seeds/check.py; tools/preflight-local.sh"
owns:
  - "data/seeds/heldout.d/amazonassassin.json"
  - "tools/provingground/scenarios/amazonassassin.json"
  - "tools/provingground/golden/"
exclusive: []
contracts: []
updated_date: '2026-12-30 12:25'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: 6240 and 6241 are spent (RED before brokefix). Done when fresh seeds 6244 and 6245 are registered and the row uses them.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 two fresh seeds registered and the row moved to them, spent seeds recorded
- [x] #2 seed check and scenario tests pass
<!-- AC:END -->
