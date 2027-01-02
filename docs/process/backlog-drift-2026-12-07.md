# Backlog drift, 2026-12-07

> status: point-in-time (banner added 2027-01-02, dated-name triage): a dated record, not kept up to date; today's rules are in docs/decisions.md; counts are as of 2026-12-07.

Source: `python3 -I tools/backlog/drift.py` on origin/main (2cbf85d2a), read-only. Counts before the change: A 28 (open, every box ticked), B 188 (Done with unticked boxes), C 1, D 116 (branch merged, task not Done), E 24 (In Progress, no recent activity).

## (a) Open tasks with every box ticked: 28 found, 9 set to Done, 19 skipped
All 28 are on origin/main: 26 by a merge of their own branch (the D flag), TASK-1411 (sorcnew2 commits, its probe doc exists) and TASK-1812 (wintests2 commits, "tick TASK-1812") by commits of a sibling branch. Done with `backlog task edit <n> -s Done` for the 9 whose updated card passes `tools/backlog/check.py`: TASK-11300, 1411, 1450, 1518, 1563, 1581, 1585, 1703, 2030. The other 19 were reverted: a card updated on or after 2026-12-05 in Done needs `evidence:`, `verified: live|offline|U` and (probe/drill/gate labels) `controls:`, and 19 lack them (some carry S or V in `verified:`); filling them in would invent evidence. They need their owner to add the fields, then `backlog task edit <n> -s Done`: TASK-10501, 1812, 1910, 2026, 2042, 2191, 2192, 2291, 2330, 2340, 2352, 2461, 2462, 2463, 2464, 2466, 4610, 8902, 9902. The diff shows only status, updated_date and title quote style. None skipped for a missing merge. Three of them carry no `result:` line (1450, 1581, 1585); they are closed on the merge and the tick state.


Note: 88 more tasks are flagged D (branch merged, task still Queued, Proposed, To Do or In Progress) but are NOT all-ticked; they were not touched.

## (b) In Progress, no recent activity: 25, none changed
`drift.py` prints "no activity for 20794 days" for all 24 E rows: the last-activity epoch is 0 for them (bug in `stale()`, the branch ref lookup finds nothing for merged and deleted branches). The real dates below come from `git log origin/main` on the card and its owns. The repo is only weeks old; no row is 14 days stale (the last owns commit is 2026-12-05 or later for those with owns paths). All but TASK-1792 have a merged branch.

| Task | Area | Owner | Last activity | Recommend |
|---|---|---|---|---|
| 11300 navtemplate | nav | prorunner | 12-07 | Done (all ticked, merged) |
| 1563 restartdesign | design | creditrunner | 12-03 | Done (all ticked, merged) |
| 1703 engagetune | combat | liveagent | 12-06 | Done (all ticked, merged) |
| 1910, 2026, 2030 | kolbotlane2 rows | creditrunner | 12-06 | Done (all ticked, merged) |
| 2042 staticboss | sorc | creditrunner | 12-07 | Done (all ticked, merged) |
| 2191, 2192 townbuy | town | creditrunner | 12-05 | Done (all ticked, merged) |
| 2291 stalls | town | creditrunner | 12-07 | Done (all ticked, merged) |
| 2340, 2462, 4610 | review, ui, fork | creditrunner | 12-05..06 | Done (all ticked, merged) |
| 1628 arenagates | arena | creditrunner | 12-06 | keep: merged, boxes open, live gates pending |
| 1632 sweepnight | nav | creditrunner | 12-05 | keep: merged, night sweep pending |
| 1661 respecdriver | respec | creditrunner | 12-07 | keep |
| 1714 necroarena | necro | creditrunner | 12-05 | keep |
| 2024 antidotestack, 2028 shrinewell, 2190 townbuycure | town | creditrunner | 12-05..07 | keep: Verify if only live boxes remain |
| 2300 kolbotlane2 | kolbot | creditrunner | 12-05 | keep (parent of 1910/2026/2028/2030) |
| 2420 palskills | pal | liveagent | 12-07 | keep |
| 6040 monkgatenav, 6910 slgearres | nav, pal | liveagent | 12-07 | keep |
| 1792 roadmanasupply | mana | creditrunner | 12-05 | keep: only C row, no branch merged, no owns commit yet; back to To Do if no agent claims it by 12-14 |

