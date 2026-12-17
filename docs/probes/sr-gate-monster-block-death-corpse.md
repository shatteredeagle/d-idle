# sr-gate: the "nothing else moved" gate for monster block (r4) and death corpse (r3), run with the scenario runner

> status: current, 2026-12-17 (card srgate, TASK-74993; owner order 2026-12-17: prove identical hashes with the runner). Replaces the parked live-bot determinism pairs. Drafts and expectations: [scenarios-monster-block-death-corpse.md](scenarios-monster-block-death-corpse.md). Runner records: [sr-p2-loader.md](sr-p2-loader.md), [sr-p4-driver.md](sr-p4-driver.md), sr-p3b-hashfix (branch `agent/sr-p3b-hash`). Fork code is not in this repo (GPL); this file is the record. The pushed-branch names are on the private remote only.

Tags: V = verified this session (command named), S = secondary, U = not verified. Every number below is V unless tagged.

## 1. Verdicts

| Claim | Verdict | Evidence in one line |
|---|---|---|
| monster block r4 (`fid/monster-block-r4`, tip `87b31853b`) | **GO for the melee path, Normal difficulty** | 11 zombie control runs (20 zombies, seeds 779 to 789) and Andariel alone identical to the base for the whole run; in the affected-row files the first changed state is always the struck monster of an affected row and the hero's own state is untouched until the cascade (section 5.1) |
| death corpse r3 (`fid/death-corpse-exp-r3`, tip `18b52e092`) | **GO** | in the band, one section differs (`pl.own`: the experience lost and the corpse record), 3 against 4; the player's stats, items, monsters, rng and every other section are identical for the whole run; mid-span and Normal files are identical (section 5.2) |

Not covered (so not claimed): the missile block path (the loader has no `set_skill` / `equip`, N3 below), Nightmare and Hell for the block claim, the other NoShldBlock rows (Unraveler, Duriel, Doom Knight, Baal crab, Ubers), the session tier (`d2d --scenario`: it refuses `hero.difficulty`, the death files run in the world tier only), one host, one build per branch.

## 2. What was built (S1: the loader gaps), fork branch `scenario-runner`

All pushed to the private remote the same day (`git ls-remote` printed `c53141a5e807ea2ad07cd8ef11588ea2ef71fd9f refs/heads/scenario-runner`; start point `e4455c551` equalled the pushed tip, checked with `git fetch` and `git rev-parse`). `git remote -v` was read before each push; no public remote was used. Nothing under the deployed binary directory, the data directory, the arm X run directories, `~/.cache/andyrecert` or the branches `didle/line-20261209`, `detmb-*`, `detdc-r3`, `fid/*` was touched or changed; every build and run at `nice -n 19`.

