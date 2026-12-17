# sr-next: runner ops for the missile block path, and the gate2 run

> status: current, 2026-12-17 (card srnext, TASK-74995; follow-up to sr-gate (docs/probes/sr-gate-monster-block-death-corpse.md, branch agent/sr-gate, not yet on main), owner order 2026-12-17). Fork code is not in this repo (GPL); this file is the record. Branch names are on the private remote only.

Tags: V = verified this session (command named), S = secondary, U = not verified.

## 1. Verdict (missile path of monster block r4)

| Path | Verdict | Evidence |
|---|---|---|
| bow arrows (equipped short bow plus quiver, Amazon level 30) | **GO, with the same limits as the melee GO** | controls (20 zombies, `mb-bow-controls`) identical base vs r4 for the whole run; on affected rows (`fallen1`, `skeleton1`, `corruptrogue1`) the first changed state is the struck monster (tick 27, unit 44) and the first changed event is a hit on an affected row (tick 298, unit 34, a `skeleton1`: a different damage roll) and the first changed block outcome is the same unit at tick 337 (base `hit` and `kill`, r4 `block`); no `pl.*` section differs before tick 338 (V) |
| Fire Bolt (spell missile, `set_skill` 36) | identical, base vs r4, on affected and control rows (V) | the claim does not reach spell missiles in this run; no block line in either log (so the spell path is not blockable here: consistent with the claim, which names the physical missile call sites) |

Not claimed (U): which of the two missile call sites (missiles.cpp 1531, 1629) the arrows used (the runner reports events, not call sites); Nightmare and Hell; the other NoShldBlock rows; thrown weapons; the session tier; one host, one build per branch; a larger sample of seeds (one seed per file here, seed 777 and 779).

## 2. What was built (fork branch `scenario-runner`)

Pushed to the private remote the same day (`git remote -v` read first; no public remote used). Proof: `git ls-remote` printed `02536a4e3300ce0a8fbeb4f8290c6c3b67a70a6a refs/heads/scenario-runner` (start point `c53141a5e`, the pushed tip of sr-gate, checked equal before work).

