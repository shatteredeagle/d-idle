# Fight row RED on the rebase-20261130 d2d: diagnosis, 2026-11-29

> status: current (card fightrowdiag, TASK-1249, branch agent/fightrowdiag). Why Proving Ground row `combat.point-spell-hits` (Sorceress) went RED at step 0 of [image-rollout4-2026-11-29.md](image-rollout4-2026-11-29.md) on the rebased fork d2d. Fork line: [fork-rebase-20261130.md](fork-rebase-20261130.md). Tags: V = verified by a command on the worker host (said which), S = read in a doc, U = unverified. No game instance (i0..i5), sandbox, container or fork branch was touched; lab slot runs only.

## Binaries and bot (V)

| Name | File under the fork's `bin/` | sha256 | Line |
|---|---|---|---|
| OLD | `d2d.integrate-20261129-1475e482-linuxbuild` | `eaba5280` | `didle/integrate-20261129` `1475e4828` (what `d2dbot:devp30v` carries) |
| NEW | `d2d.rebase-20261130-d7e6d776-linuxbuild` | `6a0e3d85` | `didle/rebase-20261130` `d7e6d7769` = upstream main `10cc53438` + our carried commits |
| MERGE | `d2d.rebase-20261130-21f573ab-linuxbuild` | `2f479a58` | the merge commit `21f573ab4` alone (NEW without the Town strings fix `d7e6d7769`) |
| UPSTREAM | `build-upstream-10cc534/apps/d2d/d2d` (host build of the ctest round) | - | pure upstream main `10cc53438` |

Bot: `origin/main` `9a9b630c6` for every run (the image-rollout4 tree; result `prov.bot_sha256` `39bb980f...` on every row, V). Command per run: `PG_D2D_BIN=<binary> tools/provingground/run.sh -id combat.point-spell-hits -class Sorceress -seed <s> -parallel 1` (lockstep, nice 10, under `tools/agentrun.sh fightrowdiag`, lab directory `fightrowdiag/` on the worker host).

