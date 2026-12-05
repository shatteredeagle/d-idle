# Fixed gear tiers for the Necromancer (card necrotiers, 2026-12-04)

> status: current. Data: `data/gearTiers/necromancer.json` (format `didle.geartiers/1`, same loader as Paladin and Sorceress). Offline only: nothing ran in the game.

## What is Necromancer-specific
- Weapon: a wand (`wnd`, `ywn`, `bwn`, `gwn`), one-handed, no strength need (V `weapons.tsv` of the install), so the shield slot stays free for a Necromancer head (`ne1`, `ne3`, `ne5`; strength 12, 18, 25, V `armor.tsv`).
- Armour is limited by strength, not by the build choice. V from the plan rows of both candidate tables (`necromancer_leveling_normal30`, the Teeth and Bone Spear table, and `necromancer_summoner_normal30`, the current default; they buy the same strength): 15 base (V `charstats.tsv`), 35 at clvl 18, 47 from clvl 21. Each tier wears only pieces that fit that number: Leather Armor at T10, Breast Plate from T18 (Chain Mail needs 48 and never fits), Belt(M) at T18, Heavy Belt at T24 and T30.
- Belt: the arena stages the columns (`-belt hp1,hp1,mp1,mp1`, healing and mana), the file does not; the kit is 3 Antidotes and a Town Portal scroll as for the other classes.
- Both candidate builds work in the arena rows (`-build necromancer_leveling_normal30` or `necromancer_summoner_normal30`); the tiers do not depend on which one.

## What is not in it
- No unique, set item, rune word or affix roll: no give verb makes one deterministic (the gaps list names Maelstromwrath, Gravenspine, Wormskull, +skills wands, rings, amulet, merc gear). The tiers are white shop bases: the floor of what a player of that level can own (U for shop stock, V for the base levels).
- Entry blocks hold no gate number. Each is tagged U: the level is the tier's own floor, the purse is the earned-curve rule of the other classes (about 160 gold per tier level, U for a Necromancer), merc on and 6 potions as the provisional `summoner` row. The first Andariel level is measured by card necroarena.
- No combat profile, `encounters.json` or `actgates.json` is touched (cards necroboss and necroandy).

## Code change
`LoadGearTierFile` now refuses a tier without a right-hand weapon, torso, head, gloves, feet and belt (`requiredGearSlots`); Paladin and Sorceress already satisfy it. Tests: `internal/scenario/geartier_necro_test.go`, `cmd/d2scenario/bossarena_test.go` (`TestArenaNecromancerBothBuilds`).
