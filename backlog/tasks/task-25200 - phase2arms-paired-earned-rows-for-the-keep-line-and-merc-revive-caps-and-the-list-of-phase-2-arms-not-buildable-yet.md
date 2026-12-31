---
id: TASK-25200
title: 'phase2arms: paired earned rows for the keep line and merc revive caps, and the list of phase-2 arms not buildable yet'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-08T21:41:00Z'
labels:
  - bot
  - bot-fix
  - lane-lab
milestone: m-14
dependencies: []
priority: medium
ordinal: 18212000
card: "phase2arms"
branch: agent/phase2arms
lane: parked
lane_note: "owner 2026-12-26 (popup): outcome not measured: reopen when a recipe night or door bench measures its metric (live_check) within the ten-card outcome cap"
live_check: "Paired Earned rows level.fresh-andariel-b-keep / -sorc-b-keep / -b-mercrev / -sorc-b-mercrev (seeds 3700-3723, earned17.json) against their controls: deaths and game minutes to the Andariel kill, writes after start 0 on all."
verified: offline
result: "Rows level.fresh-andariel-b-keep, -sorc-b-keep, -b-mercrev, -sorc-b-mercrev (Earned, seeds 3700 to 3723 in earned17.json, existing knobs only: town.stashGoldBase/PerLvl and merc.reviveMaxPerHour/stopDeathsPerHour, defaults unchanged); tiers and setup golden updated (only 4 added rows, no existing row moved); P3, P8, P9, P10 and the mechanic-less ideas listed in docs/research/phase2-next-arms-2026-12-08.md. Not run live."
evidence: "merged to main, merge commit db3e356cf (board-close sweep 2026-12-17: status from the card and git, no new run)"
owns:
  - "tools/provingground/scenarios/levelfresh.json"
  - "tools/provingground/scenarios/tiers.json"
  - "tools/provingground/golden/setup-banked.tsv"
  - "data/seeds/heldout.d/earned17.json"
  - "docs/research/phase2-next-arms-2026-12-08.md"
exclusive: []
contracts: []
board_note: "agent/phase2arms card merged to origin/main (c54e1e5828, files in owns changed) despite status Deferred; closed by board-drift 2026-12-29 from git, not a live check"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Rows -keep and -mercrev for Paladin and Sorceress, Earned, fresh seeds 3700 to 3723, existing knobs only
- [x] #2 docs/research/phase2-next-arms-2026-12-08.md lists every other synthesis change as built, owner-gated or missing a mechanic
- [ ] #3 Paired earned runs judged (live check, not done here)
<!-- AC:END -->
