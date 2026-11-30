---
id: TASK-1340
title: 'loadoutsurvival: survival dial Cautious, Balanced, Aggressive and three word-only sliders on the stance knobs'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-11-30T03:26:00Z'
labels:
  - watch
  - feature
milestone: m-6
dependencies: []
priority: medium
ordinal: 635000
card: "loadoutsurvival"
branch: agent/loadoutui
lane: next
ship: on
evidence: go test ./internal/loadout -run TestSurvival; go test ./cmd/d2bot -run TestLoadoutSurvival
wireframe: https://claude.ai/artifact/BECvToDMweHEnQjWoyGFuW
owns:
  - "internal/loadout/survival.go"
  - "internal/loadout/survival_test.go"
  - "data/loadout/survival.json"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Wireframe v2 approved 2026-11-29 (user). Done when the boxes hold.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Words map to knob values in data (data/loadout/survival.json plus the stance row's class values), never shown as numbers; tests on Paladin and Sorceress, every class monotonic and inside the knob ranges
- [ ] #2 PUT /api/loadout/survival on the answer listener with a revision check, typed errors, refused in a measured run, audited log line; the dial goes through the policy sheet's stance row
- [ ] #3 Panel: dial, three sliders, slider moves the dial to Custom, a Now versus With your change comparison in words; stub-DOM test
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
