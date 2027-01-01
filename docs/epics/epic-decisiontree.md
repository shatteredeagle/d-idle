# epic-decisiontree: one owner per bot decision, deletion first, governance that prevents drift

> status: OPEN epic, written 2027-01-03 (owner order 2027-01-02/03: "as deep as possible ... find the systemic root and fix upwards"). PINNED: the coordinator drives this epic and reports its counters every week. Tags: V verified (named file or count), U unverified.

Card: `epic-decisiontree` (backlog/tasks, TASK-76378). Decisions: docs/decisions.md section "2027-01-03: owner answers to the systemic decision-tree review" and the section "2027-01-02: knob freeze, the systemic review, merc, chicken and G1 attempt 4". Numbers are not copied here except the baseline below; follow the cards.

## The root (from the review, V)

Adding a rule where a symptom showed is cheap, local and needs no proof. Removing or merging a rule crosses cards and lanes, touches hot files and was required to prove a negative with an arm the lab cannot power. Nobody and no check represents a decision as a whole, so every incident adds a path, a threshold site or a latch. The knob count (553 on 2027-01-01, 274 on 2026-11-01) is about a tenth of the decision surface and the only part any rule looked at.

Baseline counts to beat (review maps, 2027-01-02): 43 leave paths in 5 separate trees; 13 implementations of "short of supplies"; 9 revive bars; 5 gear buy paths with 4 comparators; 15 stacked layers in front of "go kill Andariel"; 11 sites that decide which build table the hero is on; at least 40 latches, cooldowns and caps (U as a total).

## Owner decisions (2027-01-03)

1. One dedicated architecture-owner session, run singly, separate from the coordinator and lane leads, with an `arch-ok` veto on files tagged with a decision; its rulings are relayed by the coordinator as the owner's.
2. The knob count is a failing gate in the merge queue's hygiene set on four counters (knob rows, governed data leaves, decision sites, dark rows); dead stock is not creditable; proven deletions are exempt from the 2026-12-26 outcome cap.
3. One lane per decision: guard filters, boss life lines, choresDue and mercwire.go move to lane-hero.
4. Dark and by_design rows: enable or delete by one date (the owner sets the date).
5. Trip rule from the 2026-12-17 rule by replay plus one arm group; staged boss fights keep the survival ladder; measured runs use the product configuration; the vendor gear reserve is measured on pack plus stash gold.
6. Knob freeze in force: no new knob, override, threshold or duplicate decision path unless the change deletes one.

## Phases and cards (all Proposed unless noted; ids from the carrier TASK-76376)

| phase | cards | exit |
|---|---|---|
| 0 instruments and the gate | 76335 dtpairrows, 76336 dtgolden, 76338-76341 dtlog-*, 76343 dtcorpus, 76345 dtbaseline, 76347 dtbudget-count, 76349 dtbudget-gate, 76350 dtcharter, 76351 dtdecpages, 76352-76355 dtmove-*, 76356 dtarchtags | pair harness repaired; golden committed; inputs logged at four seams; the gate fails a merge that raises a counter |
| 1 dead stock | 76357-76363 dtdead-m1..m7 | each decision's dead stock deleted, proven by golden plus pair |
| 2 one owner per decision | 76364 dtown-facts, 76366 dtown-trip, 76367 dtown-survival, 76368 dtown-bossstart, 76369 dtown-merc, 76371 dtown-gear, 76373 dtown-build | one owner function per decision, thresholds in one data place |
| 3 owner decisions | 76365 dttrip-rule, 76370 dtvendor-reserve, 76372 dtdark-rows, 76375 dtlabprod; the staged ladder is TASK-76348 (stagedladder) | executed and measured |

Already landed under this epic: mercchurn (TASK-76297: one knob and one decision path deleted, merged 2027-01-03), spendcap6 (value only), chickenpct (global values only, TASK-76300), the owner-answers record (TASK-76334).

## Exit criteria (measurable)

- Knob rows, governed data leaves, decision sites and dark rows each below the baseline in `tools/ci/decision-budget.json` (card 76347).
- The seven decisions each have one owner function and one data place; the old paths are deleted, not switched off.
- Barbarian G1 re-run on the reserved seeds with deaths by gate reported; entries per game minute, deaths and time to clvl 18 compared with attempt 4 (72 deaths, 0 kills, Andariel at best 53 percent life).
- No proof by grep: every deletion carries a golden or differential result in its card.

## Weekly report (coordinator)

Each week the coordinator posts: counters vs baseline, cards Done/In Progress/Blocked per phase, the oldest open card and its blocker, and any new knob or path that slipped in (with the card that should have deleted one). Reviews stall when nobody owns them: this epic's report is the owner.
