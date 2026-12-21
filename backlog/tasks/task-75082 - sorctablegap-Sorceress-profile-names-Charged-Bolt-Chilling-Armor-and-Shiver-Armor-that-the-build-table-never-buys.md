---
id: TASK-75082
title: >-
  sorctablegap: Sorceress profile names Charged Bolt, Chilling Armor and Shiver
  Armor that the build table never buys
status: Done
assignee:
  - credit-runner
created_date: '2026-12-18T20:06:00Z'
updated_date: '2026-12-19T04:01:00Z'
labels:
  - bot
  - research
  - lane-bot
milestone: m-21
dependencies: []
priority: medium
ordinal: 69028000
card: "sorctablegap"
branch: agent/sorctablegap
lane: next
verified: offline
result: "Closed 2026-12-20 (cleanup TASK-75229): docs-only verdicts; its follow-up (drop the armor rows) is card sorcarmordrop 75097, merged. Original result: docs only, not verified live. Verdicts: Charged Bolt keep (inert fallback on the fire profile, reword gap note); Shiver Armor and Chilling Armor drop the profile rows (dead in all 17 Sorceress tables). Follow-up card text in the doc."
evidence: "files read: internal/combat/{barbshouts_test,tablecover_test,classdata,skills,resource,fighter,castlog}.go, classdata/profiles.json, internal/plandata/build-sorceress_*.json and sololeveling_sorceress_*.json, internal/leveler/build.go, docs/research/{sk-armor-trace,sorc-firebolt-vs-chargedbolt-2026-12-17}.md, docs/probes/sorceress-deaths-2026-12-18.md; cleanup 2026-12-20: docs/probes/sorc-table-gap-2026-12-18.md present on origin/main (checked 2026-12-20); merge 6a2e6890a3 (agent/sorctablegap)"
owns:
  - "docs/probes/sorc-table-gap-2026-12-18.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From lane-bot's tablecover finding (TASK-1655, knownTableGaps in internal/combat/barbshouts_test.go): for the Sorceress the combat profile names Charged Bolt, Chilling Armor and Shiver Armor but the build table (plan data) never buys them (reasons tagged U; the two armors share a state group with Frozen Armor, which the table buys). Analysis first, no behaviour change: for each of the three say whether the skill is learned some other way (Charged Bolt is a clvl 1-ish starter skill; sorcattack keepPrimary relied on it: 62-84% of attacks in the GK runs), whether the profile row is dead code or live, and what changes if the row is dropped or the table buys it (expected effect on the earned runs, risk). Recommend one of: drop the profile row, buy it in the table (plandata, the build is data not Go), or keep and explain. Docs only; the change itself is a follow-up card. Build-flexibility rules in AGENTS.md apply.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 per-skill verdict with file:line and a recommendation
<!-- AC:END -->
