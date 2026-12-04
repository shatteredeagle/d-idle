---
id: TASK-1675
title: 'engagemeasure: engagement fix before/after on the Mac lab (card engagefix)'
status: Done
assignee:
  - live-agent
created_date: '2026-12-04T22:00:00Z'
updated_date: '2026-12-04T21:23:00Z'
labels:
  - bot
  - probe
milestone: m-17
dependencies: []
priority: high
ordinal: 745000
card: "engagemeasure"
branch: agent/engagemeasure
lane: now
evidence: docs/probes/engagement-measure-2026-12-04.md
verified: live
result: "Verified live on the Mac lab (32 main runs plus 56 knob-off runs, all GREEN, writes after start 0, tier kit read back as worn): by the written rule no improvement is claimed. The fix cuts target switches by two thirds in both classes and the Sorceress fights ending with hostiles left from 16.8 to 4.3 percent, but the time to the 10th kill is not shorter (Paladin 51.8 to 56.4 s, Sorceress 55.5 to 70.4 s) and Sorceress drops rise (requeues). Bisect: the commit profile block is the whole effect and the cost; holdEngaged helps the Sorceress; the yield rounds and melee back-off are not exercised by this row. Direction only (CHEATED/IMPOSSIBLE setup). Harness findings in the doc section 5."
controls: "claim: direction only, setup rows CHEATED/IMPOSSIBLE | event: 8 virtual min, no death | hero: played clone, level 10 written, Paladin/T10 and Sorceress/T10 kit worn (read back, worn_start_ok), 2000 gold, belt 4 hp1, 8 Fallen + 2 Shamans | gear: fixed tier kit only | seeds: 800-807 key engagement, n 8 per cell | code: main 30fc623f8 + maclab + fighttrace, after = + engagefix cedbad417, one factor; engine sha 1b55cc76b8b5 equal | clock: virtual, pace 11-32x, M4 shared | judge: runner GREEN + no_writes | can fail: U | rule: engagefix section 4, applied unchanged"
owns:
  - "docs/probes/engagement-measure-2026-12-04.md"
exclusive: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Run the before/after measurement that card engagefix wrote and could not run (its probe doc section 4, decision rule written first), on the Mac lab. Done when the per-class table, the rule applied and, for each metric that got worse, the knob-off arm are in the probe doc.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Arms built and controls listed
- [x] #2 32 runs judged by the runner, writes after start 0
- [x] #3 Per-class table and the written decision rule applied
- [x] #4 Knob-off arms for the metrics that got worse
<!-- AC:END -->
