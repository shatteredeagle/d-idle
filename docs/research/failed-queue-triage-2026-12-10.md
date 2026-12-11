# Failed merge queue triage, 2026-12-10

> status: report only. No entry was retried or fixed. Evidence: `git cherry` and `git diff origin/main...<branch>` against origin/main at the time of writing (V, run in the worktree); the queue list from `mergeq.sh list`.

Verdicts: (a) already on origin/main by another route, (b) obsolete, (c) still wanted.

| Entry | Branch | Failure | Verdict | Evidence and action |
|---|---|---|---|---|
| #1895 | agent/cardsweep3 | conflict in docs/live-checks.md | (a) | Its one commit (live-check rows, close sorcguides, tick durieltyrael) is on main by the cardsweep3b merge (dd7a78894): all rows (TASK-1023, 1126, 1127 and the rest) are in docs/live-checks.md, TASK-1378 is Done with the same result, TASK-1126 #2 is ticked. Nothing to do. |
| #1767 | agent/backlogstates | conflict in 8 files (backlog/config.yml and cards) | (a) | Rebuilt as backlogstates2 and merged (02a5c5c1d); main has the Verify/Queued statuses and DoD defaults. The old 150-file branch would only re-conflict. Drop. |
| #1898 | agent/respec1 | conflict in docs/design/respec-2026-11-30.md | (a) | Schema and `NextRespec` planner are on main (internal/leveler/respec.go) via respec1b, respec3 to respec5. The two remaining commits are the superseded slice 1. Drop. |
| #1971, #1973 | agent/paldiffs | gate go-whole failed | (b) | Single commit changes a loot test to expect Paladin v2 `belt_mana_from_clvl` 18. Main has 23 (palroute, internal/plandata/build-paladin-normal30-v2.json, reason: route guard counts four healing potions), and the test on main encodes that. Merging it would break main. Drop. |
| #1997 | agent/pr921 | preflight leakcheck | (c) | Draft review of upstream PR 921 (docs/upstream/pr921-modding-design-review-DRAFT.md, card TASK-1519) is not on main. Leakcheck on the branch tree now reports 0 hits (V), so the old hit is gone or allow-listed. Fix: rebase on main, fill the card's `result:` and `evidence:` (cardstate DoD 4 and 5 unticked), rerun preflight-local; if leakcheck still hits, remove the named strings from the draft. The draft stays unposted. |
| #2352 | agent/questgatefix | conflict in docs/act4.md | (a) | The gate fix is on main in a fuller form (0a7d501dd, includes seven_tombs; gatefix_test.go present) and invdrink via invdrinkfix (ef114b675). The branch holds an older variant of both. Drop. |

Branches are left alone (not deleted).
