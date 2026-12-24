---
id: TASK-1208
title: 'forkcube: read-only fork verb cube make and the d2dctl client'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-29T05:18:00Z'
updated_date: '2026-11-29T05:45:00Z'
labels:
  - d2d
  - feature
milestone: m-5
dependencies: []
priority: high
parent_task_id: TASK-1333
ordinal: 569000
card: "forkcube"
lane: next
ship: on
evidence: fork tests/test_cube_make and go test ./internal/d2dctl -run Cube (gem and rune upgrades det=1 one output, random row det=0, inputs unchanged)
owns:
  - "internal/d2dctl/"
exclusive:
  - "fork-branch:forkcube"
  - "d2d-lab-binary"
contracts: []
result: "Fork branch forkcube (from itemgen-fix3, private remote: ac945d804 verb + rules::cube_dry, 4bf2537eb docs, 5619dac3b real-data test): read-only `cube make owned=<0|1> [clvl=] [diff=] <hex...>`, det=1 only for fixed-code normal no-mod rows equal on two seeds (gems, runes, skulls), else det=0 and no item; owned= required (the engine leniency kept). Go: d2dctl.CubeMake / CubeLine / ParseCubeReply, VaultFake.CubeMake, cap cube.make, ErrCubeNotOwned (local gate) and ErrCubeNoRecipe. Verified offline and in a headless d2d slot on the real cubemain (8 upgrades, refusals, state unchanged); NOT verified live against an in-game transmute, and the verb is not yet in the lab binary the bot runs (needs a port onto the didle line). Build-neutral: no class or build data."
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
partial: true
partial_reason: "closed Done with acceptance box(es) #6 not ticked; the card's own evidence does not prove them, so they stay open (hygiene1224, 2026-12-24)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

UI cube card 6 (docs/design/vault-tabs-2026-11-28.md section 11, v1 section 8.2). Done when the verb and client are tested and the fork commits are on the private remote.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Fork verb cube make on branch forkcube (from itemgen-fix3), pushed to the private remote
- [x] #2 Fork test: the 3 gem upgrade tiers and one rune upgrade return the expected single output, deterministic
- [x] #3 Fork test: a random-roll recipe returns not deterministic and no item; inputs are not consumed
- [x] #4 The verb requires owned=; owned=0 refused; the Go client gates on CubeOwned before the round trip
- [x] #5 Go client CubeMake, VaultFake.CubeMake and unit tests in internal/d2dctl
- [ ] #6 Live drill: cube make on three gems equals the in-game transmute bytes (item full) in a hidden d2d slot
<!-- AC:END -->
