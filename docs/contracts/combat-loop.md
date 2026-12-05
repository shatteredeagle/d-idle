---
id: combat-loop
goal: G-C
status: in-force
enforced_by:
  - internal/combat
---
# combat-loop contract

## Purpose
What the fight loop of internal/combat must keep true so that it never spins without game time passing: the cost of a failed walk, when a retreat is offered, and the no-progress watchdog.

> status: reconciled 2026-11-04 against docs/process/spec-ledger-20261104.md; pending deltas: none

## Requirements

### Requirement: A failed walk costs one poll tick
When a walk through the Mover fails (no path, stuck) and the run is not cancelled, the fighter SHALL log `move failed` and sleep one poll tick (the `PollMs` knob) before returning, and the failure MUST NOT end the fight. Under a lockstep clock time only moves on sleeps and steps, and `nav: no path: empty path` returns at once. Source: card navstall; internal/combat/fight.go (Fighter.move); test TestFailedMoveAdvancesTime.

#### Scenario: Ten failed walks
- **WHEN** ten walks fail at once with `nav: no path: empty path`
- **THEN** the game clock has advanced by at least ten poll ticks and no error is returned

#### Scenario: Crowd with every walk failing
- **WHEN** a crowd fight runs with life low, no portal, no potion and a Mover whose every walk fails at once
- **THEN** fewer than 500 failed walks happen before the fight moves game time on (TestCrowdRetreatEmptyPathDoesNotSpin)

### Requirement: No retreat while pinned
Decide SHALL NOT be offered a crowd step-away (canRetreat is false) while the fighter is pinned (evading is off for the 8 s pinHold after two consecutive evasive moves ended within 2 subtiles of their start) or when it has no Mover, so the crowd is fought in place. Source: card navstall; internal/combat/crowd.go and fight.go; test TestCanRetreatOffWhilePinned.

#### Scenario: Not pinned
- **WHEN** ten monsters stand close and the fighter is not pinned
- **THEN** canRetreat is true because a step away exists

#### Scenario: Pinned
- **WHEN** the same crowd stands there and noEvadeUntil lies pinHold in the future
- **THEN** canRetreat is false

### Requirement: Fight-loop no-progress watchdog
When 40 consecutive fight-loop iterations pass without the clock moving, the loop SHALL force one poll sleep, reset its count and log `combat no progress, holding` at most once per fight. Source: card navstall; internal/combat/fight.go (noProgressMax = 40); test TestFightWatchdogLogs.