The first 13 rows are the (a) tasks; only 11300, 1563, 1703, 2030 of them are Done now, the rest wait for their evidence fields (see (a)). Recommended follow-up: fix `stale()` to treat epoch 0 as unknown (skip the E row) instead of printing 20794 days (tools/backlog/drift.py, test_drift.py).

## (c) Done with unticked boxes: 188, sample of 20, nothing ticked
Sample: `shuf -n 20` of the B list (TASK-1115, 159, 1042, 1126, 1038, 424, 161, 609, 247, 129, 988, 1034, 1131, 1210, 426, 1100, 239, 226, 113, 1035), classified by the unticked box text and the `result:` line.

| Class | Count of 20 | Share |
|---|---|---|
| Work done offline, the unticked box is a live or browser check ("not verified live" in result) | 13 | 65% |
| Partly done, remaining criteria deferred to later work (609, 1131, 988, 1034, 426) | 5 | 25% |
| Superseded, finished by another card (129, wired by TASK-140) | 1 | 5% |
| Closed without the work (113: its result says AC1 doc does not exist) | 1 | 5% |
| Work done but boxes never ticked | 0 | 0% |

Cause: by design, not drift. `auto_done.py` (d2lod-ops/tools, "Live-check rule", user go 2026-11-11) closes a card as Done when the only unticked boxes are live-check boxes, and moves them to `docs/live-checks.md` as open rows. The other 7 of 20 predate or bypass that rule (hand closes, `closecards`, `catchup_done.py`).

Proposed rule: a card with any unticked box that is NOT a live-check box cannot be Done: the merge step (`auto_done.py`, plus `tools/backlog/check.py` as a CI check on status Done) refuses it, and a card whose boxes are partly deferred must split the deferred part into a new card (as 988's result already implies). Live-check-only cards go to Verify, not Done, until the `docs/live-checks.md` row is closed. Tools involved: `d2lod-ops/tools/auto_done.py`, `tools/backlog/check.py`, `tools/backlog/catchup_done.py`, `tools/backlog/drift.py` (rule B), `docs/live-checks.md`. For the 188 already Done: add a one-off list to live-checks.md or leave; do not tick.

## Follow-up (card backlogdrift2, TASK-13100)

- `drift.py stale()` fixed: last activity is the newest of an unmerged branch commit, the newest commit on the ref touching the card's `owns:` paths, and `updated_date` (created_date stays the grace fallback for a card with no branch and no merge). A card with nothing known is now skipped (unknown is not stale), so the "no activity for 20794 days" rows are gone (E count on this tree: 0). Test: `test_stale_never_reports_epoch_zero` in tools/backlog/test_drift.py (fixture repo: no commits, old commit, recent commit, updated_date only).
- The 19 all-ticked cards: 15 set to Done with a real `evidence:` (merge commit on origin/main plus the test or doc named in the card's own `result:`) and `verified:` (offline where the result says offline tests only, live for TASK-2330 whose evidence is an M4 run, U otherwise; the old S/V tags are not accepted by check.py). `python3 -I tools/backlog/check.py`: 0 findings. Left open, 4: TASK-10501, TASK-2026, TASK-9902 (probe/d2d-measure cards, `controls:` is TODO or empty and the probe docs carry no variable-control checklist; filling it would invent it) and TASK-2461 (drill; `controls: TODO`, and its 24 off/on runs had not finished, no numbers).

## Proposal (not implemented): refuse Done with a non-live unticked box

`auto_done.py` already refuses to close a card whose unticked box is not a live-check box (`other = [... not LIVE_BOX.search(x)]`, line 156). The 188 got in by other routes (hand edits, `catchup_done.py`, `closecards`). Proposal: enforce the same rule where those routes land.
- `tools/backlog/check.py`: new finding for status Done where an unticked AC box does not match `LIVE_BOX` (import the regex from one shared place; today it lives only in d2lod-ops/tools/auto_done.py, so copy it into check.py or move it to tools/backlog and import it from both). Grandfather by `updated_date` (as DONE_FIELDS_FROM does) so the existing 188 do not fail CI.
- `d2lod-ops/tools/auto_done.py`: no change needed beyond importing the shared regex.
- `tools/backlog/catchup_done.py`: run the same check before it writes Done.
Effect on the current Done cards with unticked boxes (188): 111 would have been refused (an unticked box that is not a live check), 77 are live-check-only and stay allowed; 16 of the 188 have no box ticked at all. Deferred remainder goes into a new card instead of an unticked box.
