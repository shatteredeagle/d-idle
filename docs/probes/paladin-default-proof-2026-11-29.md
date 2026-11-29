# Paladin default build: Blessed Hammer, Holy Shield (card skp-paladin-default, TASK-1291)

> status: current (agent skp-paladin, branch agent/skp-paladin). No live run was made by this card (see section 1). Tags: V = read in the repo or on the worker host on 2026-11-29; U = unverified.

## 1. Blessed Hammer: owned by the paladinlate run, not duplicated here

- V: the played-clone route exists on branch `agent/paladinlate` (not yet on main): scenario `loadout.paladin-example-clone`, `pre.from_save: pal-canary-clvl20` (corpus set, clvl 20, provenance played-clone, EARNED), seeds 11 to 13, 1400 virtual min. Its three seeds were running on the hidden lab slots at the time of this card (registry shows agent `paladinlate` alive, run folder `d2d-lab/paladinlate/out1`, a first 3-seed launch had Might and Prayer assertions RED in seed 12 after a short cut).
- The scenario asserts Blessed Hammer (plan clvl 21) and Concentration (23) from the bot's own lines. A second run of the same row by this card would only compete for the three lab slots and produce the same evidence, so no run was started and no promotion row is written for Blessed Hammer here. The promote card takes it from the paladinlate result (2 of 3 seeds, writes after start 0). writes after start: n/a (no run).
- U: whether a clvl 20 clone reaches clvl 21 inside the budget on 2 of 3 seeds (paladinlate's own budget probe: about 60 XP per virtual minute in the cellars, clvl 21 needs about 94k XP more).

## 2. Holy Shield: dead on the default build (V)

- The default Paladin plan table `paladin-normal30-v2` never spends a point on Holy Shield (prerequisites Charge and Blessed Hammer, clvl 24, `internal/leveler/palprobe_test.go`; rows 24 to 30 are Blessed Hammer). The loadout example lists it in the buff group, so it is never cast on the default build: paladin-proof-2026-11-29 section 4 (0 casts in 3 of 3 seeds).
- A longer run or a clvl 20 clone does not change this: the clone learns skills from the same table. The only shipped table that learns Holy Shield is the hammerdin build (`internal/leveler/hammerdin_test.go`: Holy Shield 1), a different matrix row (`paladin / hammerdin`).
- Recommendation: block Holy Shield on `paladin / (default)` (card skb-paladin-dead, not done here), or prove it on `paladin / hammerdin`. Not blocked by this card.

## 3. Thorns and Charge (confirmed from the card note, not retried)

Thorns: dead by data (no table learns it; ladder lists it after Might). Charge: capability driver `none`, gap row behind `combat.deliveryUpkeep` (dark, default 0). Both stay as the matrix records them; no run attempted.
