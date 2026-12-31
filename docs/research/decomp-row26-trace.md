# Arrows and quiver (Amazon): game.exe 1.14d vs the d2d fork vs our bot (decomp-queue row 26)

> status: finished 2026-12-26 (agent decomprow-26, Sonnet). Offline, reading only; no oracle built (see "What needs an oracle"). Nothing pushed or posted. Tags: V read (disassembly, upstream `tools/emu/disasm.py`, this run), V run (game.exe code run under unicorn; none for this row), D (patched 1.14d tables via mpq-cat, `Id`/header checked), S (a record of ours or the fork source, named), I (inferred), U (unverified). Names in `FUN_` form; D2MOO names from docs/research/data/d2-symbols-1.14d.tsv (lookup aid only).

route: read (data D for the price inputs)

## Verdict

1. Ammo is one point of the quiver's quantity stat (0x46) per shot, taken when the missile is created; the shot does not exist without it (Q1).
2. At 0 ammo the hero cannot attack at all: the Attack skill and every Amazon bow skill refuse to start (no melee bash, no shot) (Q2).
3. An empty quiver is not kept: it is destroyed and, when the item type's Reload column is set (it is, for arrows and bolts), the first non-broken stack of the same code in the PACK is equipped into the same slot automatically. So the game does auto-refill from the inventory, once, from a second stack (Q3).
4. A quiver equips only with a weapon in the other hand that shoots its type; arrows picked up merge into the equipped quiver first (Q4).
5. Arrow price: base = cost x quantity / 1024 with cost 256 (D), so 0.25 gold per arrow before the NPC multiplier; repair / refill price is flat per quiver (S, price-trace.md) (Q5).
6. Open (U): whether Multiple Shot spends one ammo per arrow or per use (Q1).

## Q1 how a shot consumes ammo (V read)

- FUN_0056c310 (`BowDecreaseQuantity`): reads stat 0x46 of the ammo item, subtracts 1, clamps at 0 (a read of 0 sets a "was empty" flag and returns 0), writes it back through FUN_00627260 (0x56c353) and sends the stat update, then sets stat 0x48 (durability) to FUN_00625e00's value (the item's max, 0x56c39f). It returns the quantity BEFORE the shot (`lea eax,[edi+1]` 0x56c3d7), 0 if it was already 0.
- FUN_0056c3f0 (`RemoveQuanityOnUse`) picks the item: for a player only (`cmp [edx],0`), the active weapon (FUN_00535bc0); when the weapon is a bow or crossbow (ItemTypes rows 27 bow and 35 xbow, D, by FUN_00629bb0 at 0x56c418 / 0x56c42e) any stackable item in body slot 4 (right hand) first, else slot 5 (left hand); for any other weapon the stack must be the weapon itself (a thrown weapon). "Stackable" = Weapons +0x132 (FUN_006289f0) or Misc +0x10 (FUN_0062ba80) or stat 0x7d (item_throwable, D: ItemStatCost id 125). It then calls FUN_0056c310.
- The caller that matters: FUN_0056ecb0 (`CreatingAMissile`): its last stack argument ([ebp+0x24]) is "spend ammo"; for a player with it set it calls FUN_0056c3f0 and returns 0 (no missile) when the answer is not above 0 (0x56edac..0x56edb7). So the quantity must be at least 1 BEFORE the shot, and the shot takes it.
- Plain attack (do 1, FUN_0056f070): FUN_00645f00 (`SKILL_GetArrowModifierSkill`) gives the missile: stat 0x9d (item_magicarrow, 157) on the unit's gear -> missile 27 `magicarrow`, spends NO ammo (the call with 0, 0x56f0e9..0x56f103); stat 0x9e (158, item_explosivearrow) -> missile 0x29; none -> arrow / bolt. Every result other than 0x1b is created WITH the ammo flag (0x56f0c0..0x56f0d7). So explosive arrows and plain arrows cost 1, magic arrows 0. (S: the fork's `Fight::needs_ammo` has the same rule.)
- Amazon skills: Skills.txt (D, patched stack) rows with `srvstfunc` 4 and `decquant` 1: Fire Arrow 7, Cold Arrow 11, Multiple Shot 12 (do 8), Poison Javelin 15, Exploding Arrow 16, Lightning Bolt 20, Ice Arrow 21, Guided Arrow 22 (do 10), Plague Javelin 25, Immolation Arrow 27, Freezing Arrow 31, Lightning Fury 35. The generic missile do FUN_0056f7f0 spends the ammo with the skill's decquant flag (mask [0x6ce268] test at 0x56fa84, call 0x56fa8e), once per missile it creates, but the exact loop (whether Multiple Shot's several arrows each take one) was not resolved: **U** (the `[ebp-0x14]` first-pass flag at 0x56fa51 guards it). Strafe / Arrow Attack have their own FUN_005daa40 / FUN_005dacd0 (decquant at 0x5daaa8, 0x5dae1d), not read.

