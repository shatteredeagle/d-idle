---
id: TASK-76376
title: 'revcards: cards for the phased decision-tree review plan'
status: Done
assignee:
  - credit-runner
created_date: '2027-01-01T22:03:00Z'
labels:
  - docs
  - chore
  - lane-ops
dependencies: []
priority: medium
ordinal: 69603000
card: "revcards"
serves: "infra"
no_milestone: "decision-tree review 2027-01-02, owner decisions 2027-01-03"
branch: agent/revcards
lane: now
verify_by:
  - "none"
evidence: "2027-01-03 python3 -I tools/backlog/check.py: 0 findings; tools/preflight-local.sh ownscheck ok, hygiene ok"
result: "36 Proposed cards created on branch agent/revcards (Phase 0 17, Phase 1 7, Phase 2 7, Phase 3 5); python3 -I tools/backlog/check.py 0 findings; cards only, no code; not verified live (nothing to verify)"
verified: offline
owns:
  - "backlog/tasks/task-76268 - pairrace-pair.sh-runs-of-the-same-d2d-binary-diverge-at-command-index-6-labels-status-at-tick-0-against-step-3-at-tick-3-so-the-pair-exits-1-on-any-binary.md"
  - "backlog/tasks/task-76336 - dtgolden-commit-the-effective-lines-golden-and-resolved-effcfg-values.md"
  - "backlog/tasks/task-76338 - dtlog-safety-input-logging-at-the-safety-seam.md"
  - "backlog/tasks/task-76349 - dtbudget-gate-failing-ratchet-in-hygiene-credit-rewrite-outcome-cap-exemption.md"
  - "backlog/tasks/task-76347 - dtbudget-count-the-four-counters-and-decision-budget.json-baseline.md"
  - "backlog/tasks/task-76352 - dtmove-guard-split-out-the-guard-filters.md"
  - "backlog/tasks/task-76353 - dtmove-bosslife-split-out-the-boss-life-lines.md"
  - "backlog/tasks/task-76357 - dtdead-m1-delete-dead-stock-of-leave-the-field-M1.md"
  - "backlog/tasks/task-76356 - dtarchtags-tag-decision-files-in-lanes.tsv-ownscheck-decision-and-arch-ok.md"
  - "backlog/tasks/task-76362 - dtdead-m6-delete-dead-stock-of-what-to-do-next-M6.md"
  - "backlog/tasks/task-76335 - dtpairrows-list-the-pairable-rows-six-same-binary-runs-per-class.md"
  - "backlog/tasks/task-76361 - dtdead-m5-delete-dead-stock-of-gear-and-shopping-M5.md"
  - "backlog/tasks/task-76341 - dtlog-bossstart-input-logging-at-the-bossstart-seam.md"
  - "backlog/tasks/task-76350 - dtcharter-architecture-owner-charter-and-the-decision-file-tag-list.md"
  - "backlog/tasks/task-76359 - dtdead-m3-delete-dead-stock-of-fight-flee-potion-M3.md"
  - "backlog/tasks/task-76368 - dtown-bossstart-one-boss-start-verdict-refusal-as-a-value-Andariel.md"
  - "backlog/tasks/task-76345 - dtbaseline-promote-the-R4-scanner-to-the-standing-panel-freeze-the-baseline.md"
  - "backlog/tasks/task-76374 - dtstaged-ladder-the-survival-ladder-stays-on-during-a-staged-boss-fight.md"
  - "backlog/tasks/task-76373 - dtown-build-one-table-answer-and-one-spend-executor.md"
  - "backlog/tasks/task-76369 - dtown-merc-one-revive-verdict-merc.ShouldRevive-9-bars-to-1.md"
  - "backlog/tasks/task-76355 - dtmove-mercwire-split-out-mercwire-for-hero.md"
  - "backlog/tasks/task-76367 - dtown-survival-one-survival-verdict-Fighter.safety-owner-rewrite-stages-to-0.md"
  - "backlog/tasks/task-76371 - dtown-gear-one-comparator-and-one-vendor-upgrade-buyer.md"
  - "backlog/tasks/task-76340 - dtlog-merc-input-logging-at-the-merc-seam.md"
  - "backlog/tasks/task-76364 - dtown-facts-one-owner-of-facts-healing-count-wealth-has-portal-home-reach-merc-state.md"
  - "backlog/tasks/task-76358 - dtdead-m2-delete-dead-stock-of-the-town-trip-M2.md"
  - "backlog/tasks/task-76351 - dtdecpages-the-seven-decision-pages-from-the-maps-owner-function-data-place-counts.md"
  - "backlog/tasks/task-76339 - dtlog-trip-input-logging-at-the-trip-seam.md"
  - "backlog/tasks/task-76360 - dtdead-m4-delete-dead-stock-of-the-mercenary-M4.md"
  - "backlog/tasks/task-76354 - dtmove-chores-split-out-choresDue.md"
  - "backlog/tasks/task-76370 - dtvendor-reserve-vendor-gear-reserve-measured-on-pack-plus-stash-gold.md"
  - "backlog/tasks/task-76363 - dtdead-m7-delete-dead-stock-of-character-building-M7.md"
  - "backlog/tasks/task-76365 - dttrip-rule-trip-rule-from-the-2026-12-17-rule-replay-plus-one-arm-group.md"
  - "backlog/tasks/task-76343 - dtcorpus-one-arm-round-on-the-logging-build-collect-the-input-corpus.md"
  - "backlog/tasks/task-76372 - dtdark-rows-enable-or-delete-every-dark-and-by_design-row-by-one-date.md"
  - "backlog/tasks/task-76366 - dtown-trip-one-supply-trip-verdict-13-implementations-to-1.md"
  - "backlog/tasks/task-76375 - dtlabprod-measured-runs-use-the-product-configuration-re-baseline.md"
exclusive: []
contracts: []
updated_date: '2027-01-01 22:52'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Carrier card for branch agent/revcards: its owns lists every dt* card file. Source: systemic decision-tree review 2027-01-02, owner decisions 2027-01-03. Cards only, no code.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 36 cards dt* created as Proposed (Phase 0 17, Phase 1 7, Phase 2 7, Phase 3 5) with owns, dependencies, lane label and verify-by
- [x] #2 python3 -I tools/backlog/check.py reports 0 findings
<!-- AC:END -->