| Sha | What | Test |
|---|---|---|
| `6eb3dd942` | `hero.difficulty` (0..2 or "Normal", "Nightmare", "Hell"; the world tier sets the header's active difficulty before the hero enters, so monsters, the game and the penalty all play it; the session tier refuses it with a message); CLI flag `--sections` (the per-section digests after each `H` line, replaces the env switch, which still works); CLI flag `--units` (after the setup, one line `U <unit id> <MonStats row> <MonStats Id> <x> <y>` per monster, no tick runs: the discovery step N2) | `test_sr_p2_json` (default, integer, name, 3 and "Easy" refused), `test_sr_p2_runner` (Nightmare hero, game and spawned monsters at difficulty 1, `list_units`, `format_checkpoint` with sections, Normal and Nightmare hash differently), both V pass; `test_sr_p3_statehash` 548 mutation cases, 0 failures |
| `c53141a5e` | debug only: with `D2D_SR_SPLIT=1` the `monsters` section is also split per monster (`mon.<unit id>`), to name the first monster that differs | `test_sr_p3_statehash` again, 0 failures; the normal hash is unchanged (the digests of section 4 were identical before and after this commit) |

Decisions: N2 is answered by `--units` (ids are deterministic for one file; the level's own population takes ids 8 to 18, the spawned monsters follow, so the draft's "base id 1" was wrong). N3 (`set_skill`, `equip`) is skipped: no scenario here needs a missile, the missile variant stays undrafted. N1 and N5 done as above. N6 settled by the base runs (the hero swings and monsters hit it). N7: the world tier logs no hero death line; the death shows in the process log as `died: <n> experience and ...` (V, used as the evidence below) and in the hash.

## 3. Gate branches and binaries

| Branch (private remote) | Tip | What | Check |
|---|---|---|---|
| `gate-base` | `c53141a5e807ea2ad07cd8ef11588ea2ef71fd9f` | the `scenario-runner` tip after S1 | equals `scenario-runner` |
| `gate-mb-r4` | `536a941bca18f8516d5f102b36a08952aa604e60` | gate-base + the 3 claim commits `f98a367ac`, `bc94582a9`, `87b31853b` (cherry-picked, no conflict) | `git diff gate-base gate-mb-r4 --stat`: 8 files, 399 insertions, 3 deletions: `ai/units.hpp`, `gamedata.hpp`, `gamedata_load.cpp`, `montypes.hpp`, `docs/research/re/combat.md`, `test_monster_block.cpp`, `tools/emu/README.md`, `monster_block.py` (the same 8 files and counts as the earlier `detmb-r4` against `detmb-base`) |
| `gate-dc-r3` | `178f4efed93ae1b94b904df66802183ec186a192` | gate-base + the 2 claim commits `9018d625d`, `18b52e092` | 4 files, 213 insertions, 1 deletion: `world/travel.cpp`, `test_death_penalty.cpp`, `tools/emu/README.md`, `death_penalty.py` (the same as `detdc-r3`) |

(The arms were first cut on `6eb3dd942` and re-cut on `c53141a5e` with a rebase when the debug split was added; the two arm branches were force-pushed once, they are this job's own branches. Every digest in section 4 was taken on the final binaries; the runs before the rebase gave the same digests.)

Build (one at a time, `nice -n 19`, ninja `-j4`, through `tools/agentrun.sh d2-gate --ttl 5400`): `cmake -S . -B <dir> -G Ninja -DCMAKE_BUILD_TYPE=Release -DD2D_WERROR=OFF -DD2D_BUNDLED_STORMLIB=OFF` then `ninja -C <dir> -j4 scenario-run` (the world-tier CLI; the three clean builds took 231, 221 and 200 s). Binaries, in separate directories `gate-base-build`, `gate-mb-r4-build`, `gate-dc-r3-build` under the lab work area (final sha256 of `tools/scenario-run/scenario-run`): base `0d0407436b37fdde4b87d8c17a97c1f7640b05f0751d3e945655eb02005d8b67`, mb-r4 `287f9c548e8c4bc608c0ec4dad2888433246bd710ecd5bb3b624ec8253a4efd6`, dc-r3 `317bf2f9529beea1d6fb9a732bd8edd072241425138dcbb438c649b1d02553e5`.

## 4. The runs

Command per (binary, file), twice, serially: `D2_MPQ_DIR=<game data> nice -n 19 scenario-run FILE.json --sections --events OUT.ev > OUT.h 2> OUT.err`. All 21 run pairs (7 files x 3 binaries) exited 0. "out" is the sha256 of the `H`/`events`/`done` lines (with the section digests), "ev" the sha256 of the event file, both first 16 hex digits; the pair column says whether run 1 and run 2 of the same binary and file were byte-identical (out and events). **Every same-binary pair was identical** (the stop condition did not trigger).

Scenario files (`d2d.scenario/1`, map seed 12345, class 3 Paladin for melee, class 1 Sorceress for the deaths, level 3, `expansion` true; the files live in the lab work area, sha256 first 16 below; they follow the drafts of the scenario record with the changes of section 6). Unit ids come from `--units`.

| File | sha256 | Setup in one line |
|---|---|---|
| `mb-affected` | `78ddce347cdf0ddf` | rng 777, level 30, spawn `fallen1` x15, `skeleton1` x15, `corruptrogue1` x10; 80 swings (skill 0 at a unit, one per unit, two passes), 30 ticks apart; 2480 ticks |
| `mb-controls` | `ca523b7899e14f10` | rng 779, level 30, `zombie1` x20; 40 swings, 30 apart; 1280 ticks |
| `mb-bosses` | `1beb21f029511743` | rng 778, level 60 plus strength 300, dexterity 400, vitality 500, life 1500; `mephisto` and `andariel`; 24 swings each; 600 ticks |
| `mb-andariel` | `bec4adbdfb6af248` | the same hero, `andariel` alone, 48 swings (the clean control: nothing earlier can move her); 600 ticks |
| `dc-band` | `cdc7d59cbda4f8a2` | Sorceress level 5, `hero.difficulty` 1 (Nightmare), experience 7879 (start + 4), 12 `zombie1`, no commands; 600 ticks |
| `dc-mid` | `43f66ec6564be6ff` | the same with experience 10875 (start + 3000: the clamp does not bind) |
| `dc-normal` | `33f868eed52ff49b` | the same as dc-band without `difficulty` (Normal, no penalty) |

| File | Binary | out sha | ev sha | events | pair | died line |
|---|---|---|---|---|---|---|
| mb-affected | base | `8eeef4d4d2df48db` | `8f74ec1eb006d82a` | 93 | identical | 0 experience (Normal) |
| mb-affected | mb-r4 | `0893d63f2f491c9f` | `0e6c6b1d401e708f` | 94 | identical | 0 |
| mb-affected | dc-r3 | `8eeef4d4d2df48db` | `8f74ec1eb006d82a` | 93 | identical | 0 |
| mb-controls | base, mb-r4, dc-r3 | `d9daa085902c1b34` (all three) | `39471d00a6fa5454` (all three) | 28 | identical | - |
| mb-bosses | base | `28455f99116382c6` | `78f2cb744a8e3e46` | 46 | identical | - |
| mb-bosses | mb-r4 | `7b90a211e3f1d039` | `ad4d89cbdfd46ca4` | 47 | identical | - |
| mb-bosses | dc-r3 | `28455f99116382c6` | `78f2cb744a8e3e46` | 46 | identical | - |
| mb-andariel | base, mb-r4, dc-r3 | `f454957b9440ea0e` (all three) | `ea3a201e9e325068` (all three) | 44 | identical | - |
| dc-band | base | `a0fa0d4f567a2472` | `45cbb041f4cf3af1` | 4 | identical | 3 experience |
| dc-band | mb-r4 | `a0fa0d4f567a2472` | `45cbb041f4cf3af1` | 4 | identical | 3 |
| dc-band | dc-r3 | `5ec12b1ed4cd3af8` | `45cbb041f4cf3af1` | 4 | identical | 4 experience |
| dc-mid | base, mb-r4, dc-r3 | `d092490625189de5` (all three) | `45cbb041f4cf3af1` (all three) | 4 | identical | 315 |
| dc-normal | base, mb-r4, dc-r3 | `e3e0aaf09c1d4609` (all three) | `03661f584f5b6585` (all three) | 4 | identical | - |

Reading: each arm is also run on the other claim's files, and each leaves the other's files identical to the base (mb-r4 on dc-*, dc-r3 on mb-*): one claim per arm, a difference is attributable. The base binary is not the claim-free upstream but the lab base; both arms are the base plus only the claim files (section 3).

Extra runs (not pinned in the table; commands as above, files made by changing only `rng_seed`): the control `mb-controls` with rng seeds 780 to 789 (ten more zombie runs): base and mb-r4 `H`/`events`/`done` and event file identical in all ten. The file `mb-affected` with rng seeds 777 to 796 (twenty runs, base against mb-r4): the arm differs in every one (as expected) and in 12 of the 20 the block lines differ (seeds 779 to 781, 784, 785, 790 to 796), for example seeds 779 and 790: base 3 blocks, arm 0.

## 5. Where the first difference is (per-tick checkpoints, `D2D_SR_SPLIT=1`, a copy of each file with `checkpoint_every` 1)

Procedure: base and arm on the same file, per-tick `H` lines with section and per-monster digests; the first differing tick, the sections that differ there, and every section that ever differs with its first tick; then the event files, line by line.

### 5.1 Monster block (arm = mb-r4)

- `mb-controls` (and the ten extra seeds), `mb-andariel`: no difference at any tick, no difference in the event file. Andariel alone is the control boss at Normal and is untouched. (In `mb-bosses` Andariel's state differs from tick 304, long after Mephisto's divergence at tick 64 and the world rng's at 134: a cascade, which is why she got her own file.)
- `mb-affected` (seed 777): first differing checkpoint is 255 ticks run, section `mon.26` only, no event line differs there: unit 26 is a `fallen1` (a row of the claim), and tick index 254 is the tick the hero's blow hit and killed it (`E 254 combat hit 1 26`, `kill`, `death 26 19`). The parent draws a block roll on any `mBL` row, the claim only for a shield look or gate A, so the monster's own seed differs by one draw although no block was reported. The next and only other change comes at 1906: unit 42 (a `skeleton1`, same kind of blow, killed at tick 1905) differs, then `rng`, `ground`, `gr.items`: the arm shows an extra drop line (`E 1905 drop 11 opl`) because the drop is made from that monster's seed. The sections that ever differ over the whole 2480 ticks are exactly `mon.26`, `mon.42`, `rng`, `ground`, `gr.items`; **no `pl.*` section (the hero: position, stats, items, timers) differs at any tick**. The event files differ only in that one drop line (94 against 93); the four block lines are the same in both.
- `mb-bosses`: first differing checkpoint 64, `mon.19` only (Mephisto, a gate-A row where the claim adds a 20 percent block at Normal; the hero's blow at tick 63). The claim rolls a block for him that the parent does not, so his seed moves; no event differs until tick 92, where his next blow on the hero does 57 against 62 damage; the hero's sections (`pl.unit` from 93 and the rest) follow from that damage, `mon.20` (Andariel) only at 304. No block line occurs in either log (the 20 percent roll failed in this run).
- `mb-affected`, seed 779 (visible effect): first differing checkpoint 33, `mon.19` (`fallen1`); first differing event `E 311`: base `combat block 1 28 ...` (unit 28, a `fallen1`), arm `combat hit 1 28 ...` for the same swing. Base blocks three times (units 28, 56, 39), the arm never; `pl.*` first differs at 312, one tick after, when the blocked and the landed blow part the hero's next state. Seed 790 likewise: three base blocks, none in the arm; first differing state is `mon.27` (a `fallen1`) with the arm's drop at tick 270.

So in every file the first divergence is the blow on an affected row, the changed values are the struck monster's state, its loot and, later, what the different timing brings (the cascade of the draft's 4.1 item 4). No control row moved, and in the seed-777 file the hero never differs.

### 5.2 Death corpse (arm = dc-r3)

- `dc-band`: first differing checkpoint 259 ticks run, section `pl.own` only, and `pl.own` is the only section that differs at any tick of the 600 (V read, `statehash.cpp`: `pl.own` holds `exp_lost`, `gold_lost`, the hand status and the corpse records with their experience). The rounded (upstream-compatible) column is identical; only the exact column differs. The log line of the death reads `died: 3 experience ... lost` (base) against `died: 4 ...` (arm): the number the corpse is told. The corpse's experience is `exp_lost * 75 / 100` (V read, `make_corpse`), so 2 against 3. The player's own experience, stats, items, position and every monster are in sections that did not differ (`pl.unit` carries the stat values), so both end with the experience `start + 1`: matches the claim (the draft's prediction was told 4 against 3).
- `dc-mid`: same death, experience mid-span: identical digests in all three binaries, `died: 315`: the clamp does not bind.
- `dc-normal`: the same death on Normal: identical in all three binaries, no `died` line with a loss.
- U closed: the draft's open question "is the corpse experience hashed" is answered yes (V read `statehash.cpp`, and the digest moved in `dc-band`).

## 6. Differences from the drafts

- Unit ids: from `--units`, not 1.. (the level has its own monsters, ids 8 to 18).
- Swing cadence: 30 ticks instead of 12 (a 12-tick re-order interrupted the walk to the target; 15 of 80 swings reached a result). Counts raised to 40 targets and two passes so the base shows block rolls.
- Hero strength for the boss files: the level-60 hero of the draft died to Mephisto in 50 ticks (set_level does not raise life); strength, dexterity, vitality and life were set by `set_stat` (setup writes before the first tick, declared here; the runner has no gameplay writes after it starts).
- `mb-andariel` added (clean control boss).
- The death files kept as drafted (12 `zombie1`, no commands, 600 ticks); the Sorceress dies at about tick 259 in both binaries.

## 7. Limits (U)

1. World tier only, one host, one build per branch. Cross-host identity is not claimed (as in the P3 record).
2. The block claim is shown for melee at Normal. The missile path (`missiles.cpp` 1531, 1629), Nightmare and Hell, and the other NoShldBlock rows are not run; the combined result "nothing else moved" is for these files.
3. The hero in `mb-affected` dies late in the run in both binaries (Normal: `died: 0 experience`); the run is still same-binary identical and the comparison holds, but the last stretch is a dead hero.
4. `mb-bosses` shows no block line in either log: the claim's effect there is the seed draw and what follows, not a block event.
5. The first differing event of `mb-affected` (seed 777) is a drop line, a consequence of the monster's seed after the claim's different draw count; it is named as such from the sections (`mon.26` at the blow, then `mon.42`), not from a draw-level trace of the block function.
6. Setup writes are declared (section 6); nothing writes gameplay state after the first tick. Not an earned or uncheated run in the sense of the live rules (no game, no lab game instance, no bot); this is a mechanics comparison of two builds.

## 8. Reproduce

```sh
# 1. builds (per gate worktree), one at a time at nice 19
cmake -S . -B ../gate-X-build -G Ninja -DCMAKE_BUILD_TYPE=Release -DD2D_WERROR=OFF -DD2D_BUNDLED_STORMLIB=OFF
ninja -C ../gate-X-build -j4 scenario-run
# 2. unit ids of a file's setup (discovery), then write the ids into the commands
scenario-run FILE.json --data-dir <game data> --units
# 3. every file, every binary, twice
scenario-run FILE.json --data-dir <game data> --sections --events OUT.ev > OUT.h
# 4. compare: cmp the .h lines starting H/events/done and the .ev files; first difference per tick:
D2D_SR_SPLIT=1 scenario-run FINE.json --sections --events OUT.ev   # FINE = FILE with checkpoint_every 1
```

## 9. Proposed text for the matrices (for the coordinator)

Monster-block row: "nothing-else-moved gate (scenario runner, world tier, melee, Normal): 11 zombie control runs and Andariel alone identical, hero untouched until the blow cascade, first change always an affected-row monster: GO, record sr-gate-monster-block-death-corpse". Death-corpse row: "gate: only `pl.own` (experience lost 3 against 4, corpse) differs, in the band; mid-span and Normal identical: GO". The packs' PROOF sections can cite this file; the missile path stays open.
