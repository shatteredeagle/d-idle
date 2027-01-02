# stagedladder: the survival ladder stays on in staged boss runs

> status: current (card stagedladder, TASK-76348, owner decision 2027-01-03, review question 6).

Prior cards: bossstage TASK-1538 (rows as data, staging portal, boss chicken line), bossstage2 TASK-1542, portalearly TASK-74711,
portalgate TASK-75034 (gate log lines), stageportal TASK-74551 (why the stage trips found no scroll), bossstagekit TASK-76175.

Problem (V, lab att4 bot.log, `combat escape blocked`, 8 lines, all `staged=true`, guard softcoreReflex, scroll in hand, life 2 to 10
percent, 6 to 13 adjacent): a staged run cleared `HasPortal` and switched off the portal-early, crowd, leavetime and nopotion rules,
so with the healing potion on cooldown softcoreReflex returned none and the hero stood.

Now: the ladder runs unchanged. `Fighter.SetStaged(chickenPct)` (cmd/d2bot BossSurvival, from the encounter row) replaces the chicken
line for the run, 0 clears it (deferred restore of boss `tune()`); no write to `combat.chickenPct`. The row's retreat line
(`SetStagedYield`) is unchanged.

Before/after: 9 staged-specific decision branches to 0; 1 runtime knob write to 0; knobs 0 added, 0 removed.

Replay (AC2): the log line carries Life percent, Adjacent, Crowd, Staged, scroll (for HasPortal) and, via the guard name, Softcore and
InFight. Missing of SafetyInput: InTown, Diff, Belt, Mana/MMax, HealReady, ManaReady, RejuvReady, CastGuard, Arrival, Quest, CrowdFar,
Walking, CanRetreat, LeaveNeedSec, LeaveLossPerSec, Hostile, Tune. `TestLoggedStagedEscapeLines` replays the eight lines with the
missing potion state inferred from the logged final (U).

Not verified live; risks: hardcore no longer drinks before the chicken line in a staged fight; the arrival and crowd-abandon rules can
open a portal inside a boss run.

## Recorded risk and intended behaviour (coordinator, 2027-01-03)
- Hardcore stays unbuilt (docs/decisions.md line 39, "Deferred or parked": hardcore stays unbuilt until the T4 acceptance passes; the same line marks that wording historical, hardcore being a mode flag, ADR 0035). The missing potion-first drink in a staged hardcore fight is a RECORDED RISK, not a blocker.
- The arrival, crowd-abandon and nopotion step-away-then-portal rules opening a portal inside a boss run is the INTENDED behaviour (owner decision, review question 6, owner-approved 2027-01-03).

## Scenario
The Proving Ground scenario `stagedladder.andariel.low-life-escape` is RETIRED (card stageddrill, TASK-76386, 2027-01-03). As reported by the coordinator (lab legs on the new branch fa8b1c61b8 and on the parent, not re-checked here): both legs were RED with identical results and 0 staged=true decisions, because a field start in area 37 never enters a staged fight (staged is set by the Andariel boss script). The scenario file, its tiers.json row and its golden rows are removed. The proof is the two unit tests `TestStagedRunStillEscapesAtLowLife` and `TestDecideIgnoresStagedFlag` (both fail on the parent) plus the att5 Andariel-area escape counts (`combat escape blocked` lines with staged=true and final=none).

## Card stagedfix (review follow-up, 2027-01-03)
- Portal-early is skipped while the boss is seen under the row's `noRetreatBossPct` and the hero is above the row line (`SafetyInput.BossFinish`, `Fighter.SetStagedFinish`): the hero drinks and finishes the boss instead of leaving it to regenerate.
- The row line replaces ChickenPct and ChickenHellPct alike (owner intent, review question 6); docs/boss-staging.md no longer says Hell is untouched. Hardcore keeps `max(row, its mode line)` (45/50) in a staged run; the potion-first drink stays deleted.
- Next to question 6: the potion burst rule (internal/bot/earlyexit.go) no longer has a staged exception either, so a burst in a boss run becomes a scroll portal (`TestStagedPotionBurstBecomesPortal`). Intended, same decision.
- Tests: `TestStagedRowLineDecidesNotTheFieldLine` (row 20 vs field 10 and the reverse, Hell too), `TestStagedHardcoreKeepsItsModeLine`, `TestStagedPortalEarlySkippedForANearlyDeadBoss`.
- Counts: decision branches +1 (`BossFinish` skip), knobs 0 added, 0 removed; one setter (`SetStagedFinish`) and one interface parameter (`FightTuner.BossSurvival`) added.
