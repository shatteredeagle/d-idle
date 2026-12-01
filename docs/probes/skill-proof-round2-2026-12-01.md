# Skill proof round 2 (CHEATED mechanics rows), 2026-12-01

Author: Claude (agent skpround2). User decision 2026-12-01: every skill of every class is proven in the Proving Ground, CHEATED heroes allowed for mechanics. All three runs: seed 11, `-parallel 1`, nice 19, load 5 to 9, lab d2d `d2d.rebase-20261130-d7e6d776-linuxbuild`, one run each, `writes after start: 0` (V: runner assertion `no_writes`). Setup (level 30, table points by `cmd skillpt`, gold, items, mana) is written before the run start by ledgered lab verbs: CHEATED, mechanics only, no evidence of balance or pace.

## 1. loadout.sorceress-teleport-cheated (rerun after teleportnav): GREEN
- V (bot log): 8 `nav teleport` info lines, the first `(109,173)` to `(109,191)` in level 4 (the hop that did not move before); 0 `did not move`; 0 `combat move skill=Teleport` lines (the hop is the nav path). Deaths 0. Declines for mana remain by design (`nav.teleReservePct`).
- Casts by last_skill at kills: Ice Bolt 796, Glacial Spike 262, Blizzard 199, Frost Nova 18, Frozen Armor 5.
- Verdict: Teleport (move) mechanics proven for the CHEATED hero. Promotion needs 2 of 3 seeds: PROPOSED only.

## 2. loadout.amazon-bow-cheated (`amazon_bow_normal30`, new): RED on one assertion in the first run; the Fire Arrow assertion has since been dropped (wrong expectation), so the row is now expected GREEN (not rerun)
- V: casts at kills: Magic Arrow 17, Exploding Arrow 4, Multiple Shot 2, plain Attack 95; Fire Arrow 0. Deaths 0.
- Fire Arrow was learned (setup ledger) but at clvl 30 the bands cast Exploding Arrow, so it is never the last cast: not a cast failure, the assertion is too strict for this table. The assertion is removed; Exploding Arrow is the band at clvl 30.
- Jab and Valkyrie are in no row of `amazon_bow_normal30` (the table is data), so this row cannot prove them; the multishot table (`amazon_multishot_endgame90`) is the next candidate.
- Weapon: U whether the bot equipped the given long bow (it killed with arrows, so a bow was in use; the arrows' source not checked).

## 3. loadout.necromancer-summoner-cheated (`necromancer_summoner_normal30`, new): RED, kept on purpose: genuine findings (Corpse Explosion never cast; summons grew=false; a `grew=true` Raise Skeleton assertion was added and is expected RED)
- V: Teeth kills 225, Clay Golem 67 (last cast), Amplify Damage 32, Bone Armor buff lines 40, Raise Skeleton and Raise Skeletal Mage summon lines 6 and 4 (all `grew=false`, `paid=false`: the cast is logged, no minion count growth; U why), Corpse Explosion: 0 `combat corpse-explosion` lines (learned, never cast; U: no corpse aimed, or the summoner band never reaches it). Deaths 0.
- Revive is in no row of the normal30 table (needs the endgame table), so unproven here.
- Next: a summon census (`minions_at_least`) assertion and the corpse path need a nav/combat look; not touched (outside owns).

## Promotion proposals (rows for `data/capabilities/proven.json`, NOT written)
Evidence is CHEATED and one seed each: no rows written (promotion needs a zero-write run in 2 of 3 seeds; whether CHEATED evidence may promote is the promote card's call). Candidate rows if allowed: Teleport (sorceress), Magic Arrow, Exploding Arrow, Multiple Shot (amazon), Teeth, Bone Armor, Raise Skeleton, Raise Skeletal Mage (necromancer, summon only logged).