## Q2 behaviour at 0 ammo (V read)

- FUN_0056ca40 (`SKILLS_SrvStFn01_Attack`, the start function of Attack and Left Hand Swing): when the weapon is ranged (FUN_0064f460) it calls FUN_0056c4e0 (`SKILLS_CheckThrowableAmmo`); a 0 answer runs FUN_00580310 and FUN_00580380 (the spent-stack handling, Q3) and the function returns 0 = the skill does not start. The same check is the start function 4 of every row in Q1 (FUN_005da8b0 at 0x5da8b8).
- FUN_0056c4e0: monsters pass; the weapon is found (FUN_00535bc0); for a launcher (ItemTypes Shoots field +0xc non-zero, FUN_0062e6f0) the item in slot 4 then slot 5 (the same predicate as Q1) is checked with FUN_0062a310: quantity (0x46) above 0 -> ok; else stat 0x7d set -> quantity written 0 and ok; else the item's max stack (FUN_006295b0) above 0 -> ok; otherwise no. A weapon with stat 0x9d (magic arrow) passes with no ammo item at all (0x56c55c..0x56c562; guarded by a skill flag test FUN_00643ce0 0x640, meaning of that flag U).
- Result: a bow with no arrows (no quiver, or an empty one) cannot shoot and cannot bash; the client sees no attack. There is no fallback to melee (I: nothing in FUN_0056ca40 offers one).

## Q3 quiver loss and auto refill (V read)

