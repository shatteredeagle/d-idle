# Engagement fix: fight completion, no mid-fight cancels, target commitment (card engagefix, 2026-12-04)

> status: code and offline tests done; the before/after arena measurement is NOT run yet (needs the builder lane in the 23:00 to 07:00 window, section 4). Evidence base: [combat-flow-review-2026-12-04](../research/combat-flow-review-2026-12-04.md) (E1 to E5, Y2, Y4, Y16). Contract lines: combat-loop (three new requirements).

Tags: V = verified by a test or command named here; S = from the review's log counts; U = not verified.

## 1. What changed per gap (all ship ON; every number below is data, none is a class literal)

| Gap | Change | Where the numbers live | Test (fails before) |
|---|---|---|---|
| (a) E1 walk fights end after two dry 4 s rounds | `PackYield` counts progress as a kill OR a fall in the summed life percent of the hostiles in reach; ends after `bot.yieldStaleRounds` (4, was 2) dry rounds or `bot.yieldMaxRounds` (15, was 10); round length `bot.yieldRoundSec` (4, was a literal in cmd/d2bot) | `internal/env/tuning_bot.go` | TestPackYieldLifeFallingIsProgress (Paladin, Sorceress), TestPackYieldStaleAndCap (V, red seen with the life term removed) |
| (b) E2/Y4 level-up re-plan and routine trips cancel fights | `engagedHeld`: `character level changed` and routine trips wait while a hostile is within `combat.fightRadius`, at most `bot.engageHoldMaxSec` (120) per engagement; allow-list `engagedAllow` (survive, pause, player, area re-plan, emergency trip, stall); `bot.holdEngaged` 0 restores the old behaviour; log line `engaged: pre-emption held` | `internal/bot/engaged.go`, knobs | TestEngagedHoldsLevelReplanAndRoutineTrip (Paladin, Sorceress), TestEngagedHoldIsBounded |
| (c) E3/E4 no commitment, kill-first beats adjacent, 90 s ignore of blocked or unreachable targets | profile block `commit` (`stickBonus`, `minCommitMs`, `killFirstReach`, `adjacentDist`, `blockedSwings`, `demoteSec`); `RankWith`; `demote` requeues (max 3 per unit, then the old ignore); unreachable, approaches and no-shot go through `demote` first | `internal/combat/classdata/profiles.json` (melee rows 800/1500/4/3.5/10/8; Sorceress rows 300/800/-/-/-/8; rows of other classes: none, today's ranking) | TestCommitKeepsTheCurrentTarget, TestCommitAdjacentBeatsFarKillFirstForMelee, TestDemoteRequeuesThenFallsBackToIgnore (Paladin, Sorceress) |
| (d) E5 melee back-off that cannot break contact | `melee.backOff: contact` (all six melee rows): the low-life back-off is held while a hostile is within `contactDist` (3.5); the surround rule is unchanged; the decision order of potion versus chicken is not touched (agent/bossbehaviour) | profiles.json | TestPalProbeMeleeGuardThresholds (the old case "one attacker at 40 percent moves" is now "in contact: held"; a far attacker still moves) |
| (e) loot and chores deferral | a `Clear` that returned with hostiles still in reach (and killed something) is followed by another `Clear` on the next pass, not by `PickUp` and the loot walk; `loot deferred` log line; same knob `bot.holdEngaged` | `internal/bot/goal.go` | TestSweepDefersLootWhileHostilesRemain (Paladin, Sorceress) |

Build-specific part: the `commit` block and `melee.backOff` sit in the class profile rows; a class with no row (Amazon, Necromancer, Druid, Assassin) is unchanged. The Sorceress rows carry only the stick bonus and the requeue.
Not changed on purpose: `combat.chickenPct` and the potion-before-chicken order (agent/bossbehaviour owns it); the nav `maxYields` 4 per walk and `nav.pursuit*` (the pursuit rule still turns to fight only after 4 polls); boss slices.

## 2. Risks
- (a) A longer hand-over keeps the walk stopped for up to 15 x 4 s = 60 s per pack; the unpinned guard still sees a hero that stands still (round length unchanged).
- (b) The hold uses `hostileNear`, which skips units the fighter ignored; a ranged monster the hero cannot reach but does not ignore holds a re-plan for at most 120 s.
- (c) Requeue returns a target after 8 s; three requeues then the 45 s/90 s rules apply as before.
- U: the effect size on the arena. Nothing here was run in the game.

## 3. Offline checks (V, this card)
`go test -p 1 ./internal/combat ./internal/env ./internal/d2dcombat` green; `go test -p 1 -run 'PackYield|Engaged|SweepDefers' ./internal/bot` green; whole bot package: see the card result.

## 4. Measurement: written before the run (decision rule), not run yet
Claim: direction only (the rows are CHEATED/IMPOSSIBLE setup: level, tier kit and spawns are written; the tier kit's worn state is read back by the runner, a not-worn item makes the run BLOCKED, docs/process/proving-ground.md). Not a gate.
- Rows: `engage.pack.paladin`, `engage.pack.sorceress` (`tools/provingground/scenarios/engagement.json`): clvl 10, T10 kit, 8 Fallen and 2 Fallen Shamans spawned beside the hero in Blood Moor, goal `farm:Blood Moor` (the pack, then the walking fights of the roam), 8 virtual minutes.
- Seeds: 800 to 807, registered in `data/seeds/heldout.json` key `engagement` before any run. Arms: bot at the commit before this card (parent of the first engagefix commit) and at the card tip; same lab d2d, same seeds; one factor.
- Command (builder lane, nice 19, 23:00 to 07:00 EST, hidden instance, one cell at a time):
  `labrun BUILDER --lane long --detach --notify --pull provingground-out -- tools/provingground/run.sh -dir tools/provingground/scenarios -id engage.pack.paladin -class Paladin -seed 800 -repeat 8 -parallel 1` (per class and arm; seeds 800 to 807 are the matrix of the row), then `python3 tools/provingground/engagement_stats.py --summary before=DIR_A after=DIR_B`.
- Metrics: ttc10 (virtual seconds to the 10th kill), kills per virtual minute, fights ended with hostiles left (%), `timeout` and `error` endings (%), targets dropped (45 s and 12 s ignores plus requeues), idle ticks (proxy), re-plans. When agent/fighttrace lands, add its `engage` journal metrics (idle-with-hostiles time, target switches, first-sight-to-first-attack latency, interruptions by cause).
- Rule: the card claims an improvement for a metric only when the median over the 8 seeds moves in the intended direction in BOTH classes (left_pct and timeout_pct at most the before value, dropped not higher, ttc10 not longer) and the arena hero did not die more often; otherwise the result is reported as no change.
- Results: measured by card engagemeasure (docs/probes/engagement-measure-2026-12-04.md on its branch): target switches down by about two thirds in both classes, no speed improvement claimed (ttc10 longer), see the card result.
