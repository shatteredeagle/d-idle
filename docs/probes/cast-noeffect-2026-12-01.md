# Cast expectation no_effect lines, 2026-12-01

Author: Claude (agent castnoeffect). Card TASK-1480. Mechanics only: every hero below is a CHEATED clvl 30 setup (max mana set to 235), never evidence of balance.

## What the check is (V: internal/combat/expect.go)
After every paid cast (cost > 0) the Fighter records the mana pool and, once per tick, compares it with the fresh player. Met when `pool_at_cast - pool_now >= cost`. After the cast window (cast length plus slack) without that, the failure is classed no_mana, cooldown, los, cut (known before or at the hit) or `no_effect`, which the line flags `defect:true`. It changes no decision (card breakerdrop).

## Evidence
One rerun, `loadout.barbarian-frenzy-cheated` seed 11, `-parallel 1`, nice 19, load 9, GREEN, with the failure line extended by `cost`, `mana_cast`, `mana_low`, `mana_now`, `mode` (V: the run's bot log). 382 lines: Frenzy 144, Shout 130, Battle Orders 108 over the run.
- Pool 310 to 317 (clvl 30 Barbarian, real max above the 235 setup value). Typical lines: Frenzy cost 2, pool 310, low 309, now 310; Shout cost 6, 317, low 313, now 313; Battle Orders cost 7, 317, low 312.
- The pool did drop in 173 of 382 lines (low below the pool at cast) but by less than the cost: regeneration runs during the cast window (about 2 to 4 mana per window on a pool of 300; S: D2 regen scales with max mana).
- 116 lines (Shout, Battle Orders) start with `mana_cast 235`, `mana_now 310 to 317`: the pool jumped up by the setup max-mana write refilling it, so no drop is visible (harness artefact, the first casts after the start).
- 93 lines show no drop (Frenzy 59): cost 2 on a pool of 317 whose regeneration refills it between two ticks. Frenzy killed 1658 times as the last cast (card setupequip), so the cast lands: these are the same masking.

## Other proof runs (V: counts of `cast expect failed` per skill in the bot logs of the 2026-12-01 proof runs on the worker host)
no_effect appears for cheap or buff skills of every class and never as defect:true on a skill that did not also show OK casts in the same run, except where noted: Sorceress Ice Bolt, Frozen Armor, Glacial Spike, Blizzard, Static Field, Frost Nova, Charged Bolt (fresh hero too: 10 percent); Paladin Smite, Blessed Hammer; Necromancer Teeth, Amplify Damage, Bone Armor, Clay Golem, Raise Skeleton, Corpse Explosion; Assassin Quickness, Fire Trauma, Wake of Fire Sentry. Skills with ok 0 for the whole run (Amplify Damage, Quickness, Fire Trauma, Bone Armor, Clay Golem, Blessed Hammer in one run) are NOT explained by this finding: U, they may be real (mana charged at another time, or no cast) and need their own trace. The new fields on the line give that trace on the next run.

## Verdict
Case (a), false alarm of the check, not a played-hero defect: the casts land (kills and buff lines) and mana is spent; the expectation ignores regeneration and refills.

## Fix (bot, small)
- Met also when the pool dropped at all by the end of the window (`expect.go`, comment says why).
- New non-defect reason `refill` when the pool rose by 20 or more (potion, setup refill) and never dropped.
- A cast with no drop and no refill stays `no_effect` / `defect:true`, so a cast that does not land is still visible.
- Residual: a very cheap skill on a big pool can still show no drop (regen inside one tick); the line then says so with `cost`, `mana_cast`, `mana_low`; not hidden.
- Tests: `TestExpectRegenAndRefillAreNotDefects` on the Sorceress (Frost Nova) and Paladin (Zeal) harness.
- Not a fork or upstream matter: nothing to post.
