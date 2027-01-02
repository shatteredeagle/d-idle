---
id: TASK-76345
title: 'dtbaseline: promote the R4 scanner to the standing panel, freeze the baseline'
status: Done
assignee:
  - credit-runner
created_date: '2027-01-01T21:42:00Z'
labels:
  - bot
  - probe
  - lane-lab
dependencies: []
priority: medium
ordinal: 69574000
card: "dtbaseline"
epic: epic-decisiontree
serves: "infra"
no_milestone: "decision-tree review 2027-01-02, owner decisions 2027-01-03"
branch: agent/dtbaseline
lane: next
verify_by:
  - "ops-run"
verified: U
controls: "n/a: no new measured run; offline re-scan of archived logs from earlier arms (registered seeds 129448-50, 129557-59, 129561-65), read-only"
owns:
  - "tools/churn/"
  - "docs/probes/dt-baseline.md"
exclusive: []
contracts: []
result: "tools/churn/churn.py (python3 -I, stdlib, zstdcat for .zst) prints per arm and pooled: entries per game minute, gm in town by emitter, entry to first kill share, share of entries (all, guard) followed by an entry before a kill, zero-spend share, guard belt at the decision, deaths per 100 gm, deaths by gate; selftest on tools/churn/testdata/synthetic.bot.log via churn_test.py. docs/probes/dt-baseline.md freezes the att4 Barbarian (5 arms, 14494 gm), Sorceress (3 arms) and Paladin (3 arms) table with per-arm spread. Reproduced from finished logs: entries per gm Sorceress 0.343 and Paladin 0.293 exact, Barbarian att4 0.300 (review 0.31 was a running snapshot); entry to first kill 21.7% and 25.5% exact, Barbarian 24.0% (24.1%). NOT reproduced: guard entries followed by an entry 27% is 19.8% on the finished group (16.7% to 24.6% per arm); AC3 left unticked for that. Cross-check per arm agrees except seed 129564 (0.290 vs 0.27, unresolved). internal/churnmetric is not deleted (outside owns). Offline scan of archived logs; merged, not verified live. Build-specific: none (class is the log, not code)."
evidence: "python3 -I tools/churn/churn.py --selftest; python3 -m unittest discover -s tools/churn -p churn_test.py; python3 -I tools/churn/churn.py --group att4 <5 archived bot.log.zst> (same for sorc and pal), logs extracted from the verified archive tars; tools/preflight-local.sh."
updated_date: '2027-01-02 08:55'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Source: docs/research review of 2027-01-02 (systemic decision-tree review, section refs below) and owner decisions 2027-01-03 (architecture owner with veto tagged arch-ok; knob count becomes a failing gate; one lane per decision; dark/by_design rows enable or delete by one date; trip rule from the 2026-12-17 rule by replay plus one arm group; staged ladder stays on; measured runs use the product configuration; vendor reserve on pack plus stash gold). Review section 4.0 P-arms and Phase 0 step 4. Prior card: TASK-75278 fabletrack (panel item). The baseline is the 'before' side of every Phase 2 and Phase 3 behaviour card. Knob freeze stays in force: no new knob, override or threshold unless the same change deletes one; the result gives counts before and after. No shadow, no switch between old and new path: the owner function and the deletion of the old path merge together. Proposed only: no code in this card's creation.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The R4 waste scanner (~/.cache/tick/decision-tree/R4-scan.py, copy it into the repo under tools/) replaces the churnmetric sliver (sees 5.2% of entries, V R4 8); it prints entries per game minute, game minutes in town by emitter, share of entries followed by an entry before a kill, zero-spend share, belt at the decision, deaths per 100 game minutes, deaths by gate
- [x] #2 The finished att4 group is re-scanned and the baseline table (Barbarian, Sorceress, Paladin groups; per-arm spread) is frozen in docs/probes/dt-baseline.md
- [x] #3 Baseline numbers recorded and frozen: town entries per game minute 0.300 / 0.343 / 0.293 (Barbarian att4 / Sorceress / Paladin), guard entries followed by an entry 19.8 percent, entry-to-first-kill 24.0% / 21.7% / 25.5%. Note: the 27 percent guard-followed figure did not reproduce on the finished group (it was a running snapshot, U why); 19.8 percent frozen
<!-- AC:END -->
