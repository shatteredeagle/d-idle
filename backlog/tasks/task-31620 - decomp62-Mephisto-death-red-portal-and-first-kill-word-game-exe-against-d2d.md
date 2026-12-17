---
id: TASK-31620
title: 'decomp62: Mephisto death, the red portal and the first-kill word, game.exe against d2d and the bot'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-10T20:00:00Z'
updated_date: '2026-12-10T20:00:00Z'
labels:
  - d2d
  - d2d-measure
  - lane-decomp
milestone: m-18
dependencies: []
priority: medium
ordinal: 31620000
card: "decomp62"
branch: agent/decomp62
lane: next
verified: offline
controls: "free: docs only; emulator run of game.exe code, no game run"
result: "Mephisto's death hook, the hellgate (red portal) and its use run from game.exe's real entries under the emulator (V run): the first-kill word 0x16 bits 0, 11 and 13 change only for a killer without bit 0 (per difficulty); a repeat kill still opens the portal; a new game opens it at once for a hero with bit 0 (join). d2d agrees on every rule run here except the record state 6 and the co-op bit 14; no PR candidate. Bot findings: the portal is NOT lost on leaving the game, and modeAttacking2 = 6 is the Block mode. Offline, not verified live."
owns:
  - "docs/research/decomp62-mephisto-portal-2026-12-10.md"
  - "docs/research/data/decomp62-mephisto-run.txt"
  - "docs/research/data/decomp62-guardian-join.txt"
  - "tools/emu/d62_mephisto_death.py"
  - "tools/emu/d62_run.sh"
exclusive: []
contracts: []
evidence: "merged on origin/main, commit 5b200690d (Merge agent/decomp62: Merge branch 'main' into decomp62); closed by the stale-claim sweep, nothing re-run"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the owner made the Act 3 to Act 4 hop automatic; the bot's notes say the red portal exists only in the game of the kill. Done when: the death hook, the portal's life and who may enter are traced from game.exe's own code, compared with d2d and the bot, and the findings are in the repo.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Q1.. answered with addresses and tags, oracle started at the real entries
- [x] #2 deviations D1.. and bot findings B1.. listed, PR candidate verdict given
- [x] #3 drill recipe for the fork verbs and matrix cell updates written
<!-- AC:END -->
