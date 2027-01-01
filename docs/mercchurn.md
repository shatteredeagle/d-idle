# mercchurn: merc-down leave and crowd portal that buy nothing

> status: current (card mercchurn, TASK-76297). Evidence: the G1 att4 Barbarian churn analysis (lane-bot note 2027-01-01, sections b and d). Extends mercbroke (docs/mercbroke.md).

## The defect
V (att4 logs, 129561): the Barbarian's guard/town-portal entries come at median 89 percent life with 11 to 12 healing potions and spend a median of 0 gold in town. Cause V (code): `mercDownLeave` (internal/combat/mercfield.go) returned `TownPortal` for a dead merc and a crowd at any life. The "crowd" is `in.Crowd >= in.Tune.CrowdN` where `in.Tune` already carries the profile's crowd numbers (fighter.go, `safetyRule(prof).apply`): the Barbarian profile has `crowdN` 4, not the global 8, so `crowd=4` in the log is consistent. The Rogue dies about once a minute, so revive is affordable and mercbroke does not block.

## What changed
| Part | Knob (default) | Barbarian value (profile `safety`) | Other classes |
|---|---|---|---|
| (a) life gate: the merc-down leave portals only at life <= `combat.crowdPortalPct` or with no healing or rejuvenation potion in the belt | `combat.mercLeaveGate` (1, ships ON) | same knob | changes too: a Sorceress or Paladin at 66+ percent with a potion now fights on (U: their entries came at a median 71 percent with 2 to 3 potions, so some are gated; set the knob to 0 to get the old rule back) |
| (b) hold: after a merc-down leave portal from an area, no second from it for N seconds unless life < `combat.portalEarlyPct` | `combat.mercLeaveHoldSec` (0 = off) | `mercLeaveHoldSec` 60 | unchanged |
| (c) drink before portal: in the crowd rule, a ready potion is drunk instead of the portal while the belt holds N healing potions and life > `combat.crowdDrinkFirstFloor` (30) | `combat.crowdDrinkFirstN` (0 = off) | `crowdDrinkFirstN` 4 | unchanged |

Values are U (judgment from the att4 tally), tagged in the profile `source`. No class literal in Go: the Barbarian numbers are in `internal/combat/classdata/profiles.json` (the four Barbarian rows), read through `SafetyRule.apply`.

(b) approximates "a portal that bought nothing": the combat layer does not see the town trip's spend, so the hold keys on the last merc-down leave portal of the area. A precise version (hold only after a trip with spend 0 and a full belt) needs the bot lane to tell the fighter; request below.

## Threshold decision
The gate uses `crowdPortalPct`, not `crowdDrinkPct` (first version). V (crowd.go `crowdDecide`): the portal line (`lp <= CrowdPortalPct`) is tested before the drink line (`lp < CrowdDrinkPct`), so the crowd rule's own portal threshold is the one a portal decision has to match: the merc-down leave must be no more eager than the crowd rule. Barbarian: portal 45 (profile), drink 65, so 46 to 65 percent with potions drinks, does not portal; Sorceress/Paladin default: portal 70, drink 65, so the leave stays open to 70 (their 71 percent median entries now fight on). V code cites: `in.Crowd` is a raw hostile count within 8 subtiles, no life or merc filter (crowd.go Crowd, fighter.go:367); `mercDownLeave` tests `in.Crowd >= t.CrowdN` (mercfield.go); global CrowdN 8 (tuning_combat.go), the Barbarian safety block overrides crowdN 4 and crowdPortalPct 45 (profiles.json, applied by safetyrule.go apply); crowdPortalPct otherwise only reaches crowdDecide.

Premise note: "the Rogue dies about once a minute" did not reproduce (lane-bot follow-up: Barbarian 0.38 revive-death pairs per wall min, Paladin worst 1.8, Sorceress 0.07). A revive gap, or holding the revive until the hero leaves the pack, is a separate bot-lane design item.

## Proof
- Unit tests (internal/combat): `TestMercDownLeaveLifeGate` (dead merc, crowd, life 100, belt potions: no portal; life 65 or no potion: portal; gate off: old rule; Barbarian and Sorceress), `TestMercDownLeaveHold`, `TestCrowdDrinkFirst`, `TestSafetyRulePortalFirst`. `tools/prequeue.sh --prove` gives the fail-before/pass-after line.
- Proving Ground scenario merc.down-leave-gate-full-life (mercchurn.json, clone of mercdowndrill): built, offline checks pass, not run live.

## Requests (other lanes)
- bot lane: (1) a way to tell the fighter after a town trip that it spent 0 with a full belt, to make (b) exact; (2) the churn metric per game minute with a "spent 0 and belt full" sub-count (att4 analysis item 3).
- lab: run scenario merc.down-leave-gate-full-life (tools/provingground/scenarios/mercchurn.json, not run live); then an earned Barbarian arm to check the entries per game minute (att4 baseline 0.21 to 0.47).
