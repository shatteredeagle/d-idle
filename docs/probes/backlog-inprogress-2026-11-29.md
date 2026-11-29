# In Progress triage, 2026-11-29

> status: one-off record of card `boardfix`. The permanent rule and tools are in docs/backlog-howto.md, "The board and the In Progress rule".

Before: 32 cards `status: In Progress`. Evidence per card: merge subjects on origin/main naming `agent/<card>`, commits naming the card or task, `agent/<card>` branches, worktrees under the worker checkouts, the merge queue (`~/.cache/d2-mergeq/queue.jsonl`: no open entry at all, 144 merged, 6 dropped), last commit touching the card's `owns:` paths. V (git log, ran 2026-11-29).

Rule applied (brief): merged and every box ticked means Done (none qualified: every card still has an unticked box); no activity for 14 days and not merged means Deferred; merged with boxes left, or active in the last days, stays and is listed here.

## Second pass (card `boardfix2`): the 3-day rule

Rule (docs/backlog-howto.md): `In Progress` means an unmerged commit on the card's agent branch in the last 3 days or an open merge-queue entry. Applied with `python3 -I tools/backlog/reap_stale.py --apply` (To Do for a partially merged slice, Deferred otherwise) plus per-card judgement (below). V: git evidence per card (`git log origin/main..agent/<card>`, merge subjects on origin/main, the queue file: its only open entry is the boardfix merge), card boxes and result read by hand, 2026-11-29.

Result: 1 Done, 26 To Do, 2 Deferred (plus TASK-28 Deferred by the first pass); stayed In Progress: demo-sorc-scen (TASK-1231, branch agent/sorcproof2, unmerged commits today; its `branch:` key pointed at the merged agent/sorcproof and was corrected).

Judgement overrides of the tool: ghcrpublish, townflip, bsmdef (prep or a stage merged under another branch name, boxes still 0) are To Do, not Deferred; imgroll3 is Done.