| Sha | What | Test |
|---|---|---|
| `02536a4e3` | setup ops `set_skill` {skill (Skills.txt id of a skill of the hero's class), level 0..99} and `equip` {code, slot (optional)}; both sealed after the first tick like the other ops (they go through the shared `apply_setup_op`, so the world tier and the session tier get them); the format doc lists them | `test_sr_p2_runner` V pass: Fire Bolt reads 7 from the skill bytes and from the fight's own `skill_base_level`; a short bow lands in the right hand and leather armor on the torso with ids; the same slot again replaces (one bow); an unknown skill, another class's skill and an unknown item code are refused; both refused after the first tick (`SealedError`); two sessions of one setup hash equal and differ from a bare one. `test_sr_p2_json` V pass. |

Interface decisions: `equip` makes a normal item at item level 1 with a private rng (fixed seeds), so the World's rng and the scenario's draws do not move; it is worn through the game's own `rules::equip` (class, strength, dexterity and level are checked, so raise `set_stat` first); slot 0 takes the free slot the game finds, else the item's own body location, replacing what is worn (the replaced item is dropped, not put on the cursor). `set_skill` writes the class skill byte as the lab verb `debug points` does. Both are setup writes before the first tick (declared; no write after the start).

Task 2 (shield-look choice) skipped: the existing seeds already show both looks (sr-gate: seeds 779 to 796 gave blocks in 12 of 20), so a field is not needed; rng seeds 777 and 779 are the ones used here. Task 4 (session-tier `hero.difficulty`) not done: the session tier's hero comes from the app's own character flow, so a difficulty needs a flow change, not a one-line op; the world tier has it (sr-gate), the session tier still refuses it (U, documented).

## 3. gate2 branches and binaries

| Branch (private remote) | Tip | What | Check |
|---|---|---|---|
| `gate2-base` | `02536a4e3300ce0a8fbeb4f8290c6c3b67a70a6a` | the `scenario-runner` tip | equals `scenario-runner` (`git ls-remote`) |
| `gate2-mb-r4` | `d359db4416465d7c7ba22a48d7e146c89bf1250d` | gate2-base plus the 3 claim commits (cherry-picked without conflict; new shas `9f39e4f6a`, `109860240`, `d359db441`) | `git diff gate2-base gate2-mb-r4 --stat`: 8 files, 399 insertions, 3 deletions, the same 8 files and counts as `gate-mb-r4` against `gate-base` |

Build: `cmake -S . -B <dir> -G Ninja -DCMAKE_BUILD_TYPE=Release -DD2D_WERROR=OFF -DD2D_BUNDLED_STORMLIB=OFF`, `ninja -j4 scenario-run`, one at a time at nice 19 through `tools/agentrun.sh d2-srnext` (231 and 250 s), separate directories `gate2-base-build` and `gate2-mb-r4-build`. sha256 of `scenario-run`: base `1fcaac4026de0f50d33f8540989edce9e04f791e93c8b4503aa0d42f31da5925`, r4 `147036989768c0f6ff64cd6ca27bd701bd50d515b17822a3cf103e5edd071365`. The older gate binaries, the deployed fork binary directory, the data directory, andyrecert and the other named branches were not touched (the game data is read only).

## 4. The runs

Command, per binary and file, twice, serially: `D2_MPQ_DIR=<game data> nice -n 19 scenario-run FILE.json --sections --events OUT.ev > OUT.h`. "out" is the sha256 (first 16 hex) of the `H`, `events` and `done` lines of the `.h` (the stdout also carries timestamped log lines, so those are excluded; this differs from the line set of the sr-gate table, so the two out columns are not comparable; section 5 compares the raw H lines), "ev" the sha256 of the event file. Every same-binary pair was identical (out and events), all runs exit 0.

Files (`d2d.scenario/1`, map seed 12345, level 30, goto level 3; unit ids from `--units`): `mb-missile`: Sorceress, rng 777, energy 400 and mana and life raised by `set_stat`, `set_skill` Fire Bolt 20, 12 `fallen1`, 12 `skeleton1`, 8 `corruptrogue1`; 82 casts (two passes), 40 ticks apart; 3320 ticks. `mb-missile-controls`: the same hero, rng 779, 20 `zombie1`, 40 casts, 1640 ticks. `mb-bow`: Amazon, rng 777, strength 120, dexterity 200, `equip` short bow `sbw` and quiver `aqv`, the same 32 spawned monsters, 82 plain attacks (skill 0) at units, 40 apart. `mb-bow-controls`: the same Amazon and bow, 20 `zombie1`, 40 attacks, 1640 ticks (unit ids 19 to 38).

| File | Binary | out | ev | events | pair | block lines |
|---|---|---|---|---|---|---|
| mb-missile | base and r4 | `01070d4c259f84fd` (both) | `de8e7830cf596546` (both) | 195 | identical | 0 |
| mb-missile-controls | base and r4 | `4d063d904f842d41` (both) | `694d5a8b765a8850` (both) | 111 | identical | 0 |
| mb-bow | base | `006d429bbce84444` | `9785ee4e26a0507d` | 215 | identical | 6 |
| mb-bow | r4 | `077a1fadd12cb018` | `e7fe0579959b8f08` | 212 | identical | 5 |
| mb-bow-controls | base and r4 | `997809c835d2a1a9` (both) | `33eebe77c2c8617a` (both) | 114 | identical | - |

Reading: both control files and the spell file are identical between base and r4; only the bow file on affected rows differs. (V: all of the above, from the commands named.) Order kept: same-binary pairs first (all identical), then base against r4.

## 5. Where the first difference is (`mb-bow`, per-tick copy with `checkpoint_every` 1 and `D2D_SR_SPLIT=1`, base against r4; V)

- First differing checkpoint: tick 28 (27 ticks run), section `mon.44` only. Unit 44 is a `corruptrogue1` (MonStats row 43), killed by the hero's arrow at tick 27 in both runs (same `hit` and `kill` event lines): the claim rolls a block draw for an affected row that the parent does not, so the monster's own seed moves although no block was reported. Same cause as sr-gate's `mon.26`.
- Next: `mon.35` at tick 98; at tick 218 `rng`, `ground`, `gr.items` (r4 shows an extra drop line `E 217 3 drop 11 cap`, the loot comes from the moved seed); `missiles` from tick 256 (the arrow flights part).
- First event that differs: tick 298, unit 34 (`skeleton1`): base `combat hit ... 4 6`, r4 `combat hit ... 8 2` (different damage roll), then at tick 337 the same unit: base `hit` and `kill`, r4 `combat block` (r4 shows its block there; base's own block lines are at 258, 697, 950 and r4's at 258, 337, 1337, 2353, 2977).
- Hero sections: `pl.unit` first differs at tick 338, one tick after the first block outcome differs; `pl.timers` at 649; `pl.id` at 897. No `pl.*` section differs before the first changed outcome (the cascade of sr-gate section 5.1).
- That the shots are missiles: the base `missiles` section takes 695 distinct values over the 3320 ticks (V), so arrows fly; which of the two call sites handled each hit is not visible to the runner (U).

## 6. Task 5: the death files, unchanged (V)

`dc-band` and `dc-mid` (the sr-gate files, Nightmare, `hero.difficulty` 1) run twice on each of `gate2-base` and `gate2-mb-r4`: same-binary pairs identical (H lines and event file), base and r4 identical to each other (the corpse claim is not in either arm), `died: 3` and `died: 315`. Against the sr-gate run on `gate-base`: the per-checkpoint H lines and the event files are byte-identical (`diff` of the `H`, `events` and `done` lines, `cmp` of the event files), so adding `set_skill` and `equip` moved no digest.

## 7. Limits (U)

World tier only, one host, one build per branch, one seed per file (no seed sweep), Normal difficulty only for the missile files, the bow case with one weapon (`sbw`) and the arrows of the quiver as the runner makes them, a Fire Bolt run that proves only that the spell path does not change (it is no claim coverage of other spells). The base is the lab base, not the claim-free upstream. The hero in `mb-missile` does not die; in `mb-bow` it may take hits late in the run (not checked). Not an earned run (no game, no bot); a mechanics comparison of two builds, as sr-gate.

## 8. Reproduce

```sh
# per gate2 worktree
cmake -S . -B ../gate2-X-build -G Ninja -DCMAKE_BUILD_TYPE=Release -DD2D_WERROR=OFF -DD2D_BUNDLED_STORMLIB=OFF
ninja -C ../gate2-X-build -j4 scenario-run
# unit ids, then each file twice per binary
scenario-run FILE.json --data-dir <game data> --units
scenario-run FILE.json --sections --events OUT.ev > OUT.h
# first difference: the same file with checkpoint_every 1 and D2D_SR_SPLIT=1
```

Scenario files and run outputs are in the lab work area (not in this repo); their generator is a short script that writes the four JSON files from the unit lists.
