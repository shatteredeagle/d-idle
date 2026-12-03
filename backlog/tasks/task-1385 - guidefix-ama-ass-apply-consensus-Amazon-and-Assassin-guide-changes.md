---
id: TASK-1385
title: 'guidefix-ama-ass: apply consensus Amazon and Assassin guide changes'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-30T17:55:00Z'
updated_date: '2026-11-30T18:34:00Z'
labels:
  - bot
  - bot-fix
dependencies: []
priority: medium
ordinal: 653000
card: "guidefix-ama-ass"
no_milestone: "follow-up to guides-ama-ass research"
branch: agent/guidefix-ama-ass
lane: next
owns:
  - "internal/plandata/build-amazon_bow_normal30.json"
  - "internal/plandata/build-assassin_fireblast_normal30.json"
  - "internal/plandata/guidefix_amaass_test.go"
  - "docs/plan/data/build-amazon_bow_normal30.json"
  - "docs/plan/data/build-assassin_fireblast_normal30.json"
  - "tools/provingground/golden/setup-played.tsv"
exclusive: []
contracts: []
evidence: "tests TestAmazonBowNoEnergy, TestAssassinBurstOfSpeedFivePointsBy11 in internal/plandata/guidefix_amaass_test.go"
result: "APPLIED: (A2) amazon_bow_normal30 clvl 14-16 Energy 5 -> Vitality 5 (15 Energy removed; Arreat Summit, Icy Veins, Maxroll show none); (S1) assassin_fireblast_normal30 Burst of Speed (Quickness) 5 points by clvl 10 (rows 7-10 Fire Blast -> Quickness; Fire Blast stays 5 by clvl 11, Wake of Fire 20). SKIPPED: A1 javelin Lightning Bolt to Poison Javelin 17 + Charged Strike (single source IA1, Charged Strike is melee, profile has no melee path; A5 depends on it), A3 bow Dexterity (no clvl 30 split, UNVERIFIED), A4 gear, S2 (D2R only), S3 Strangling Gas/Dagger (bot lacks throw-potion action), S4 Teleport staff, S5 respec (outside clvl 30), weapon-choice and Kicksin DISAGREE/UNVERIFIED. Sources: Arreat Summit, Icy Veins, Maxroll (D2R tables, classic differences U); not verified live; verify: next runs of these classes. Tests: go test -p 1 -short -run Plan|Level|Plateau on plandata leveler combat power agency bot; TestPlanRowsMatchPlandata; skillmatrix gen.py --check. docs/classes/amazon.md line 31 still says 14-16 Energy (not owned; update with the next docs task)."
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

User decision 2026-11-30 Option A: consensus-only data changes from docs/research/guides-amazon-assassin-2026-11-30.md.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 bow table has no Energy (A2)
- [x] #2 assassin Burst of Speed 5 points by clvl 11 (S1)
- [x] #3 tests and checks pass
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Tests run and named in result: (the exact commands)
- [x] #2 Checks clean: backlog check.py, contracts check, leakcheck, ownscheck (tools/ci/check.sh)
- [x] #3 Docs of the area updated (or: no doc change needed, say why)
- [x] #4 result: line filled
- [x] #5 evidence: line names the log line, scenario or drill
- [x] #6 Live-check status stated: verified live (how), or verify: live set
<!-- DOD:END -->
