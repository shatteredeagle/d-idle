---
id: TASK-75296
title: >-
  sldrink-one-hero: one exported drink-line resolver (profile row, else the
  knob)
status: Deferred
assignee:
  - credit-runner
created_date: '2026-12-21T18:08:00Z'
updated_date: '2026-12-21T21:08:00Z'
labels:
  - bot
  - bot-fix
  - lane-hero
dependencies: []
priority: high
ordinal: 69169000
card: "sldrink-one-hero"
no_milestone: "SoloLeveling alignment (owner decisions 2026-12-21)"
branch: agent/sldrinkhero
lane: parked
lane_note: "owner 2026-12-26 (popup): outcome not measured: reopen when a recipe night or door bench measures its metric (live_check) within the ten-card outcome cap"
verified: offline
result: "merged-ready, not verified live: combat.ResolveDrink(class, build, knobs) returns life/rejuv/mana/chicken after the profile drink row; DrinkReads and the golden go through it, values unchanged for every profile; bot-lane Runner sites (resource.go:68, goal.go:550,583,2233,2270,2367, invariants.go:626, autopsy.go:246) and drill/retreat.go:18 still to call it (cards 75297)"
live_check: "lane-lab: metric of the card read on the next arm group"
owns:
  - "internal/combat/drinkrule.go"
  - "internal/combat/fighter.go"
exclusive: []
contracts: []
evidence: go test -count=1 -p 1 ./internal/combat/... ./internal/resource/... ok (TestResolveDrinkMatchesFighter, golden byte-identical); go vet, gofmt, GOOS=windows vet clean
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Source: docs/probes/sololeveling-synthesis-2026-12-21.md rank 5 (hero half); row ids below are from the seven audit docs `docs/probes/sololeveling-rowbyrow-<class>-2026-12-21.md`. Tags: V read in the audit, S secondary, U unverified; nothing here ran.

SoloLeveling vs ours: E10 correction 1: a `drink` row in `profiles.json` reaches only the Fighter; ten Runner sites in `internal/bot/resource.go` still read `combat.drinkLifePct` (55) and the mana knob (25) (synthesis section 0 item 5, conflict 2). Only two Sorceress lightning rows carry a `drink` row today (`profiles.json:170,235`: 75/65). SoloLeveling: life 75, mana 55 (Sorceress 65) (`Paladin.SoloLeveling.js:102-104`, `ToolsThread.js:690`). This card is the hero half: export one resolver the Runner can call, extend the `linesgold` golden (TASK-75269) so it names the consumer. The bot lane wires the Runner sites in card sldrink-one-bot.

Metric: `linesgold` golden shows one value per consumer; drinks at 70 to 79 percent stay equal in Fighter and resolver.

Lever freeze (R3 5.5, owner 2026-12-20): no new knob; data rows and code changes only; one behaviour change per arm group; no default flip without a reading on the new panel.

Behaviour change: the test runs against two builds (the default Sorceress and one other class), per AGENTS.md build flexibility; builds are data (profile or class rows), no class check in Go.

Review line: 2027-01-04 (14 days after filing): read the metric; if it did not move, revert the row or fold it into a constant.

Done when: the change merged with its test, metric read on the next arm group; the card is filed only, work not started.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The change is made as described in the description (data row or code, no new knob) and its test passes for two builds
- [ ] #2 Live check (lane-lab): metric of the card read on the next arm group
<!-- AC:END -->
