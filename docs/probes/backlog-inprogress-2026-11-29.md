# In Progress triage, 2026-11-29

> status: one-off record of card `boardfix`. The permanent rule and tools are in docs/backlog-howto.md, "The board and the In Progress rule".

Before: 32 cards `status: In Progress`. Evidence per card: merge subjects on origin/main naming `agent/<card>`, commits naming the card or task, `agent/<card>` branches, worktrees under the worker checkouts, the merge queue (`~/.cache/d2-mergeq/queue.jsonl`: no open entry at all, 144 merged, 6 dropped), last commit touching the card's `owns:` paths. V (git log, ran 2026-11-29).

Rule applied (brief): merged and every box ticked means Done (none qualified: every card still has an unticked box); no activity for 14 days and not merged means Deferred; merged with boxes left, or active in the last days, stays and is listed here.

## Moved

| card | task | from | to | why |
|---|---|---|---|---|
| testerlicence | TASK-28 | In Progress | Deferred | last activity 2026-11-07 (22 days), no branch, never merged, not queued; box 1 (docs/tester-licence.md) open. Note appended to the card. |

## Stayed In Progress (31)

None of these is 14 days idle by the drift E rule (no branch commit, no commit naming it). Most are slices of a family (dlv-*, town*) whose first slice merged with live-check or remaining boxes open; they were left per the brief ("merged, boxes not all ticked: leave the status and list it"). The honest status of the ones that say "merged" is "remaining work, nobody on it": the coordinator may tick the live-check boxes or move them to Proposed.

| card | task | boxes | evidence | decision |
|---|---|---|---|---|
| arbloop | TASK-1034 | 1/2 | merged 2026-11-27 | stays In Progress |
| cellar3gate | TASK-1084 | 2/3 | merged 2026-11-27; named in a commit 2026-11-27 | stays In Progress |
| fix4 | TASK-1100 | 6/7 | merged 2026-11-28; named in a commit 2026-11-28 | stays In Progress |
| led1 | TASK-1110 | 5/6 | merged 2026-11-28; named in a commit 2026-11-28 | stays In Progress |
| replan | TASK-1143 | 1/2 | merged 2026-11-28; named in a commit 2026-11-28 | stays In Progress |
| ghcrpublish | TASK-120 | 0/3 | named in a commit 2026-11-27 | stays In Progress |
| imgroll3 | TASK-1213 | 4/6 | merged 2026-11-29; named in a commit 2026-11-29; branch tip today | stays In Progress |
| demo-sorc-scen | TASK-1231 | 3/4 | named in a commit 2026-11-29 | stays In Progress |
| dlv-upkeep-state | TASK-722 | 5/6 | named in a commit 2026-11-27 | stays In Progress |
| dlv-upkeep-minions | TASK-723 | 4/6 | owns paths touched 2026-11-29 (shared dirs, weak) | stays In Progress |
| dlv-mark | TASK-724 | 3/5 | owns paths touched 2026-11-29 (shared dirs, weak) | stays In Progress |
| dlv-aim-point | TASK-727 | 4/6 | named in a commit 2026-11-27 | stays In Progress |
| dlv-aim-corpse | TASK-728 | 2/4 | named in a commit 2026-11-27 | stays In Progress |
| dlv-stance-pack | TASK-729 | 3/6 | named in a commit 2026-11-27 | stays In Progress |
| dlv-press | TASK-730 | 3/5 | named in a commit 2026-11-27 | stays In Progress |
| dlv-move-tele | TASK-731 | 3/6 | named in a commit 2026-11-27 | stays In Progress |
| dlv-move-melee | TASK-732 | 3/4 | named in a commit 2026-11-27 | stays In Progress |
| dlv-whirl | TASK-734 | 2/5 | named in a commit 2026-11-27 | stays In Progress |
| pgtaps | TASK-738 | 3/4 | named in a commit 2026-11-27 | stays In Progress |
| pgpage | TASK-744 | 2/3 | merged 2026-11-27 | stays In Progress |
| town5 | TASK-757 | 2/3 | owns paths touched 2026-11-29 (shared dirs, weak) | stays In Progress |
| town10 | TASK-763 | 1/2 | named in a commit 2026-11-27 | stays In Progress |
| town11 | TASK-764 | 0/2 | merged 2026-11-27; named in a commit 2026-11-27 | stays In Progress |
| town12 | TASK-765 | 0/1 | named in a commit 2026-11-27 | stays In Progress |
| townflip | TASK-972 | 0/2 | merged 2026-11-27 | stays In Progress |
| arbmig | TASK-973 | 1/2 | owns paths touched 2026-11-29 (shared dirs, weak) | stays In Progress |
| ticklog | TASK-981 | 1/2 | merged 2026-11-26 | stays In Progress |
| bsmdef | TASK-983 | 0/2 | named in a commit 2026-11-27 | stays In Progress |
| agencyp1b | TASK-984 | 1/2 | named in a commit 2026-11-27 | stays In Progress |
| inputl3 | TASK-986 | 2/3 | merged 2026-11-27; named in a commit 2026-11-27 | stays In Progress |

## Why only one card moved

Idle time is measured per card (E), not by commits to shared `owns:` directories, so the 14-day clock starts at the card's own last sign of life. The In Progress cards are 2 to 9 days old, so none is past 14 days yet. `reap_stale.py` will move each of them to Deferred 14 days after its last commit or branch tip if nobody touches it; dry run today lists only TASK-28 before the move and nothing after.
