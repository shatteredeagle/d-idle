---
id: TASK-75537
title: >-
  gsmanafile: embedded internal/gearscore/manadata.json with mana regen and mana
  potion restore data, source-tagged, loader errors naming the table or class
status: Done
assignee:
  - credit-runner
created_date: '2026-12-23T11:06:00Z'
updated_date: '2026-12-23T12:54:00Z'
labels:
  - bot
  - feature
  - lane-hero
dependencies: []
priority: medium
ordinal: 69292000
card: "gsmanafile"
no_milestone: "data gap of the gswire study (ManaModel), from docs/probes/gsmanadata-study-2026-12-23.md"
branch: agent/gsmanafile2
lane: next
verify: live
verified: offline
evidence: "go test -short CI-equivalent and normal, go vet, GOOS=windows go vet, effcfg --app --check 91c76e41246d; verified offline 2026-12-25 (verifysprint): go test -p 1 -short -count=1 ./internal/gearscore ok on origin/main tree; internal/gearscore/manadata.json present; merge 74e06a629d"
result: "merged, not verified live. internal/gearscore/manadata.json (go:embed) + manadata.go loader + tests: regen rule (ManaRegen 120, 25 fps), potion tiers mp1..mp5 (20/40/80/150/250 over 128 frames), class potion factors (x1.5 Ama/Pal/Ass, x2 Sor/Nec/Dru, x1 Bar); every row tagged S (none V: no table file was read; none U); outside the hashed config (effcfg --app --check 91c76e41246d unchanged). Loader errors name the table and class/tier, no defaults. NOTE for the PotionMana gap: ManaModel.PotionMana(class) in derive_mana.go has no tier parameter; the adapter must pick the tier (belt spec) and call ManaData.PotionMana(class, tier), or the interface gains a tier argument (card gscombine owns derive_mana.go; not changed here). The study doc docs/probes/gsmanadata-study-2026-12-23.md was not on origin/main when this ran; read from another worktree."
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "n/a offline: the ManaModel adapter of gswire reads it and errors naming the table when a row is missing"
started: 2026-12-23
owns:
  - "internal/gearscore/manadata.json"
  - "internal/gearscore/manadata.go"
  - "internal/gearscore/manadata_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Coordinator order 2026-12-23. Source: docs/probes/gsmanadata-study-2026-12-23.md (V/S tags there rely on prior traces: the worker read neither the MPQs nor the disassembly). Natural regen exists as code in internal/resource/manamodel.go ManaPerSec; the data file is for the potion amounts and class factors the ManaModel needs. internal/agency/caps.go ManaCfg is a second unrelated mana model: do not touch. Start only after card gsmanadata (the study doc) is on main (text link).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 internal/gearscore/manadata.json embedded (go:embed), schema as in the study doc docs/probes/gsmanadata-study-2026-12-23.md (committed by card gsmanadata): per class the potion factor and per potion tier mp1..mp5 flat restore and frames (20/40/80/150/250 over 128 frames), natural regen rule (max(maxMana*256/3000, 1) per frame at 25 fps, ManaRegen 120 column); EVERY row carries a source tag: V only if checked against a table file, S for the disassembly-doc or trace-derived values (class potion factors, ManaRegen 120), U where not
- [x] #2 a loader (manadata.go) returns an error naming the table and the class or tier for a missing row, never a default; tests on two classes (a x2 class and a x1 class); the data is outside the hashed config (confirm with effcfg --app --check: no move); the PotionMana tier-parameter gap is written as a note in the card result (derive_mana.go PotionMana has no tier parameter)
- [x] #3 Live check: n/a offline: the ManaModel adapter of gswire reads it and errors naming the table when a row is missing (live check)
<!-- AC:END -->
