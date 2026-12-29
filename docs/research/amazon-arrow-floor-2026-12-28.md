# Amazon arrow floor and the stall exit (2026-12-28)

> status: research note, card amafloor. Read-only; no play code or data changed. Tags: V = read in a log or a source line, U = computed by me or unverified. Follows [amazon-ammo-gate-2026-12-28.md](amazon-ammo-gate-2026-12-28.md) (queued as amasupply); lane-lab's gold-flow table corrects one line there: gold 1697 to 180 on arm 129381 at ages 25 to 37 was banking, not spending.

## 1. What town.ammoFirst already does (V: internal/town/ammofirst.go, internal/resource/poverty.go)

- With knob `town.ammoFirst` 1 and rounds at or under the class reserve (supplypolicy.json, Amazon `ammoFirstQty` 60), the visit buys arrows (81 gold for the full stack, V test comment) before potions and Town Portal scrolls, and the poverty kit counts the arrow price. That is the "arrow floor before potions and TPs".
- It also feeds `AmmoEmpty`, which is ONLY set when the knob is on (`AmmoFirst` returns the zero value otherwise). With the knob off, the poverty code never knows the quiver is empty, so the "no ammo and no gold: any loot is worth a sell trip" rule (`PovertyAdvice`, sellMin 1) never fires. That is the selling rule for the stall state, and it is already built behind the same knob.

## 2. The stall: the bank is not the lever (V: minute lines, four Amazon arms)

Minutes with ammo 0, gold under 81 and stash gold of 81 or more: 0 on all four arms (129379: 3141 minutes with ammo 0 and gold under 81, all with stash under 81; 129378, 129380, 129381 the same). The stash is empty in the stall, so "keep a banked reserve instead of spending to 0" cannot help there; the withdraw log line reads "no withdrawal for the shop, stash gold reads 0" (V, arm 129379).

Arm 129379 ran ammo 95 and gold 51 at age 86, ammo 0 and gold 21 at age 150, and stayed there to age 709 (V). She was under the arrow price (81) while she still held 95 rounds, so the 60-round reserve triggers too late: by the time rounds are at or under 60 the purse is already gone to potions and scrolls on the earlier visits.

## 3. Is there a non-ammo fallback? No (V: poverty.go, fight.go, gearcheck.go)

- `PovertyAdvice` ends in `PlayLean` with the reason "no ammo and nothing to sell: needs a fallback attack (bot lane)": the fallback is a stated gap, not code.
- With an empty quiver `gear.SkillUsable` removes every bow skill, `fight.go` swings the basic attack, and the arm shows kills flat (129379: 736 kills from age 91 to 709), so a bow swing does nothing (U: kills flat is the evidence, the mechanic is not read in the game).
- Jab is in the multishot profile band but needs a spear or javelin (skills.txt itypea); the bow Amazon carries neither, so a fallback needs a WEAPON choice (equip a spare melee or thrown weapon when the quiver is empty and gold is under the arrow price). That is play code in the hero lane and a separate card after the lab verdict.

## ONE proposed data change (hero-lane path, proposed text only)

`internal/town/supplypolicy.json`, Amazon row: `"ammoFirstQty": 60` becomes `"ammoFirstQty": 140`, the ammo trip line (`ammo low` at 140 rounds, V `internal/town/ammo_test.go`). Then every visit the ammo trip itself caused buys arrows before potions and scrolls, instead of only after the quiver has fallen to 60. The knob is default 0, so the file changes no default behaviour; `TestAmmoFirstNeed` cases "bow 100 on" (want false today) and a new "bow 141 on" would be edited in the same hero-lane card.

## Arm spec for lane-lab (night after the town.ammoFirst=1 arm)

Row `level.fresh-andariel-amazon-b`, seeds 129378 to 129381, Earned, arm knob `town.ammoFirst=1` and the branch build with Amazon `ammoFirstQty` 140, plus `bot.deathPauseResumeMin=30`. Compare with the plain `town.ammoFirst=1` arm: if 60 still stalls and 140 does not, 140 is the value. Pass: no run at 0 arrows under 81 gold for more than 60 vmin; kills per hour above 300 in the first 1000 vmin; clvl at 1000 vmin in the green band.

## Not examined

What the early visits bought (Town Portal scrolls are 47 percent of buys per lane-lab); the equip step for a spare melee weapon; whether the hero lane wants the `ammoFirstQty` edit or a per-class reserve table.
