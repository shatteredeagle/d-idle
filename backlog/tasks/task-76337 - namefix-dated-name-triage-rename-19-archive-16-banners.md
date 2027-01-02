---
id: TASK-76337
title: 'namefix: dated-name triage (rename 19, archive 16, banners)'
status: Verify
assignee:
  - credit-runner
created_date: '2027-01-01T21:37:00Z'
labels:
  - docs
  - chore
dependencies: []
priority: medium
ordinal: 69567000
card: "namefix"
serves: "infra"
no_milestone: "docs naming cleanup, no initiative"
branch: agent/namefix
lane: next
verified: U
allow-adr: true
evidence: "git grep of the 19 old basenames leaves only cards, archive and generated files; go vet and go test -short whole repo exit 0 on the worker host; docs_hygiene no link FAIL except generated INDEX"
result: "Docs only, not verified live. Renamed 19 dated docs (18 live-rule plus night-runbook) and rewrote references; archived 16 with stubs; banners on stale history docs. Generated files regenerate at merge."
owns:
  - "backlog/doc-map.json"
  - "backlog/docs"
  - "backlog/milestones"
  - "backlog/tasks"
  - "cmd/d2bot"
  - "data/loadout"
  - "data/modevars"
  - "data/vault"
  - "docs/adr"
  - "docs/agents"
  - "docs/archive"
  - "docs/ci.md"
  - "docs/contracts"
  - "docs/deathspiral.md"
  - "docs/decisions.md"
  - "docs/design"
  - "docs/ether.md"
  - "docs/legit.md"
  - "docs/loadout.md"
  - "docs/loadout-words.md"
  - "docs/lootrules.md"
  - "docs/modevars.md"
  - "docs/plan/data"
  - "docs/probes"
  - "docs/process"
  - "docs/questboard.md"
  - "docs/research"
  - "docs/respec-driver.md"
  - "docs/town.md"
  - "docs/unlock-idreveal.md"
  - "docs/unlock-reveal.md"
  - "docs/vault.md"
  - "docs/watch.md"
  - "internal/bot"
  - "internal/bulkid"
  - "internal/cuberecipes"
  - "internal/d2"
  - "internal/d2dctl"
  - "internal/env"
  - "internal/input"
  - "internal/legit"
  - "internal/leveler"
  - "internal/loadout"
  - "internal/loadoutwords"
  - "internal/loot"
  - "internal/lootrules"
  - "internal/plandata"
  - "internal/points"
  - "internal/questboard"
  - "internal/talk"
  - "internal/task"
  - "internal/town"
  - "internal/vault"
  - "internal/vaultcube"
  - "internal/vaultkeep"
  - "internal/vaultplace"
  - "internal/vaulttabs"
  - "internal/watch"
  - "tools/backlog"
  - "tools/ci"
  - "tools/ci-env.sh"
  - "tools/darklaunch"
  - "tools/labwin.sh"
  - "tools/night.sh"
  - "tools/provingground"
  - "tools/winlab"
  - "docs/upstream"
  - "docs/epics"
  - "docs/MILESTONES.md"
  - "release/gates.json"
exclusive: []
contracts: []
updated_date: '2027-01-01 22:18'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 19 live-rule dated docs renamed and every reference rewritten
- [x] #2 16 overtaken docs archived with stubs
- [x] #3 history banners added
<!-- AC:END -->
