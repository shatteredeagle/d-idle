# Amazon bow upgrade: why the Short Bow was never replaced

> status: study plus fix, card amazonbowup (TASK-75544). Not verified live (merged, not verified live). Sources: amazonboss2 (finding 1) and amazoncast probes, the 6212 bot log (andyrecert cache, night-2026-12-23-R/SXAM6212).
Tags: V = read in code or log (file:line or line number), S = derived, U = unverified.

## Cause (V)

1. The Short Bow came from `gear.StartPurchases` once (`internal/gear/ammo.go:123-135`, V). After that nothing replaces a worn launcher:
   - the leveler never swaps a worn launcher: `internal/leveler/score.go:500` (`wOld.Ranged` empties the weapon and shield candidates; comment line 78 "Town owns those");
   - town does not either: `foundGear` skipped every filled weapon slot (`internal/town/rebuy.go:607`, `if filled && weapon { continue }` before this card);
   - the poverty rebuy fires only for an empty slot or a unfit weapon (`rebuy.go:127-134`, amazonrebuybot), and a Short Bow is fit (S).
2. Better bows were seen and sold. 6212 log: Hunter's Bow picked 04:54:55 (line 229168, rule g-poor-gear, "poor: junk gear sells for gold") and sold at 04:59:49 for 175 (line 256141); again at 05:07:02 and 06:12:39. Every `gear equip` line in the run reads `swaps null` (V, 18 lines); `chores done` skipped `equip (not needed)` (line 229300 region) because `foundGear` found nothing. Once the hero is not poor, a plain bow is `drop [C] Left alone: plain or inferior item` (line 164403 and others), so no bow is even picked up (V).
3. Candidate scores were not the blocker: with the knob off or on, a pack Hunter's Bow scores above the worn Short Bow (checked offline, S); the leveler would also not have swapped because of the launcher lift (wLauncher 1000, `score.go:31`) inside the 1.10 margin (`score.go:381`), a second, bot-lane gap, see below.
4. Stats were fine: str 40 dex 35 at clvl 10 (V, `rebuy: stock seen` line 239558) meets Hunter's Bow (str 20, dex 35).

## SoloLeveling (V, read-only checkout)

SL rates every weapon by its damage terms through `DynamicTiers.js` (skill bonuses on weapons divided by 4 for non-casters, line 409-413) with no launcher exclusion; the Amazon builds name bows in their NTIP lines (`config/Amazon.SoloPlay.js:170,316-331`, Witchyzon: diamond bow, Short Siege Bow). Our `gearscore` already weighs `Damage x AvgDamage` for melee/bow builds (`internal/gearscore/SOURCES.md` "Damage on weapons"). So the tier is "higher base damage in the same ammo family wins", which is what the fix does.

## Fix (hero lane, data from the bases, no class or skill id)

- `internal/town/rebuy.go`: `foundGear` calls `launcherUpgrade` for a filled weapon slot: when the worn weapon is a bow or crossbow, a wearable pack launcher of the same ammo family (quiver stays valid) with at least `loot.MinLauncherGain` (2) more average base damage is worn. Melee wearers never take this path.
- `internal/loot/wear.go`, `internal/loot/loot.go`: `Ctx.WornLauncher`/`WornLauncherDmg` (set when the bot decides gear and a launcher is worn); `fillsEmptySlot` keeps a same-family, wearable, non-low bow with more base damage (rule "empty slot"), so it is picked up instead of ignored or sold.
- Tests: `internal/town/amazonbowup_test.go` (Amazon upgrade; crossbow, equal, worse bow, Paladin melee, Amazon Scepter unchanged) and `TestWornLauncherKeepsOnlyBetterSameFamily` in `internal/loot/loot_test.go` (Amazon bow worn, Sorceress/no launcher keeps nothing, melee, low quality, Dex short).
- config_hash: effcfg --app --check reads 91c76e41246d, unchanged (no knob, table or preset touched).

## Bot half (not done here, bot lane `internal/leveler/score.go`), U

The leveler ignores worn launchers by design and the launcher lift (1000) sits inside the margin, so a leveler path could never upgrade a bow. Town now owns it, so this is optional. If wanted: in `chooseGear`, compare launchers with the lift removed (`n.Score-wLauncher >= (cur-wLauncher)*marginFactor+marginFlat` when both are `Ranged`), and add `wLauncher` back after `rescoreGear` (`internal/leveler/gearscore.go`) for `Ranged` candidates, because the gear score replaces the lift and would rank a Scepter (base 6.8) above a Short Bow (2.5).

## Live check (open)

An earned Amazon rerun should log `equip: found gear worn ... slot weapon` with a bow and `zone entry dmg` above 1-4 before the first board run (U).
