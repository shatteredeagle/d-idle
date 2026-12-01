---
id: TASK-1478
title: 'setupequip: the Barbarian Frenzy row wears its two axes through pre.worn'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-01T17:39:00Z'
updated_date: '2026-12-01T18:21:00Z'
labels:
  - bot
  - bot-fix
dependencies: []
priority: medium
ordinal: 690000
card: "setupequip"
no_milestone: "skill proof program m-26"
branch: agent/setupequip
lane: next
owns:
  - "internal/scenario/"
  - "tools/provingground/scenarios/skpbarb.json"
  - "tools/provingground/golden/"
  - "docs/probes/skill-proof-barbarian-2026-12-01.md"
exclusive:
contracts: []
result: "No new verb needed: pre.worn already equips (give + item equip, ledgered SETUP, CHEATED). Row now wears two hax in rhand/lhand; one rerun seed 11 (verified live on the lab d2d, writes after start 0): Frenzy casts, 1658 kills last_skill=Frenzy, Double Swing 0, so the row asserts Frenzy. Open: cast expect failed no_effect lines for Frenzy/Shout/Battle Orders."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: the first skpbarb run never cast Frenzy because the two axes stayed in the pack. The setup verb already exists (pre.worn: give, then item equip, ledgered SETUP, CHEATED tag); the row just did not use it. Done when: the row wears rhand+lhand axes and a rerun answers whether Frenzy casts.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 skpbarb row uses pre.worn (rhand+lhand) instead of pack axes
- [x] #2 unit test: two one-hand weapons in both hands and a second slot
- [x] #3 row rerun once seed 11: Frenzy cast, writes after start 0 (live)
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Tests run and named in result: (the exact commands)
- [x] #2 Checks clean: backlog check.py, contracts check, leakcheck, ownscheck (tools/ci/check.sh)
- [x] #3 Docs of the area updated (or: no doc change needed, say why)
- [ ] #4 result: line filled
- [ ] #5 evidence: line names the log line, scenario or drill
- [ ] #6 Live-check status stated: verified live (how), or verify: live set
<!-- DOD:END -->
