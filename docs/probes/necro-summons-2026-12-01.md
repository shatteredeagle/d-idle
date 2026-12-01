# Necromancer summons did not grow, Corpse Explosion never fired (2026-12-01)

Author: Claude (agent necrosummons). Source: the skpround2 run of `loadout.necromancer-summoner-cheated` (`necromancer_summoner_normal30`, CHEATED clvl 30, seed 11, 120 virtual minutes) and one rerun of the same row (`-parallel 1`, nice 19, load 11, `writes after start: 0`, lab d2d `d2d.rebase-20261130-d7e6d776-linuxbuild`). Mechanics only, no balance evidence. The rerun used the row commit 393c4b2e7 cherry-picked into a throwaway worktree, plus this branch's extra log fields.

## Verdicts
1. **Summons "never grow": SETUP problem plus a silent fallback (bot, fixed as visibility).** V (rerun log): `combat minion read failed ... debug minions needs d2d --read-combat`. The row has no `read.*` need, so `cmd/d2scenario` (`withRead`) starts the bot's d2d without `--read-combat`. The census then falls back to the snapshot, which cannot see the hero's owned minions on d2d (docs/d2d-backend.md: owner links missing, U). The census is blind: `minions=0 grew=false` on EVERY summon line, Clay Golem included (186 lines, 89 paid, 0 grew in the rerun). So the casts were not shown to fail; the counter cannot count. Before the fix nothing in the log said the read had failed.
2. **Corpse Explosion 0 casts: a consequence of 1 (bot logic is right).** V (code): `necroTick` asks `planSummon` first and only then `corpseExplode` ("runs only when no summon is wanted"). With a blind census no golem or skeleton is ever "present", so a summon is wanted whenever a corpse is in reach and Corpse Explosion is never reached. With the real census the skeleton cap (`capSeen`) ends the summons and the explosion path opens. Not a profile gap: the profile has the `corpseAims` row (`corpseNearPack`, radius 6, minHit 2) and `necro.explosion`. U: whether it then fires on d2d needs the rerun with the flag.
3. **Mana is a second, setup-driven limit (U how much).** V: max mana 31 at clvl 30 (the CHEATED setup gives 3 Energy, the table's "mana only to re-raise" choice); Clay Golem costs 15, Raise Skeleton 13 (logged `cost`), mana sits at 0 to 22 and 120 mana potions were drunk. Corpse Explosion needs `cost*2 <= mana`. Of 6 Raise Skeleton casts one paid; the others were cast with mana 16 to 17 (cost 13) and mana did not drop (`paid=false`, "cast expect failed no_effect"). Why a cast at mana 16 sometimes pays and sometimes not is U (a corpse already taken or not raisable, or a d2d refusal); no evidence for an upstream draft yet.
4. d2d limitation: none shown. Nothing here is evidence for a fork or upstream draft.

## Changed (internal/combat)
- `combat summon` and `combat minion` lines now carry `cost`, `mana`, `manaAfter`, `corpse`.
- A failed engine census read logs `combat minion read failed, snapshot census used` once per distinct error (necromancer `census` and the generic `minionCensus`, so Assassin and Druid-style groups too). Tests: `TestCensusDiffNecromancer` (updated), `TestMinionReadFailLoggedAssassin`.

## Proposed for the owner of the row (agent skpround2 / tools/provingground/scenarios/skpround2.json, not touched here)
- Add `"needs": ["read.minions"]` to `loadout.necromancer-summoner-cheated` and an assertion `minions_at_least` (for example 3) beside the existing `combat corpse-explosion` line, then rerun once. Expected: the census sees the army, the golem is cast once instead of 186 times, Corpse Explosion fires or `combat hold` says why (also set knob `combat.deliveryUpkeep` 1 or 2 for hold lines; at 0 holds are not noted).
- Consider more Energy for this CHEATED setup (31 mana cannot sustain the army plus Teeth).

## Rerun
Same numbers as the original (deterministic): Raise Skeleton 6 lines, Skeletal Mage 4, grew 0 everywhere, Corpse Explosion 0, RED on the explosion assertion. `writes after start: 0`. Processes: one agentrun-started run, ended; nothing left.