**UPSTREAM cannot run this row (V).** The scenario `needs: lab-verbs-attach` and d2scenario starts d2d with `--lockstep --lab-verbs` (`cmd/d2scenario/run.go:351`); both flags are fork-only (`apps/d2d/main.cpp` of the fork has them at 2220 / 2238, pure upstream's `d2d --help` lists neither). Without lockstep the run is not reproducible and without the lab verbs the setup (`debug points`, `debug goto 2`, `debug spawn fallen1 x14`) cannot be made. So the brief's step 3 (pure upstream through the same bot) is replaced by the argument in "Our carried patches" below.

## Per binary per seed (V where run)

| Binary | Seed 11 | Seeds 12-15 |
|---|---|---|
| OLD `eaba5280` | GREEN, 1 aim hit, digest `750f8ef19dc0b6f3` (image-rollout4) | not run: BLOCKED |
| NEW `6a0e3d85` | RED, 0 aim hits, digest `9862964af4b9eff9`, twice (image-rollout4) | not run: BLOCKED |
| MERGE `2f479a58` | not run: BLOCKED (12:25 to 12:48 EST, `d2dslot` admission, exit 124) | not run |
| UPSTREAM `10cc53438` | cannot run (above) | cannot run |

The sweep (`fightrowdiag/sweep.sh` in the lab directory, retrying every BLOCKED run) got no slot: slots 0 to 5 were held by long agents and slot 6 needs load1 per core at or below 2.0; load1 stayed 37 to 44 on 16 cores. It was stopped at handback. To finish it in a quiet hour: `tools/agentrun.sh fightrowdiag --ttl 6000 -- <lab dir>/fightrowdiag/sweep.sh "<bin>:<seed> ..."` (bin = the suffix after `d2d.` in the fork's `bin/`).

## Seed 11 in detail (V, the two image-rollout4 runs)

Files: `imgroll4/src/provingground-out/20261129-114429` (OLD, GREEN, digest `750f8ef19dc0b6f3`) and `20261129-114808` (NEW, RED, digest `9862964af4b9eff9`; the 11:17 NEW run has the same digest).

| Measure | OLD | NEW |
|---|---|---|
| fights (`combat fight area=` lines) | 43 | 32 |
| seconds in fights | 274 | 224 |
| casts in fights | 172 | 164 |
| casts per fight minute | 37.7 | 43.9 |
| kills | 100 | 90 |
| `cmd skill` commands in the journal: Attack (0) / Ice Bolt (39) / Frozen Armor (40) / Frost Nova (44) / Glacial Spike (55) / Blizzard (59) | 143 / 28 / 2 / 0 / 0 / 1 | 133 / 29 / 2 / 1 / 1 / 0 |
| aim summaries with a hit | 1 of 43 (`Blizzard:1/0/0`) | 0 of 32 |
| `combat out of mana: backing off` | 7 | 1 |
| `combat health ... castsPerMin` (last line) | 32.3 (windowSec 65) | 10.9 (windowSec 60) |

**The 3x cast drop is not real.** `combat health castsPerMin` is a rolling rate over the last 60 to 65 s of the run, not over the run; over the whole run NEW issues 166 skill commands against OLD's 174 (-5 %) and casts *more* per minute of fighting. NEW's last minute had less to fight (`killsPerMin` 5.9 vs 12.0 in the same window), which is what the window rate shows.

**What the row really measures.** Max mana is 35 (`zone entry ... mana 35/35`, both) and the hero has no mana potions (`kit: mana potions 0/2`, the planner's `warnings=mana_starved`), so the hero has one big spell's worth of mana per run, at the opening of the first fight; after that it is Attack and Ice Bolt. On OLD the opening is Frozen Armor then Blizzard at the pack (`cmd skill 59 27.7 49.5` at frame 1158) and that one cast is the row's only aim hit. On NEW the opening is Frozen Armor, Frost Nova at the hero (`cmd skill 44`, frame 1097) and Glacial Spike at unit 21 (frame 1115): the pack was already close, the nova rule won, and there was no mana left for a Blizzard for the rest of the run. Every earlier recorded run of this row (bot `3a674388b`, `88afb1633`, `dc12dbc47`, `a1c727c55`; d2d `3a73eca2`, `761793e3`) passed with exactly one aim hit too (V `imgroll3/`, `labops2/`, `labops3/` outputs). The row is a one-cast coin: GREEN iff the opening big spell is Blizzard.

## First divergence (V)

The journals (`.jnl`, response hashes per command) differ from the very first command, before the bot has sent any input: `state` at frame 0, then `dump items` and `monsters` at frame 119, the first read after the scenario setup (V, a per-line compare of the two journals). The bot logs' first difference is `worn at zone entry`: the same short staff (class 63) carries unit id 1 on OLD and 8 on NEW (V `worn: 4:1/63` vs `4:8/63`); the item list is the same classes. So the two worlds differ at game creation and join, before the scenario's spawn and before any bot command.

Upstream commits in `28a6c6491..10cc53438` that change exactly that (V `git show`, the pure upstream worktree):

| Commit | Date | What |
|---|---|---|
| `20c8377d9` | 11-27 | fight: the player's own seed, a game seed step at its join (save records take two steps each after it) |
| `134f4591b` | 11-28 | items: a new character's start items are made in its first game (two game seed steps each, FUN_00569f80) |
| `b111ff329` | 11-28 | items: a fresh character joining a game makes its start items there (the unit id shift above) |
| `47b2c72bc` | 11-27 | monsters: made units draw their stat init on their own unit seed (life, look, MonEquip; oracle 3250 cases) |
| `56ddd17ef`, `b86698e58`, `fd69a4304`, `cd96fb92b`, `25ba87a75`, `25f74d8b3` | 11-27/28 | merc seed, blow rolls, skill rolls, stun/auras, monster skills, burners: each moved onto its own unit seed |

All are game.exe fidelity work with oracles (S, their commit messages); together they move every draw of the game seed after join. The 14 spawned Fallen therefore get other seeds, lives and AI rolls, and stand closer to the hero at the opening on seed 11 (frame 1097: Frost Nova range on NEW, Blizzard range on OLD at the same hero position 27.5,47.5).

**Attribution (V for the place, U for the single commit):** the first divergence is in game creation and join, which the upstream seed-step commits above change; no carried commit of ours runs there. Which one of them alone flips seed 11 is U (a per-commit bisect needs fork-line builds with lockstep; not done).

## Our carried patches (V where said)

- `cmd select` refusal (forkcaps; the reason `coop_d2d` fails): carried on OLD and NEW alike (`coop_d2d` fails on the integration binary too, fork-rebase-20261130.md), so it cannot make an OLD/NEW difference. The bot never hit it here: 0 `not on the hero` lines in either seed-11 log (V `grep`), and the bot casts by `cmd skill <id> x y [unit]`, not by `cmd select`.
- Vault and item verbs: also on both lines; this row starts d2d without `--vault-verbs` (the bot logs `the vault is inert`) and buys by `shop` verb only in town; no verb runs between game creation and the first divergent read.
- The Town strings fix `d7e6d7769`: MERGE vs NEW on seed 11, see the seed table.
- The conflict resolutions of the round (item `record_flags` / `ForcedAffixes`, `Fight::land` journal note): the oracle and `test_start_items` pass on the rebase build (S, fork-rebase-20261130.md); nothing in the first divergence points at them.

## Verdict

**(a) with (c): an upstream fidelity change reshuffled the random stream and tipped a one-cast row; not our patches.** Evidence: the worlds differ at frame 0 before any bot input (upstream seed-step commits); the cast rate did not drop (the 3x was the last-minute window metric; whole-run skill commands -5 %, casts per fight minute +16 %); the row's pass on every recorded binary hangs on one opening Blizzard with 35 mana and no mana potions. The seed sweep that would turn (c) from S into V was BLOCKED.

Recommendation: **accept the new line** for the rollout, after the coordinator either (1) runs seeds 12 to 15 on OLD and NEW when load allows (accept if both lines show a mixed GREEN/RED pattern), or (2) treats this row as not a rollout gate until it is made robust on the bot/scenario side, not the fork side (give the scenario mana potions or more mana, or assert aim hits over several seeds). No fork fix is indicated; `cmd select` and the vault/item verbs are ruled out.
