---
id: TASK-75791
title: 'paldoorproof: paired Paladin Andariel proof of pullMinPotions 6 vs 1 on level.fresh-andariel-b-palrepl, fresh seeds (lab)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-25T16:40:00Z'
labels:
  - bot
  - d2d-measure
  - lane-lab
dependencies: []
priority: medium
ordinal: 69381000
card: "paldoorproof"
no_milestone: "paldoor TASK-75595 proof, coordinator request 2026-12-25"
branch: agent/paldoorproof
lane: next
partial: true
partial_reason: "card only, nothing run yet"
result: "seeds registered, no run yet: control 6741 6742 6743 (tree fb741989af), treatment 6744 6745 6746 (tree 9c73a3a704), data/seeds/heldout.d/paldoorproof.json; offline only, not verified live"
evidence: "python3 -I data/seeds/check.py rc 0; go test -count=1 -p 1 ./internal/scenario ok; unspent proof: absent from data/seeds, git grep of main, git log --all -G (one hit is a tick counter in a d2d trace), andyrecert and tick cache names, all worktrees"
verified: U
controls: TODO
owns:
  - "docs/probes/paldoorproof-2026-12-25.md"
  - "data/seeds/heldout.d/paldoorproof.json"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Source: coordinator, paldoor (pullMinPotions 6 to 1, main a4a76b34e6). pullMinPotions is Encounter DATA in internal/boss (field PullMinPotions, encounter.go:129), not a bot knob: the only override block (EncModes.Hardcore / EncOverride, encmodes.go) applies to hardcore mode only, so the CONTROL (6) cannot be set through D2SCEN_KNOBS. Control = the same code tree one merge earlier: first parent of the paldoor merge (fb741989af = 9c73a3a704^1, main without paldoor) versus treatment = the merge 9c73a3a704 (tip a4a76b34e6 or later if the only difference stays paldoor). Same row level.fresh-andariel-b-palrepl, same engine pin, 3 fresh seeds registered by a worker before any run (checked against every data/seeds register and the run caches), each seed run once per arm so the control pair reuses the same seed numbers on its own tree (a seed spent by the control arm is spent for the treatment: Earned labels need one run per seed, so the pairing needs 6 distinct seeds: 3 for the control tree, 3 for the treatment tree), Earned, writes after start 0, sidecar on (the control pin fb741989af and the treatment pin 9c73a3a704 both contain the sidecar fix ff797a3a55; the diff between them is the one-line pullMinPotions 6 to 1 change in internal/boss/encounters.json plus its tests). Read per arm: Andariel kill yes or no, vmin to kill, deaths per Andariel run, healing potions at the pull, invariant lines.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 6 fresh registered seeds (3 control tree, 3 treatment tree) and both pins recorded in ARM.txt; Earned, writes after start 0
- [ ] #2 Per arm: Andariel kill, vmin, deaths, potions at the pull, invariant lines; one verdict line; no default flips
<!-- AC:END -->
