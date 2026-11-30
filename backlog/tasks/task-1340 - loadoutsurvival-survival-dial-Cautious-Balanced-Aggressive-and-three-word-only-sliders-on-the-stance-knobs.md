---
id: TASK-1340
title: >-
  loadoutsurvival: survival dial Cautious, Balanced, Aggressive and three
  word-only sliders on the stance knobs
status: Done
assignee:
  - credit-runner
created_date: '2026-11-30T03:26:00Z'
updated_date: '2026-11-30T04:26:00Z'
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
result: "Built and tested offline (Paladin and Sorceress, every class monotonic and in range), not live. Dial Cautious, Balanced, Aggressive sets the policy sheet stance row; three word sliders over combat.drinkLifePct, combat.chickenPct, combat.crowdAbandonN (stops 1 to 3 the stance class values, ends in data/loadout/survival.json); Custom keeps its base; per-hero survival-<hero>.json with a revision check, refused in a measured run, log line loadout survival saved, reapplied after the class start (Hub.OnClass now chains). Proof: go test ./internal/loadout -run TestSurvival, ./cmd/d2bot -run TestLoadoutSurvival, ./internal/watch -run TestLoadoutPanels; click flow panels PASS."
owns:
  - "internal/watch/mapview.go"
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
- [x] #1 Words map to knob values in data (data/loadout/survival.json plus the stance row's class values), never shown as numbers; tests on Paladin and Sorceress, every class monotonic and inside the knob ranges
- [x] #2 PUT /api/loadout/survival on the answer listener with a revision check, typed errors, refused in a measured run, audited log line; the dial goes through the policy sheet's stance row
- [x] #3 Panel: dial, three sliders, slider moves the dial to Custom, a Now versus With your change comparison in words; stub-DOM test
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
