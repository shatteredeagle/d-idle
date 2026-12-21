---
id: TASK-75300
title: 'palsldefault: the Paladin shipped default becomes the setup that earned the kil'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-21T18:09:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
dependencies:
  - TASK-75299
priority: medium
ordinal: 69173000
card: "palsldefault"
no_milestone: "SoloLeveling alignment (owner decisions 2026-12-21)"
branch: agent/board-1221i
lane: next
ship: on
evidence: "offline test of the row plus the metric of the card: 5 further registered seeds on the new default with no scenario knobs, `writes after start: 0`, at least 2 earned kills ("
verified: U
result: "not started: card only"
partial: true
partial_reason: 'card filed, work not started'
live_check: "lane-lab: the first earned Paladin run on the changed default (no scenario knobs)."
owns:
  - "cmd/d2bot/class.go"
  - "cmd/d2bot/sorcready_test.go"
  - "internal/env/tuning_quests.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Source: docs/probes/sololeveling-synthesis-2026-12-21.md rank 7; row ids below are from the seven audit docs `docs/probes/sololeveling-rowbyrow-<class>-2026-12-21.md`. Tags: V read in the audit, S secondary, U unverified; nothing here ran.

SoloLeveling vs ours: Fresh default `paladin-normal30-v2` with `gearScore` 0 and gate knob 11 vs the earned setup `sololeveling_paladin_start`, `gearScore` 1, `quests.andarielGateLevel` 0 (PAL A1, A2, 9: 22 less vitality at clvl 12, no Holy Fire until clvl 10; `cmd/d2bot/class.go`, `internal/env/tuning_quests.go:90` default 11). Switch the three defaults together; this changes a default, so it waits for card palrepl (freeze rule 6).

Metric: 5 further registered seeds on the new default with no scenario knobs, `writes after start: 0`, at least 2 earned kills (read from palrepl).

Owner decision D4: docs/decisions.md line of 2026-12-21 (owner popup, card sldec).

Lever freeze (R3 5.5, owner 2026-12-20): no new knob; data rows and code changes only; one behaviour change per arm group; no default flip without a reading on the new panel.

Behaviour change: the test runs against two builds (the default Sorceress and one other class), per AGENTS.md build flexibility; builds are data (profile or class rows), no class check in Go.

Review line: 2027-01-04 (14 days after filing): read the metric; if it did not move, revert the row or fold it into a constant.

Done when: the change merged with its test, metric read on the next arm group; the card is filed only, work not started.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 The change is made as described in the description (data row or code, no new knob) and its test passes for two builds
- [ ] #2 Live check (lane-lab): the first earned Paladin run on the changed default (no scenario knobs).
<!-- AC:END -->
