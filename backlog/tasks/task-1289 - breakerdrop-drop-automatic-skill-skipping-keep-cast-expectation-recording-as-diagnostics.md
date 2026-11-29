---
id: TASK-1289
title: 'breakerdrop: drop automatic skill skipping; keep cast expectation recording as diagnostics'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-11-29T18:43:00Z'
labels:
  - bot
  - feature
milestone: m-6
dependencies: []
priority: medium
ordinal: 594000
card: "breakerdrop"
branch: agent/breakerdrop
lane: next
ship: on
evidence: log line 'cast expect failed' with reason=no_mana|cooldown|los|cut|no_effect; no 'delivery expect demoted' line
owns:
  - "internal/combat/"
  - "internal/loadout/"
  - "cmd/d2bot/"
  - "internal/watch/"
  - "tools/uishots/"
  - "internal/env/"
  - "data/darklaunch/"
  - "docs/knobs.md"
  - "docs/loadout.md"
  - "docs/design/combat-loadout-2026-11-28.md"
  - "docs/adr/0026-combat-engine-capability-table-and-grammar.md"
  - "cmd/d2scenario/"
  - "backlog/tasks/task-1259 - dark-combat.deliveryExpect-ledger-mirror.md"
exclusive: []
contracts: []
allow-adr: true
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

User decision 2026-11-29: drop automatic skill skipping. The canary's mode-1 log showed 'delivery expect demoted skill=Zeal reason=mana' repeatedly: a mana shortfall was read as a broken skill, so mode 2 would switch off the Paladin's proven main attack (own and Auto loadouts already ran mode 2). Instead skills are proven per class/build and known-broken ones are blocked (card blockedtier). Done when the boxes are ticked.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 the mode-2 demotion, back-off, own/Auto always-mode-2 rule, DemotedSkills and the editor demotion note are deleted
- [ ] #2 expectation recording stays always on as diagnostics with a classified reason (no_mana, cooldown, los, cut, no_effect) and a rate-limited log line that no longer says demoted
- [ ] #3 knob combat.deliveryExpect retired (per-file RetiredKnobs entry, ledger default-on, docs/knobs.md regenerated, setup golden reviewed)
- [ ] #4 tests: example and own loadouts never skip a skill after failed casts (Paladin Zeal with low mana, Sorceress); recorder still logs; editor shows no demotion note
- [ ] #5 docs: loadout design amendment note, ADR 0026 status banner, docs/loadout.md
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