#### Scenario: Frozen clock
- **WHEN** the clock never moves, every walk fails and the crowd is not cleared
- **THEN** the loop reaches at least 400 sleeps on its own (the test's bound) and the log holds exactly one `combat no progress, holding` line

#### Scenario: Clock moves
- **WHEN** the clock moves between iterations
- **THEN** the count restarts at 0 and no watchdog sleep is forced

### Requirement: Champion group is avoided at low level
A Target SHALL carry `Champion` for a flag byte with the champion bit and not the unique bit (0x0c; Elite true, Boss false); three or more champions in view below character level 8 MUST all be marked Avoid. Source: card champ; internal/combat/target.go (championGroupMin 3, championGroupLevel 8); tests TestChampionIsEliteNotBoss, TestChampionGroupAvoidedAtLowLevel. SME rule of thumb, not verified live.

#### Scenario: Three champions at clvl 5
- **WHEN** three champions are in view and the character is level 5
- **THEN** all three are marked Avoid

#### Scenario: Two champions or clvl 8
- **WHEN** only two champions are in view at clvl 5, or three at clvl 8
- **THEN** none is marked Avoid

### Requirement: Champion caution raises the potion lines
With a non-boss champion among the hostiles in range, in Normal and below character level 15 (level known), the healing line (55 percent) and the boss-rejuvenation line (50 percent) SHALL rise by knob `combat.championEarlyPct` (default 10 pp, range 0 to 25, 0 = off); otherwise they are unchanged. Source: card champ; docs/knobs.md; internal/resource/potion.go (championBonus); test TestChampionEarlyTightensDrinkLines. EXP, not verified live.

#### Scenario: Healing line against a champion
- **WHEN** a clvl 10 Normal character at 62 percent life has a champion in range
- **THEN** a life potion is drunk (line 65), and with the knob at 0 none is

#### Scenario: Rejuvenation line against a champion
- **WHEN** a clvl 10 Normal character at 58 percent life holds a rejuvenation potion with a champion in range
- **THEN** the rejuvenation potion is drunk (line 60)

#### Scenario: Out of scope
- **WHEN** the character is clvl 15, or the difficulty is Nightmare, or no champion is in range, at 62 percent life
- **THEN** no potion is drunk

### Requirement: Champion death is labelled as a champion
When a champion kills the character the death record SHALL set `killerChampion` true, MUST NOT set `killerBoss` with it (a unique or superunique killer sets killerBoss and not killerChampion), and a champion killer adds no weight to the danger table even when the death starts an area ban. Source: card champ; internal/bot/observe.go and death.go; test TestDeathLabelsChampionNotBoss.

#### Scenario: Champion kill
- **WHEN** the killer's flag byte is the champion bit
- **THEN** the death record has killerChampion true and killerBoss false

#### Scenario: Unique kill
- **WHEN** the killer's flag byte is the boss bit
- **THEN** the death record has killerBoss true and killerChampion false

#### Scenario: Death spiral by a champion
- **WHEN** deaths in one area trigger the spiral ban and the killer was a champion
- **THEN** the area is banned and the danger table gains no entry for the killer's plain kind

### Requirement: Rejuvenation is drunk at a higher line against a boss pack
With a hostile in range, pack danger 1 or more (champion, unique or boss), a rejuvenation potion in the belt and knob combat.drinkRejuvBossPct above 0 (default 50, range 0 to 70), PotionPolicy SHALL drink a rejuvenation potion below that life percent; against plain monsters only below combat.drinkRejuvPct (35) or the chicken line. 0 turns the boss line off. Source: card rejuvuse; internal/resource/potion.go (bossRejuv); test TestBossRejuvLine. The champion bonus is in its own requirement.

#### Scenario: Trash at 45 percent
- **WHEN** a clvl 20 character at 45 percent life with a rejuvenation potion fights plain monsters (danger 0)
- **THEN** no rejuvenation potion is drunk

#### Scenario: Boss pack at 45 percent
- **WHEN** the same character fights a pack of danger 2
- **THEN** a rejuvenation potion is drunk

#### Scenario: Knob 0
- **WHEN** combat.drinkRejuvBossPct is 0 and the boss pack is there
- **THEN** no rejuvenation potion is drunk at 45 percent

### Requirement: A skipped move costs one poll tick
`Fighter.move` SHALL spend one poll tick when it skips a point inside a cave mouth, and away-point pickers (flee, kite, dodge, crowd step-away) SHALL NOT choose such a point, so no combat iteration returns without time passing or progress being made.

#### Scenario: Ten skipped moves
- **WHEN** ten moves to a point inside a cave mouth are skipped
- **THEN** the game clock has advanced by at least ten poll ticks and nothing was walked (TestSkippedMoveAdvancesTime)

#### Scenario: Flee with every point in a mouth
- **WHEN** a fight runs with life low, no portal, no potion and a Mover whose NearMouth is true everywhere
- **THEN** no point inside a mouth is offered to move and the no-progress watchdog does not fire (TestFleeIntoCaveMouthDoesNotSpin)

### Requirement: The cast gap covers the cast animation
The default of the `combat.castGapMs` knob SHALL be at least the cast time of the early Sorceress bolts (560 ms), so the fighter does not re-issue a cast the game is still animating. Source: card fix-missile; docs/d2d-casts-real.md (V-d2d: 1.6 to 1.75 commands per cast at 450 ms, 1.02 to 1.04 at 650 ms); internal/env/tuning_combat.go; test TestCastGapCoversEarlyCast.

#### Scenario: Default tuning
- **WHEN** the default combat tuning is read
- **THEN** CastGapMs is at least 560

### Requirement: A walk's pack fight goes on while the pack loses units or life
The hand-over of a walk that meets a pack (`bot.PackYield`) SHALL continue after a round while hostiles remain in reach and either their number or their summed life percent fell; it SHALL end after `bot.yieldStaleRounds` rounds in a row without either, or after `bot.yieldMaxRounds` rounds. Source: card engagefix; docs/research/combat-flow-review-2026-12-04.md E1; internal/bot/yield.go; tests TestPackYieldLifeFallingIsProgress, TestPackYieldStaleAndCap.

#### Scenario: One big monster losing life
- **WHEN** a single hostile loses 25 percent of its life per 4 s round and is dead after four rounds
- **THEN** the hand-over fights all four rounds, for a Paladin and a Sorceress snapshot

### Requirement: A fight is not cancelled for a level-up re-plan or a routine trip
While `bot.holdEngaged` is 1 and a hostile is within `combat.fightRadius`, the guard SHALL NOT cancel the running step for the level-up re-plan or a routine town trip, for at most `bot.engageHoldMaxSec` of one engagement; survival verdicts, pause, player commands, area re-plans, emergency trips and stall checks keep their right of way (the allow-list is `engagedAllow` in internal/bot/engaged.go). A Clear that returns with hostiles still in reach SHALL NOT be followed by the loot walk in the same pass. Source: card engagefix; review E2, Y4, Y16; tests TestEngagedHoldsLevelReplanAndRoutineTrip, TestEngagedHoldIsBounded, TestSweepDefersLootWhileHostilesRemain.

#### Scenario: Level-up with a Fallen 6 subtiles away
- **WHEN** the character level changed and a hostile stands 6 subtiles away
- **THEN** the guard does not cancel; with the knob at 0 it does (Paladin and Sorceress)

### Requirement: Targets are committed, adjacent first for melee, requeued not ignored
A profile with a `commit` block SHALL keep the current target first for `minCommitMs` and add `stickBonus` to its rank; SHALL rank a melee target that is kill-first but beyond `killFirstReach` subtiles, or beyond `adjacentDist` while a hostile is that close, without the kill-first bonus; SHALL demote (requeue for `demoteSec`, at most three times per unit) a target after `blockedSwings` attacks without a fall in its life and an unreachable or no-shot target, before the 90 s ignore applies. A profile with no block keeps today's ranking. A melee profile with `backOff: contact` SHALL NOT take the low-life back-off step while a hostile is within `contactDist`. Source: card engagefix; review E3, E4, E5; internal/combat/commit.go, fight.go meleeGuard; tests TestCommitKeepsTheCurrentTarget, TestCommitAdjacentBeatsFarKillFirstForMelee, TestDemoteRequeuesThenFallsBackToIgnore, TestPalProbeMeleeGuardThresholds.

#### Scenario: Shaman behind its pack
- **WHEN** a Paladin has a Fallen at 2 subtiles and a kill-first Shaman at 5.5
- **THEN** the Fallen is ranked first; for the Sorceress profile the Shaman keeps its bonus