| card | task | old | new | reason |
|---|---|---|---|---|
| imgroll3 | TASK-1213 | In Progress | Done | result says DONE, verified live (rollout 3 on devp30v merged); boxes 1 and 2 named devp30u, replaced by the devp30v round |
| arbloop | TASK-1034 | In Progress | To Do | partially merged slice (1/2 boxes), no unmerged branch commit in 3 days; remaining: featuresoak arbiter3 necromancer seed 201 rerun shows Save and Exit near the base count and no mode- |
| cellar3gate | TASK-1084 | In Progress | To Do | partially merged slice (2/3 boxes), no unmerged branch commit in 3 days; remaining: Real Tower Cellar 3 grid captured live (checklist in docs/probes/cellar3-gate-capture.md) |
| fix4 | TASK-1100 | In Progress | To Do | partially merged slice (6/7 boxes), no unmerged branch commit in 3 days; remaining: live check: open /watch?t=<token> in a browser on a sandbox and see the clean address; run tester-re |
| led1 | TASK-1110 | In Progress | To Do | partially merged slice (5/6 boxes), no unmerged branch commit in 3 days; remaining: Live: the watcher is restarted on the new code and the state file is seeded from the main checkout's |
| replan | TASK-1143 | In Progress | To Do | partially merged slice (1/2 boxes), no unmerged branch commit in 3 days; remaining: lab level-1-30 rerun shows no cancel burst after a level-up in poverty mode (live check) |
| ghcrpublish | TASK-120 | In Progress | To Do | partially merged slice (0/3 boxes), no unmerged branch commit in 3 days; remaining: workflow file written (tag tester-v*, workflow_dispatch dry run, amd64 only, tags X.Y.Z latest d2d-<; compo... |
| dlv-upkeep-state | TASK-722 | In Progress | To Do | partially merged slice (5/6 boxes), no unmerged branch commit in 3 days; remaining: Differential rows for war-cry and Holy Shield states |
| dlv-upkeep-minions | TASK-723 | In Progress | To Do | partially merged slice (4/6 boxes), no unmerged branch commit in 3 days; remaining: Shadow run matches the old loop; Differential A11 for specials |
| dlv-mark | TASK-724 | In Progress | To Do | partially merged slice (3/5 boxes), no unmerged branch commit in 3 days; remaining: Scenario combat.curse-covers-pack; go test -race -count=20 on touched packages; tools/ci/check.sh, contract... |
| dlv-aim-point | TASK-727 | In Progress | To Do | partially merged slice (4/6 boxes), no unmerged branch commit in 3 days; remaining: Scenarios combat.point-spell-hits (Druid Fissure, Sorceress Blizzard) and combat.traps-stand; refused_at_mo... |
| dlv-aim-corpse | TASK-728 | In Progress | To Do | partially merged slice (2/4 boxes), no unmerged branch commit in 3 days; remaining: Scenario combat.corpse-explodes; go test -race -count=20 on touched packages; tools/ci/check.sh, contracts/... |
| dlv-stance-pack | TASK-729 | In Progress | To Do | partially merged slice (3/6 boxes), no unmerged branch commit in 3 days; remaining: Live look H1 recorded or listed as a ready checklist; A6 verdict before War Cry; go test -race -count=20 on... |
| dlv-press | TASK-730 | In Progress | To Do | partially merged slice (3/5 boxes), no unmerged branch commit in 3 days; remaining: A1 attack-sequence rate known; go test -race -count=20 on touched packages; tools/ci/check.sh, contracts/ba... |
| dlv-move-tele | TASK-731 | In Progress | To Do | partially merged slice (3/6 boxes), no unmerged branch commit in 3 days; remaining: Existing teleport drill D22 stays green; Queue row 16 and A5 verdicts consulted; go test -race -count=20 on... |
| dlv-move-melee | TASK-732 | In Progress | To Do | partially merged slice (3/4 boxes), no unmerged branch commit in 3 days; remaining: go test -race -count=20 on touched packages; tools/ci/check.sh, contracts/backlog checks and leakche |
| dlv-whirl | TASK-734 | In Progress | To Do | partially merged slice (2/5 boxes), no unmerged branch commit in 3 days; remaining: Scenario combat.whirlwind-clears; Starts only after fidelity A6 verdict and dlv-move-melee; go test -race -... |
| pgtaps | TASK-738 | In Progress | To Do | partially merged slice (3/4 boxes), no unmerged branch commit in 3 days; remaining: two-run pair of one board scenario has equal D1 and equal Start tick |
| pgpage | TASK-744 | In Progress | To Do | partially merged slice (2/3 boxes), no unmerged branch commit in 3 days; remaining: Board page /pg (ops repo, by role) with grid, last 30 runs, release view |
| town5 | TASK-757 | In Progress | To Do | partially merged slice (2/3 boxes), no unmerged branch commit in 3 days; remaining: scenarios broke-after-bank, malus-errand-gold |
| town10 | TASK-763 | In Progress | To Do | partially merged slice (1/2 boxes), no unmerged branch commit in 3 days; remaining: starts only after the arbiter leaves shadow for the town family |
| townflip | TASK-972 | In Progress | To Do | partially merged slice (0/2 boxes), no unmerged branch commit in 3 days; remaining: Stage 2 set on both sandboxes with the 24 h watch recorded; Default flipped per stage with counts in the ca... |
| arbmig | TASK-973 | In Progress | To Do | partially merged slice (1/2 boxes), no unmerged branch commit in 3 days; remaining: First family (survive, player) acting on one sandbox behind its own knob with a ledger row |
| ticklog | TASK-981 | In Progress | To Do | partially merged slice (1/2 boxes), no unmerged branch commit in 3 days; remaining: Replay of one real sandbox night with -follow documented |
| bsmdef | TASK-983 | In Progress | To Do | partially merged slice (0/2 boxes), no unmerged branch commit in 3 days; remaining: boardSM 1 on the quest sandbox with the restart drill recorded; Default flipped; ledger row updated; cleanu... |
| agencyp1b | TASK-984 | In Progress | To Do | partially merged slice (1/2 boxes), no unmerged branch commit in 3 days; remaining: Review of the planner shadow lines (replay) recorded |
| inputl3 | TASK-986 | In Progress | To Do | partially merged slice (2/3 boxes), no unmerged branch commit in 3 days; remaining: Town portal and points on verbs with a differential each |
| town11 | TASK-764 | In Progress | Deferred | blocked on a precondition (town.plan stages 3 to 5 are still dark and no release is at stage 5), so deleting stage 0 would break the default path; pick it up after the townflip stage flips. |
| town12 | TASK-765 | In Progress | Deferred | needs a d2-sme run (advice only), not a worker step; the numbers table is already in docs/design/fable-review-2026-11-21/town-profiles-sme.md. |
| testerlicence | TASK-28 | In Progress | Deferred | first pass: last activity 2026-11-07, no branch, never merged, not queued |
