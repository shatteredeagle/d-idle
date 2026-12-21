---
id: TASK-74885
title: >-
  sleconrevive: merc revive at every town visit when affordable (SoloLeveling
  TownOverrides.js:49)
status: Done
assignee:
  - credit-runner
created_date: '2026-12-17T15:38:00Z'
updated_date: '2026-12-17T23:06:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
dependencies: []
priority: high
ordinal: 68964000
card: "sleconrevive"
no_milestone: "owner priority 1 SL economy"
branch: agent/slecrevivecode
lane: now
epic: epic-slecon
verified: "live"
result: "merged, not verified live: SL revive default (revive after the kit, cap 12/h, stop deaths 12, stop mult 1, reserve unchanged 0/50); knobs merc.reviveAfterKit, reviveMaxPerHour, stopDeathsPerHour, stopGoldMult in internal/env/tuning_merc.go; no build-specific code, tests with Sorceress and Paladin | Closed Done 2026-12-20 (bclean-verify8): verified in an earned run, earned run F 6140: bot.log 12 'merc: revived' lines and 'zone revive: merc_left_dead ... kit comes first'; town trips 'merc dead, revive due' (merc alive at zone entry 74 to 83 percent in the probe doc)"
evidence: "go test -count=1 -p 1 ./internal/merc ./internal/env ./internal/survival ./tools/knobdump ./cmd/d2bot; go vet of the same; tools/preflight-local.sh | See docs/probes/earned-andariel-f6140-2026-12-18.md; run dir andyrecert night-2026-12-18/F/level.fresh-andariel-b-recert-6140 (bot.log read read-only). One run, mechanics exercised, not an A/B of this change alone."
owns:
  - "internal/survival/revive.go"
  - "internal/survival/sleconrevive_test.go"
  - "internal/env/tuning_merc.go"
  - "docs/knobs.md"
  - "internal/merc/farm_test.go"
  - "internal/merc/logs_test.go"
  - "internal/merc/policy_test.go"
  - "internal/merc/policy.go"
  - "cmd/d2bot/mercwire.go"
  - "cmd/d2bot/mercwire_test.go"
  - "cmd/d2bot/mercwire_chores_test.go"
  - "docs/contracts/merc-policy.md"
exclusive: []
contracts:
  - "merc-policy"
---

## Description

owns and contracts widened for docs/contracts/merc-policy.md, owner approval 2026-12-17 (popup, relayed by the coordinator): line 44 limits 12 / 1 / 12 and the spending-order requirement (kit first, revive after when merc.reviveAfterKit 1).


<!-- SECTION:DESCRIPTION:BEGIN -->
Fable row 8; ours internal/survival/revive.go:43-78 (value model and caps). merc_left_dead was 83 to 126 lines per run.

owns widened, approved by the coordinator 2026-12-17.

Finding: the production revive policy is internal/merc/policy.go ShouldRevive (not owned); survival/revive.go is a shadow value model (log only). The rule is carried by knob defaults in internal/env/tuning_merc.go: merc.reviveMaxPerHour 12 (was 2), merc.stopDeathsPerHour 12 (was 3), merc.stopGoldMult 1 (was 5). Owns widened a second time, approved by the coordinator 2026-12-17 (internal/merc tests, mercwire.go and tests). New knob merc.reviveAfterKit (default 1, SL order): mercTown.Chores buys the kit first (inner town, whole purse), then ReviveStep pays the merc from what is left; 0 restores revive-first plus the hook after the repair. When the hero is broke the merc stays dead until gold allows, as in SL (potions first). Build-specific: none; the tests run Sorceress and Paladin; data in internal/env/tuning_merc.go.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 revive happens every visit when gold covers it, before the potion kit; two-build test
<!-- AC:END -->
