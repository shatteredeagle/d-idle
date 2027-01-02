# mercchurn: merc-down leave that bought nothing

> status: current (card mercchurn, TASK-76297; reworked 2027-01-02 under the owner knob freeze). Evidence: the G1 att4 Barbarian churn analysis (lane-bot note 2027-01-01). Extends mercbroke (docs/mercbroke.md), which this card removes together with the rule it guarded.

## The defect
V (att4 logs): the Barbarian's guard/town-portal entries came at median 89 percent life with 11 to 12 potions and spent a median of 0 gold. Cause V (code): `mercDownLeave` (internal/combat/mercfield.go) returned `TownPortal` for a dead merc and a crowd (`in.Crowd >= t.CrowdN`, a raw hostile count within 8 subtiles, crowd.go `Crowd`, fighter.go; the Barbarian profile has `crowdN` 4) at any life. The crowd rule itself (`crowdDecide`) already portals at `crowdPortalPct` (profile 45, default 70), before its drink line.

## The fix: delete the rule, add nothing
`mercDownLeave`, `mercUnaffordable` (the mercbroke skip), their throttle state (`actAt`, `leaveAt`, `brokeAt`), the knob `merc.leaveGapSec` and the merc watch flag are deleted. A dead merc changes nothing in `Safety` any more: `crowdDecide` decides alone, portal at life <= `crowdPortalPct`. No knob, profile field or threshold is added (owner knob freeze).

Behaviour change: Sorceress and Paladin also lose the early merc-down leave (their entries were at a median 71 percent with 2 to 3 potions; they now leave at the crowd rule's own portal line 70 only with crowdN 8 hostiles near, or by the other rules). Rollback: revert the commit. U: whether this costs them survival; the lab scenario and an earned arm decide.

`SetMercWatch` (fighter.go) stays as a no-op because `cmd/d2bot/boss.go` (bot lane) still calls it; `merc.LeaveWithMercDown` and its test in internal/merc are unused (bot lane). Config hash in release/gates.json bumped (the knob list changed).

## Evidence for Sorceress and Paladin losing the early leave
The only data is the att4 tally (lane-bot note 2027-01-01): guard entries with a dead merc were counted per arm (merc-down-leave lines: Sorceress 129557 49, Paladin 129450 14, Barbarian 129561 42), and Sorceress/Paladin left at a median 71 percent life with 2 to 3 potions. No analysis of whether a Sorceress or Paladin merc-down leave saved a hero was found (grep of the andyrecert arms and the att4 tally: none found). So the loss is argued from the rule's design (a dead merc at full life is no emergency; the crowd rule still portals at its own line) and the Barbarian numbers (median 89 percent, 12 potions, 0 gold spent), not from a measured benefit. Rollback: revert the commit.

## Scenario decisions
`merc.down-unaffordable-stays` (mercdowndrill) is retired with its tiers and golden rows: its asserts read the mercbroke log lines that no longer exist and it could not fail without them. Its replacement `merc.down-leave-gate-full-life` (mercchurn.json) is RETIRED too (card mercchurndrill, TASK-76377, 2027-01-03): the lab ran both legs three times and both were GREEN, because a clvl 18 hero at full life kills the Blood Moor crowd before the old leave rule is evaluated (no 'merc: down in a crowd' line in either leg), so the scenario cannot discriminate. A scenario row that cannot go RED is clutter; the file, its tiers row and its golden rows are removed.

## Proof
- Unit test `TestDeadMercNoPortalAtFullLife` (internal/combat): dead merc, crowd, full life, full belt gives no action with crowdN 8 and with the Barbarian profile's 4; fails on the old code (it answered TownPortal). This is the offline proof.
- Live corroboration: att5 arm logs, count of merc-down leaves per game minute (baseline att4 0.022 per game minute).

## Requests (bot lane)
Drop `SetMercWatch` calls (cmd/d2bot/boss.go), `merc.LeaveWithMercDown` (internal/merc/farm.go) and the boss script field `MercWatchOff`; a revive gap or holding the revive until the hero leaves the pack is a separate design item; the churn metric per game minute with a "spent 0 and belt full" sub-count.
