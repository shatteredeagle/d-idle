---
id: TASK-76111
title: 'kitfloor: remove the kit self-heal road floor'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-28T23:35:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
dependencies: []
priority: medium
ordinal: 69496000
card: "kitfloor"
branch: agent/kitfloor
serves: "bot-pilot"
no_milestone: "owner decisions 2026-12-28"
lane: next
verified: offline
result: "merged, not verified live: relaxKit, its log, KitPlan.Relax and knob route.kitRelaxMin removed (retired in env.RetiredKnobs); town.beltTrigger is the only potion rule. With beltTrigger 0 the plan healing floor simply stays unrelaxed (HealingSlack still applies). Tests: kitslack_test runs paladin and sorceress; relax tests deleted. effcfg --app hash moved to bb28fee0bbcf (knob removed). GLOSSARY.md entry on the self-heal is now stale, needs allow-adr."
evidence: "gofmt, go vet + GOOS=windows go vet internal/env,task,bot; go test -count=1 -p 1 internal/env internal/task internal/bot tools/knobdump; tools/preflight-local.sh"
owns:
  - "internal/bot/kitrelax.go"
  - "internal/bot/kitrelax_test.go"
  - "internal/bot/kitrelaxdefault_test.go"
  - "internal/bot/supplywire_test.go"
  - "internal/bot/routeguard.go"
  - "internal/bot/runner.go"
  - "internal/task/world.go"
  - "internal/task/route.go"
  - "internal/task/kitslack_test.go"
  - "internal/env/tuning_route.go"
  - "internal/env/retired_route_kitRelaxMin.go"
  - "docs/knobs.md"
  - "release/gates.json"
exclusive: []
contracts: []
board_note: "agent/kitfloor card merged to origin/main (93ac0608c8, files in owns changed) despite status Proposed; closed by board-drift 2026-12-29 from git, not a live check"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: owner 2026-12-28 (drift triage Q16, TASK-75727, docs/research/sl-kit-floor-2026-12-24.md): remove the kit self-heal road floor (relaxKit, internal/bot/kitrelax.go). Done when: the floor and its log are gone, town.beltTrigger stays the single potion rule, tests updated for two classes. The lane lead sets owns.
<!-- SECTION:DESCRIPTION:END -->
