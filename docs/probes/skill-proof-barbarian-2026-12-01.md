# Skill proof: Barbarian frenzy build, 2026-12-01

Author: Claude (agent skpbarb). Card TASK-1475 (covers the frenzy part of TASK-1299/1300). User decision 2026-12-01: every skill is proven, CHEATED hero allowed, mechanics only, never evidence of balance. One run, seed 11, `-parallel 1`, nice 19, load 9, lab d2d `d2d.rebase-20261130-d7e6d776-linuxbuild`, 1115 s wall, 120 virtual min.

Row: `loadout.barbarian-frenzy-cheated` (tools/provingground/scenarios/skpbarb.json). Build `barbarian_frenzy_guide` (the one build with Frenzy, Double Swing, Shout, Battle Orders and Bash points at clvl 30; the default table has no Frenzy/Shout/Battle Orders points, the warcry table has only Bash and Battle Cry/Orders before War Cry unlocks at 30). Setup before runstart: clvl 30, table points, 30000 gold, tome, max mana 235, two hand axes in the pack.

Command: `env D2BOT_RUN=skpbarb PG_DIR=... PG_D2D_BIN=<lab d2d> PG_DATA=... tools/agentrun.sh skpbarb --ttl 3600 -- nice -n 19 tools/provingground/run.sh -id loadout.barbarian-frenzy-cheated -class Barbarian -seed 11 -parallel 1`

## Result (V: bot log and results.json of the run)
- writes after start 0; deaths 0; about 1065 kills (minute counter); `class-aware start ... barbarian/frenzy`.
- Kills by last_skill: Double Swing 1136 lines, Battle Orders 22, Shout 8, Frenzy 0.
- Buff lines: Battle Orders 204, Shout 308.
- First run was RED only on my Frenzy assertion (assertion was wrong, not a bot fault); row now asserts Double Swing, Battle Orders, Shout.

## Per skill
| Skill | Cast evidence | Verdict |
|---|---|---|
| Double Swing | 1136 kills as last cast | cast, one zero-write run |
| Battle Orders | 204 buff lines | cast |
| Shout | 308 buff lines | cast |
| Frenzy | 0 casts | BLOCKED: hero-builder gap |
| Bash | not the last cast in the frenzy bands | not provable here; needs the default-build row at clvl < 6 or a band without Double Swing |
| Leap Attack, Whirlwind | no driver | unsupported (card skb-unsupported) |
| War Cry | clvl 30 skill of the warcry build | not run (one row per class today) |

## Why Frenzy did not cast (V: log "gear advice: the bot never changes equipment", setup.go)
The bot's dual-wield rule (internal/combat/gearcheck.go) casts Frenzy only with a melee weapon in each hand. The bot never equips, and the scenario setup can only place items in the pack (`where` pack or ground; others are "no setup verb known"). So the axes stayed in the pack. Needs a setup verb (or `item.equip` lab verb in setup) outside this card's owns: not patched.

## Proposed proven.json rows (NOT written; promotion needs 2 of 3 zero-write seeds)
barbarian/frenzy: Double Swing, Battle Orders, Shout (1 of 3 seeds so far). Frenzy, Bash, War Cry, Leap Attack, Whirlwind: no row.

## Rerun with the axes worn (card setupequip, 2026-12-01, V: bot log of the run)
- No new verb was needed: `pre.worn` (give, then `item equip <id> <slot>`, ledgered SETUP, CHEATED) already existed; the row now wears `hax` in rhand and lhand (slots 4 and 5 in the ledger).
- Seed 11, writes after start 0. Kills by last_skill: Frenzy 1658, Shout 27, Battle Orders 10, Double Swing 0 (Frenzy takes the band). So Frenzy casts and kills; loadout.barbarian-frenzy-cheated asserts it.
- Open: the bot log has `cast expect failed ... no_effect` for Frenzy (144), Battle Orders (103) and Shout (124), flagged defect:true; not investigated here (the casts still kill / buff).
