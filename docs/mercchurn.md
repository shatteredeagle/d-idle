# mercchurn: merc-down leave and crowd portal that buy nothing

> status: current (card mercchurn, TASK-76297). Evidence: the G1 att4 Barbarian churn analysis (lane-bot note 2027-01-01, sections b and d). Extends mercbroke (docs/mercbroke.md).

## The defect
V (att4 logs, 129561): the Barbarian's guard/town-portal entries come at median 89 percent life with 11 to 12 healing potions and spend a median of 0 gold in town. Cause V (code): `mercDownLeave` (internal/combat/mercfield.go) returned `TownPortal` for a dead merc and a crowd at any life. The "crowd" is `in.Crowd >= in.Tune.CrowdN` where `in.Tune` already carries the profile's crowd numbers (fighter.go, `safetyRule(prof).apply`): the Barbarian profile has `crowdN` 4, not the global 8, so `crowd=4` in the log is consistent. The Rogue dies about once a minute, so revive is affordable and mercbroke does not block.

## What changed
| Part | Knob (default) | Barbarian value (profile `safety`) | Other classes |
|---|---|---|---|
| (a) life gate: the merc-down leave portals only at life <= `combat.crowdDrinkPct` or with no healing or rejuvenation potion in the belt | `combat.mercLeaveGate` (1, ships ON) | same knob | changes too: a Sorceress or Paladin at 66+ percent with a potion now fights on (U: their entries came at a median 71 percent with 2 to 3 potions, so some are gated; set the knob to 0 to get the old rule back) |
| (b) hold: after a merc-down leave portal from an area, no second from it for N seconds unless life < `combat.portalEarlyPct` | `combat.mercLeaveHoldSec` (0 = off) | `mercLeaveHoldSec` 60 | unchanged |
| (c) drink before portal: in the crowd rule, a ready potion is drunk instead of the portal while the belt holds N healing potions and life > `combat.crowdDrinkFirstFloor` (30) | `combat.crowdDrinkFirstN` (0 = off) | `crowdDrinkFirstN` 4 | unchanged |

Values are U (judgment from the att4 tally), tagged in the profile `source`. No class literal in Go: the Barbarian numbers are in `internal/combat/classdata/profiles.json` (the four Barbarian rows), read through `SafetyRule.apply`.

(b) approximates "a portal that bought nothing": the combat layer does not see the town trip's spend, so the hold keys on the last merc-down leave portal of the area. A precise version (hold only after a trip with spend 0 and a full belt) needs the bot lane to tell the fighter; request below.

## Proof
- Unit tests (internal/combat): `TestMercDownLeaveLifeGate` (dead merc, crowd, life 100, belt potions: no portal; life 65 or no potion: portal; gate off: old rule; Barbarian and Sorceress), `TestMercDownLeaveHold`, `TestCrowdDrinkFirst`, `TestSafetyRulePortalFirst`. `tools/prequeue.sh --prove` gives the fail-before/pass-after line.
- A Proving Ground scenario (dead Rogue, pack of 5, Barracks) is NOT built: the setup verbs have `merc` and `merc_level` but no "merc dead" state and no pack spawn, and scenarios run on the live game only. Need filed in the card result.

## Requests (other lanes)
- bot lane: (1) a way to tell the fighter after a town trip that it spent 0 with a full belt, to make (b) exact; (2) the churn metric per game minute with a "spent 0 and belt full" sub-count (att4 analysis item 3).
- lab: a setup verb "merc_dead" and a spawned pack for a leveler-profile scenario; then an earned Barbarian arm to check the entries per game minute (att4 baseline 0.21 to 0.47).