FUN_00580030 (called from FUN_00580310 when the stack ran dry): for a stackable / throwable item or one with stat 0x7d, only at quantity 0 or less (0x58005e..0x58006a):
- stat 0x7d set (a throwable with the stat): stays in the slot at quantity 0, nothing else (0x58007c..0x58008e);
- a weapon (ItemTypes row 45 weap) with magic or better quality (FUN_0062a0f0): it breaks and stays (flag 0x100) unless already broken (0x580091..0x5800d3);
- otherwise (arrows, bolts, normal throwing stacks): `FUN_00560cd0` takes it off the body slot and `FUN_00628170` destroys it; then if the item type's Reload column is non-zero (FUN_0062e7e0 = ItemTypes +0x11, `Reload`; D: bowq and xboq rows have Reload 1; the throwing types differ) FUN_0063cd80 walks the inventory for the first item of the same code that is not broken (flag 0x100, 0x580159) and FUN_00562a30 equips it into the same slot (0x5801a5..0x5801b2); if none took it and the type's ReEquip column (+0x12, FUN_0062e830) is set FUN_0057ff70 re-wields the kept weapon.
So: the empty quiver vanishes; a spare stack in the pack becomes the quiver at once (needs the usual wear requirements, and the cursor must be empty: FUN_00560cd0 refuses with an item on the cursor, 0x560d23, S the fork's comment); with no spare the left hand is simply empty and the next shot is refused (Q2). Arrows and bolts are not interchangeable (the code is the match: same `aqv` or same `cqv`). S: the fork has the same logic (`Fight::out_of_ammo`, missiles.cpp:236-290, `rules::spent_fate`), written from these functions.

## Q4 equip, pickup, merge (V read)

- The quiver's ItemTypes row: `bowq` (arrows) / `xboq` (bolts), Body 1, BodyLoc1 rarm, BodyLoc2 larm, `Quiver` column `bow` / `xbow`; bows have `Shoots` `bowq` (D). FUN_0062e740 / FUN_00628480 read ItemTypes +0xe (Quiver), FUN_0062e6f0 +0xc (Shoots).
- Worn requirement FUN_0055db00 (S, via the fork's `requirements_hold`, `rules.cpp:1255-1275`): a quiver stays worn only while the other hand holds an item of its bow's type. Auto equip on pickup (FUN_0055d710 mode 0): ammunition only with a weapon in the hands that shoots it. D: Arrows level 0, levelreq 0, no stat requirement.
- Pickup merge FUN_0055d0d0 (V read 0x55d0db..0x55d1d0): a picked stack of a type with Quiver (FUN_0062e740) first looks for a stack among the EQUIPPED items (FUN_0063c2f0), then the inventory (FUN_0063c200); it tops that stack up to its max (FUN_006295b0: 350 arrows, 250 bolts, D misc.txt maxstack) and the remainder stays as the picked item. So picking up arrows with a bow and quiver worn refills the quiver to the max automatically; with a full quiver the new stack goes to the pack (and is the spare of Q3).
- Cap: Arrows maxstack 350 (spawnstack 200, minstack 100), Bolts 250 (150, 60) (D).

## Q5 vendor price (S, D)

price-trace.md (V run, 100,000 of 100,000): for a quiver Buy = Sell = cost x quantity / 1024; Repair (refill) = cost x maxstack / 1024, flat, before the NPC multiplier. Misc.txt cost: Arrows 256, Bolts 256 (D). So 100 arrows = 25 base, a full 350-arrow quiver = 87.5 base, a full bolt quiver (250) = 62.5, refill of an empty or short quiver = 87.5 / 62.5 (I: the price model's "R stays the full base" for quivers, pr-price2-proof.md; the refill gate FUN_0062e660 is the restock test, S). NPC multipliers (npc.txt) and the vendor stock are not part of this row: U which vendor sells how many per visit (S: Charsi's Misc tab sells arrows and bolts, `internal/town/ammo.go:16`, V live). Whether the sold stack is full or random size: the fork's vendor fills a "permanent quiver" to max (`vendor.hpp:57`, S, not re-read in game.exe: U).

## d2d (the fork, S + V read of 8bcc0825a)

Matches Q1..Q4: `ammo_index`, `needs_ammo`, `spend_ammo`, `out_of_ammo` (reload from the pack, break, stay), `requirements_hold`, pickup merge (rules.cpp:3139) are written from the functions above with addresses. Unchecked by a differential against game.exe (V read only): no tools/emu cell runs FUN_0056c4e0 / FUN_0056c3f0 / FUN_00580030.

## Deviations (d2d against game.exe)

| id | Rule | Tag | Differential |
|---|---|---|---|
| D1 | none found in Q1..Q4: the fork's port equals my read | V read both sides | no: could be built (see below) |
| D2 (open) | Multiple Shot / Strafe ammo per arrow vs per use | U | build: run FUN_0056f7f0 (and FUN_005dacd0) with a player unit whose quiver holds N, count missiles created and the quantity after; oracle = game.exe's quantity |

No PR candidate (nothing proven).

## Bot findings (described, not changed)

- B1 `internal/town/chores.go:131` ("an empty quiver is a dead hero") and `internal/combat/weaponstate.go:35-60` (`WeaponStateOf`: a launcher whose off hand is not its own quiver counts 0): right for "no quiver in the left hand", but the premise "a quiver at 0 stays equipped" never happens in game.exe: the quiver reaches 0 and is gone. A watcher that waits for `OffhandQty == 0` finds an empty slot (or the next stack already in) instead. The signal is "left hand empty or a different stack than a moment ago", not 0. U which of the bot's readers still look for a zero quantity (`internal/gear/ammo.go:107`, `gear.AmmoIsLow`).
- B2 `internal/town/ammo.go:98-102` (`AmmoPlan` drops purchases whose code is in the pack: "equip it instead"): correct, and the game does that equip itself when the quiver runs dry (Q3), so a second stack bought and left in the pack is a free refill; the plan should buy the second stack BEFORE the first runs out (`gear.LowAmmo`). The wear step of `ammo.go:173-215` still needs the bow's quiver requirement (Q4): a quiver in the pack with no bow worn is not equipped by the game either.
- B3 `internal/combat` / the weapon-state minute line: at 0 ammo "no bound attack skill" (ammowire card TASK-75864's trigger) is the true state: Attack and every `decquant` skill refuse to start (Q2). There is no melee bash to fall back on: a bow Amazon with no ammo must not fight, only flee (consistent with ammofirst: arrows are bought before potions).
- B4 magic-arrow gear (stat 157) shoots without ammo; the bot's `WeaponStateOf` counts 0 ammo for such a bow with no quiver. Rare (no 1.14d table gives the stat on an Amazon item, I), not worth a rule.
- B5 price: any estimate of the arrow line should use 0.25 gold per arrow base times the vendor multiplier, flat refill price per quiver; U which formula `gear.Purchase` / `reserveForAmmo` (`internal/town/ammo.go:281`) uses for the gold reserve.

## What the bot and the drills should expect

- Bow with N arrows: N shots (plain and explosive 1 each, magic-arrow gear 0); the (N+1)th attack does not start.
- Quiver hits 0 with a same-code stack in the pack: the stack is in the left hand on the next tick; with no stack the left hand is empty.
- Picking up arrows with the quiver worn tops it to 350 (250 bolts) before anything goes to the pack.
- A quiver cannot be worn without the bow; bolts do not feed a bow.

## What needs an oracle (cell for lane-lab)

Reading settles Q1..Q5 except the per-arrow count of multi-arrow skills (D2). The cell: `tools/emu/sk_ammo.py` on the SKMANA pattern: a type-0 unit with an inventory (slot 4 bow, slot 5 quiver code `aqv` quantity N), hook the stat getters FUN_00625480 / FUN_00625500 / FUN_00627260 and the inventory finders FUN_0063bde0, run FUN_0056f070 (plain) and FUN_0056f7f0 with the Multiple Shot row (Skills.txt id 12, decquant 1), and read the quantity stat and the count of FUN_0059fa30 (missile spawn) calls; compare with d2d's `Fight::spend_ammo` driven through the fork. Second cell: FUN_00580030 with a spent quiver and a spare stack to count the reload (verifies Q3 by run).

## Drill recipe (lab; not run)

1. Amazon with a Short Bow, a quiver of 3 arrows, a second stack of 10 in the pack: shoot 3 times (`debug` verbs of docs/forkdbg.md to read stat 0x46), expect quantity 2, 1, 0 -> on the 3rd shot the left hand holds the 10-stack at the next tick (Q3).
2. Same without the spare: the 4th click does nothing (no missile, no bash, mode stays NU).
3. Multiple Shot with 5 arrows: read the quantity after one use (settles D2).
4. Drop the quiver on the ground and walk over it with the bow worn: expect auto equip into slot 5 (Q4); with the bow in the pack: no equip.
5. Pick a 100-stack with a 300 quiver worn: expect 350 / remainder 50 in the pack.

## Matrix updates

No sorceress matrix row applies. For an Amazon matrix (docs/research/sorc-skill-matrix.md has none): rows "bow shot: -1 quantity at missile creation, magic arrow 0", "0 ammo: attack refused", "empty quiver: destroyed, pack stack of the same code takes the slot (Reload 1)".

## Glossary (missing terms for the coordinator)

"spent stack" (a quiver or throwing stack at quantity 0), "Reload / ReEquip" (ItemTypes columns +0x11 / +0x12), "pack" vs "inventory" (the Inventory panel grid).
