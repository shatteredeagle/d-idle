---
id: TASK-75449
title: 'earnedkitarm: earned-kit arm of the Andariel door bench'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-22T21:31:00Z'
labels:
  - bot
  - probe
  - lane-lab
dependencies: []
priority: medium
ordinal: 69246000
card: "earnedkitarm"
no_milestone: "doorwins (TASK-75447) lane-lab arm text"
branch: agent/labtexts
lane: next
verify: live
verified: U
result: "not started: card only"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "lane-lab: doorbench earned-kit vs baseline on seeds 7500-7509 and 7700-7729, read at the boss decision line"
controls: "1 claim: an earned kit (real supply path, no stage writes) is the lever at the Andariel door for the Sorceress | 2 measured event: first Andariel fight ends (boss_killed_or_death), else VOID; kit count at the boss decision line | 3 hero: sorc-earned-before-andariel-2730 clone, Paladin 2628 not needed here; potions-high is a CHEATED bench-only ceiling | 4 kit: earned-kit arm zero stage writes | 5 seeds: 7500-7509 plus 7700-7729, same seeds both arms, registered first | 6 code: one pinned engine and bot commit, one switch per arm | 7 clock: virtual minutes, wall only a VOID cap, nice 19, slot admission | 8 judge: doorbench results.tsv, no hand stop | 9 can fail: earned-kit can read worse than baseline | 10 decision rule: lever if >= 8 more pairs won than lost at n=30 and >= 12 first-fight wins; not CFG"
owns:
  - "docs/probes/earnedkitarm-2026-12-22.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Text for lane-lab. Tags: V verified (read in the repo), S secondary, U unverified; nothing here ran. Not CFG: this card moves no knob and changes no default; the earned-kit arm reads what the merged cards already do. NO play evidence from CHEATED rows: potions-high and any stage-write row are a bench-only ceiling. Relates to TASK-75447 (doorwins, branch agent/doorwins, not in this tree).

Source: V `git show agent/doorwins:"docs/probes/doorwins-2026-12-22.md"` and TASK-75447. Grid (V, ~/.cache/tick/ready/door-grid-partial.md, n=10 on seeds 7500-7509): Sorceress earned 2730 baseline 2/10, drink-early 3/10, potions-high (CHEATED) 9/10 with 7 pairs only in the variant and 0 only in baseline; Paladin 2628 control 10/10. Open question: does an EARNED Sorceress get a kit near potions-high through the real supply path.

DEPENDENCY (V: read tools/provingground/doorbench.sh and data/doorbench/variants.json on main): variants.json has baseline, fireball, nova, potions-low, potions-high, merc-on, merc-off, retreat-on, retreat-off, drink-early, stage-line-35, stage-line-60 and NO earned-kit variant. The bench starts at the door and a variant is knobs, a build or stage writes; none of those can make the hero buy a kit through the real town and supply path without writes. Do not invent a variant name. Dependency card text for the lab lane (owns data/doorbench/variants.json and tools/provingground/doorbench.py; the doorwins note says it needs the CFG chain manasupply, slsmall-town, census3h, drustartband-hero merged first): "doorbench earned-kit variant: the run starts the same earned before_andariel 2730 snapshot one town visit before the door (or runs the real pre-boss shopping step with the snapshot purse), no stage writes, so the kit is whatever the supply path buys; the driver logs the belt and pack potion counts at the boss decision line; seed_block doorwins-30 plus baseline; classes Sorceress." Until that variant exists, lane-lab runs nothing here.

Run text once the variant exists (hero key sorc-earned-before-andariel-2730, class Sorceress):
1. Seeds: 7500-7509 (block baseline of data/seeds/heldout.d/doorbench.json) plus 7700-7729 (data/seeds/heldout.d/doorwins.json on agent/doorwins, registered_before_any_run true; have it on the branch you run from before any run, the driver exits 2 on an unregistered seed). 40 seeds per arm, same seeds for both arms (matched pairs).
2. One switch per arm: arm A baseline (control, no switch), arm B earned-kit (the only difference). Optional third arm potions-high, CHEATED ceiling, same seeds, only to size the effect. Pin: PG_D2D_BIN a build of the pin in release/fork-pins.json, one bot commit for all arms, recorded in RUN.txt.
3. Commands, from the repo root, through the agent runner:
   `tools/agentrun.sh <agent> --ttl SECS -- env DB_OUT=$HOME/.cache/doorbench-kit DB_PAR=4 tools/provingground/doorbench.sh batch --keys sorc-earned-before-andariel-2730=Sorceress --variants baseline,earned-kit --seeds 40`
   Then `tools/provingground/doorbench.sh summary --json`. U: `--seeds N` takes the first N seeds of the variant's seed block; run `doorbench.sh plan` first and check the 40 seeds are listed (a block with only 10 needs the doorwins block named in the variant row). Check admission and the owner's window rules first (docs/process/worker-capacity.md); nice 19.
4. Read: first-fight win (end killed on the first Andariel fight, from results.tsv), mean life lost percent, matched pairs (wins only in earned-kit, only in baseline, both, neither), and the kit count (healing, mana, antidote potions in belt and pack) at the boss decision line of each run log. A run with no judged result is void: rerun, not a miss.
5. Decision rule (written before the run; V from the doorwins note): earned-kit is the lever if it wins at least 8 more pairs than it loses at n=30 (the 7700-7729 seeds) AND reads 12 or more first-fight wins out of 30. The 7500-7509 seeds are direction only. If it fails, the kit is not the lever and drink-early and retreat get their own 30; no gate level, no antidote field, no andarielGateFromPlan change (slgate-none stays, owner 2026-12-22).
6. Can fail: the earned-kit arm can read worse than baseline; a stage write in the earned-kit arm makes it CHEATED and it never counts.

Report: table plus tip, run ids, engine pin.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Dependency met first: an earned-kit variant exists in doorbench (see Dependency in the description); if not, nothing runs and the result says so
- [ ] #2 Both arms run on 40 matched seeds; table of first-fight wins, matched pairs, life lost percent and kit count at the boss decision is in docs/probes/earnedkitarm-2026-12-22.md; decision rule applied as written
- [ ] #3 Live check: lane-lab: doorbench earned-kit vs baseline on seeds 7500-7509 and 7700-7729, read at the boss decision line (live check)
<!-- AC:END -->
