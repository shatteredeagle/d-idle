---
id: TASK-75100
title: 'evsorc3007: record the first earned Sorceress Andariel kill (dmgunits control 3007)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-18T23:00:00Z'
labels:
  - docs
  - research
  - lane-ops
milestone: m-14
dependencies: []
priority: high
ordinal: 69031000
card: "evsorc3007"
branch: agent/evsorc3007
lane: now
verified: U
owns:
  - "docs/probes/earned-andariel-sorc3007-2026-12-18.md"
exclusive: []
contracts: []
result: "merged, not verified live beyond the lab run"
evidence: "offline read of results.json, ledger.jsonl and the zstd bot.log of the run dir; git merge-base checks"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
lane-lab report 2026-12-18 ~18:00: Sorceress control row level.fresh-andariel-sorc-b seed 3007 (dmgunits control, row defaults, no knobs, tree nightY pin 2e7fd71c3, engine line e882f88b) killed Andariel: GREEN, boss_killed (combat kill boss=true class=156 last_skill=Fire Ball, path=board), writes after start 0, ledger setup EARNED, virtual_min 2150.5, wall 10770 s (speedup 12.0x). Record docs/probes/earned-andariel-sorc3007-2026-12-18.md in the style of docs/probes/earned-andariel-f6140-2026-12-18.md: offline reading of the run dir (night-2026-12-18-L/DMGSORC/level.fresh-andariel-sorc-b-3007/out/: results.json, ledger.jsonl; bot.log and journal are zstd-compressed .zst: read with zstd -dc streaming, never extract the whole file to disk), label_basis, setup (pin, NIGHT_CFG, knobs none, seed registered in data/seeds/heldout.d/dmgunits.json, NOT in the andyrecert G1 register: say what that means for G1 counting), the kill (area, merc, kit, clvl, deaths, Andariel attempts before the kill), what pin it lacks (no portalfix before? check: pin 2e7fd71c3 has portalfix, nopotion, corpsebook, replanboard, softleave; lacks corpseorder, deathholdfarm, guardone), caveats (one run; a control row of a treatment pair whose partner never started). Docs only; V/U tags; no home paths in the doc (say 'the lab night dirs').
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 evidence doc with run label basis, kill facts and caveats
<!-- AC:END -->
