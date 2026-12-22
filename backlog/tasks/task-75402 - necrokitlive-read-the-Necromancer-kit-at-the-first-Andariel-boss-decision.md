---
id: TASK-75402
title: 'necrokitlive: read the Necromancer kit at the first Andariel boss decision'
status: Proposed
assignee:
  - live-agent
created_date: '2026-12-22T18:11:00Z'
labels:
  - ops
  - drill
  - lane-lab
dependencies:
  - TASK-75389
priority: medium
ordinal: 69232000
card: "necrokitlive"
no_milestone: "worker card: no initiative milestone fits the branch prefix"
branch: agent/necrokitread
lane: next
verify: live
verified: U
result: "not started: card only"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "earned arm level.fresh-andariel-necro-b, seeds 2860-2863 as registered in data/seeds/heldout.d/necroearned.json, shipping engine, after necrogate (TASK-75389) is merged: first boss decision line shows potions and antidotes above 0, writes after start 0"
controls: "same pin (the shipping engine pin of release/fork-pins.json, record the 8-char commit in RUN.txt), same engine as the necrogate arms; no knobs (the row trigger knobs of level.fresh-andariel-necro-b only, nothing added); fresh hero, zero setup writes, writes after start 0; registered seeds 2860-2863 only (data/seeds/heldout.d/necroearned.json, key necro-b, spares 2864 2865 in order for a VOID run); hidden instances, nice 19, one arm per slot; control = the pre-necrogate reading of the same four seeds in docs/probes/necrogate-2026-12-22.md; judge = bot.log boss decision lines plus runner results.json"
owns:
  - "tools/probes/necrokitlive.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: card necrogate (TASK-75389) raises the Necromancer Andariel kit rows in internal/boss/encounters.json; the probe docs/probes/necrogate-2026-12-22.md read an empty kit at the door (potions 0 antidotes 0 in 6 of 18 decisions of arm 2863). Done when: the kit at the FIRST Andariel boss decision of each arm is recorded after the necrogate merge.

What to read (log line V: internal/boss/run.go:157-166 logs `boss decision boss=Andariel kind=.. reason=.. bossLife=.. heroLife=.. potions=<n> antidotes=<n> trips=<n>`): in each arm's bot.log take the FIRST `"msg":"boss decision"` line with boss Andariel and write potions, antidotes, bossLife, heroLife and trips. Merc and gold are not on that line (U; no field in run.go:166): read them from the nearest preceding `"msg":"zone entry"` line (internal/bot/lifelog.go:50 logs the hero terms; the probe read gold and merc there, V in the probe, which fields exactly is U until read) and from the town-visit lines before the stage.

Row and seeds (V): row `level.fresh-andariel-necro-b` (tools/provingground/scenarios/levelfresh.json:1239), seeds 2860 2861 2862 2863 as registered in data/seeds/heldout.d/necroearned.json key necro-b (spares 2864 2865, in order, only for a VOID run). Run it through the existing andyrecert style drain (docs/probes/andyrecert-runbook.md); do not register new seeds.

Pass: for every non-VOID arm that reaches Andariel (a boss decision line exists), the first line shows potions above 0 AND antidotes above 0, each run labelled Earned with `writes after start: 0`; report also the lowest bossLife at a retreat line. Fail: any such arm with potions 0 or antidotes 0 at its first decision (name the arm and what the town visit before it bought). An arm with no boss decision line (2861 held on the supply gate in the probe) is reported as NO DECISION with the board hold text; it is neither pass nor fail of the kit. Kills are not the pass line (the probe says the kit alone is not claimed to kill, U).

Controls: same pin, no knobs, fresh hero, registered seeds. Compare against the probe's pre-change numbers (control). A cheated or setup-written arm is mechanics evidence only. Not started until TASK-75389 is merged.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Read the kit at the first Andariel boss decision of each arm and record it in tools/probes/necrokitlive.md
- [ ] #2 Live check: earned arm level.fresh-andariel-necro-b, seeds 2860-2863 as registered in data/seeds/heldout.d/necroearned.json, shipping engine, after necrogate (TASK-75389) is merged: first boss decision line shows potions and antidotes above 0, writes after start 0 (live check)
<!-- AC:END -->
