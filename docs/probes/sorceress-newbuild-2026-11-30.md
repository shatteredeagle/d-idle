# Sorceress proof on the new build, 2026-11-30 (card sorcnew, TASK-1411)

> status: RUN DONE AND READ (one seed, RED judged, see section 4). Tags: V = read on the worker host or in the repo, S = other doc, U = unverified. Follows [sorceress-proof-2026-11-29.md](sorceress-proof-2026-11-29.md) (sections 6 to 9 are the old-plan numbers this run is compared with).

## 1. What this run is

The full row `loadout.sorceress-example-fresh` (1800 virtual minutes, wall cap 600; V `tools/provingground/scenarios/loadout.json`), one seed (12), one slot, on `origin/main` at `45c6888a4` (V `git rev-parse`): the community Sorceress table (sorcstd #1865: Charged Bolt, Frost Nova, Static Field, Telekinesis, Frozen Armor, Teleport 18, Ice Bolt, Ice Blast, Glacial Spike, Blizzard; Izual points) and the mana, route and link-wait fixes. Hero: a fresh clvl 1 Sorceress made by the lab d2d (`pre.hero_profile: banked`, no setup verb), so UNCHEATED / EARNED (S section 2 of the old proof; `writes after start` must be 0).

Comparison target: agent `sorcproof4` (TASK-1292) runs the OLD pre-merge plan, seeds 11, 12, 13 in sequence (V `<lab dir>/sorcproof4/seeds.log`: seed 11 11:23 to 16:14 EST, seed 12 started 16:20). Seed 12 on both sides is a paired comparison: same fork d2d, same row, different bot and plan table. Do not touch that run.

Binary (same as the baseline): `<fork bin>/d2d.rebase-20261130-d7e6d776-linuxbuild`. U: the bot builds from this worktree at start; keep the worktree's `cmd` and `internal` clean and at `45c6888a4` until the run starts (`D2LOD_BOT_DIRTY` is stamped otherwise).

## 2. How it is armed (V, 17:50 EST)

- Script `<lab dir>/sorcnew/runseed.sh`: waits (60 s sleeps) until 23:00 EST today, waits for load average below 12 (as the baseline script does, at most 60 min), then `PG_DIR=<lab dir>/sorcnew/w-fresh PG_D2D_BIN=<binary above> PG_DATA=<lab dir>/data D2D_AGENT=sorcnew nice -n 19 tools/provingground/run.sh -id loadout.sorceress-example-fresh -class Sorceress -seed 12 -parallel 1 -out <lab dir>/sorcnew/fresh`.
- Started as `tools/agentrun.sh sorcnew --ttl 57600 -- <lab dir>/sorcnew/runseed.sh` (registered; `tools/agentreap.sh --list` shows `sorcnew`; stop with `tools/agentreap.sh sorcnew`). TTL 16 h covers the 5 h wait and the 11 h run cap.
- Dry run passed (V, 1 run, slot script `tools/d2dslot.sh`, `-w 3000 -t 36600`).
- Capacity at arming (V `top` on the worker host): load 11.5, idle 35 percent plus nice 11 percent. Heavy runs overall: the baseline plus this one (at most 3 allowed). `tools/capacity.sh` hangs and was not used.

## 3. Resume checklist (read after the run)

Output dir `<lab dir>/sorcnew/fresh`; logs `<lab dir>/sorcnew/seeds.log` (start and `done rc=`), `fresh-12.log`.
1. Did it start and finish: `cat <lab dir>/sorcnew/seeds.log`; row status in `fresh/results.json`. BLOCKED (wall cap) is not judged: say so.
2. Writes after start (must be 0): `d2cheat --ledger fresh/loadout.sorceress-example-fresh_Sorceress_12.cheats.jsonl ledger --since-run loadout.sorceress-example-fresh_Sorceress_12` and the runner's `writes_after_start`. N above 0 means CHEATED, never counted.
3. Table for the doc, as section 9 of the old proof: row status, writes after start, first minute at clvl 13, 15, 16, 18 (minute lines of `*.bot.log`), final clvl and xp, deaths, wall s. Compare with old-plan seed 12 (section 9: clvl 13 at 362, 15 at 918, 16 at 1651, final 16, 8 deaths) and with `sorcproof4/fresh` seed 12 once it is done.
4. `grep -c "points not spent" <bot.log>` (V source: `internal/bot/leveling.go`, warn with attempt, stat and skill counts); non-zero is a finding.
5. Plateau: does clvl 17 and 18 appear (the old plan stalled at 16, `docs/research/sorc-clvl16-plateau.md`)? Count `mana potions < 2` blocks.
6. Barracks and link-wait: `grep -E "link wait over|Barracks" <bot.log>` (V source: `internal/d2dworld/world.go` line `link wait over after ...`); record counts, durations and the area ids, and whether level 37 (Catacombs 4) was entered (the old run never entered it).
7. Skills with the new table: attribution via `python3 -I docs/probes/sorcproof/attrib.py <lab dir>/sorcnew/fresh loadout.sorceress-example-fresh`; Static Field, Telekinesis, Teleport (clvl 18), Blizzard (clvl 24) now in the table: note which ever cast (U whether attrib.py knows Blizzard and Telekinesis).
8. Fill section 4 below, tick card AC #2, set `result:` (say verified live), commit.

## 4. Results (V from the worker host output, read 2026-12-01; ONE seed (12), one run: do not generalise)

Run: card sorcnew, started 23:16 EST 2026-11-30, ended 02:24 EST 2026-12-01, wall 11236 s, `-parallel 1`, `nice -n 19`, bot commit `348b791b2` (bot_sha256 `534f6cd477e0`), same lab d2d as the old build (d2d_sha256 `6a0e3d85afb0`). Fresh EARNED hero, no setup write. No sorcnew process was left alive when this was read (V `tools/agentreap.sh --list`).

Row result (V `results.json`): status RED (judged, not BLOCKED). Reason: the first failing assertion, `last_skill=Ice Bolt` kills >= 1, got 0.

Assertions: ok = `no_writes` (`writes after start: 0`, V; the ledger holds only the `runstart` line), the class-aware start line (`combatProfile=sorceress/cold`, `levelerBuild=sorceress_normal30`), Charged Bolt kills (500 lines in the runner's capped count, 11155 in the whole log), Frozen Armor buff, Frost Nova kills (237). Failed: Ice Bolt kills (0), Ice Blast kills (0), Glacial Spike kills (0), Energy Shield buff (0), Teleport (`combat move skill=Teleport` or `nav teleport aimed=`: 0), invariant `potion-not-drunk` (2 hits, the only non-skill failure; U cause, not read further).

| measure (seed 12 only) | old build (section 10, 2026-11-30, `79659a19b`) | new build (this run, `348b791b2`) |
|---|---|---|
| row status | RED (judged) | RED (judged) |
| writes after start | 0 | 0 |
| minute line at clvl 13 / 15 / 16 / 17 | 306 / 873 / 1529 / - | 330 / 661 / 1008 / - |
| final clvl, xp | 16, 233606 | 16, 269068 |
| deaths | 0 | 2 (clvl 12 at area 6 killer Carver; clvl 15 at area 28 killer Black Rogue) |
| `nav teleport` / `skill=Teleport` lines | 0 / 0 | 0 / 0 |
| Glacial Spike / Blizzard / Ice Bolt / Ice Blast / Energy Shield lines | none | none (0 in the whole log for Blizzard, Ice Bolt, Ice Blast, Energy Shield, Teleport; Glacial only in zone names) |
| `points not spent` lines | 0 | 0 |
| Barracks arrivals (`Entered Barracks`) | 39 | 47 |
| Catacombs arrivals | 0 (seed 12) | 0 (highest area seen 29) |
| link wait ended by | 82 linked, 27 hostile near, 11 life low | 103 linked, 41 hostile near, 4 life low, 1 timeout (149 lines) |
| wall s | 17581 | 11236 |

Other facts (V, log):
- The minute lines reach clvl 16 at line 1008 and stay there until the last line (1643, `Stopped`); the hero never reached clvl 17, 18 (Teleport) or 24 (Glacial Spike, Blizzard). Whether the run was cut by the wall cap or the 1800 virtual minute budget is U (1643 minute lines of 1800, the log shows 13 relaunches).
- Skill points allocated (V `skills: allocated` lines): Charged Bolt 12, Frost Nova 1, Frozen Armor 1, Static Field 1, Telekinesis 1 (17 spent; `skillpts` 0 in the end state). Kills by `last_skill`: Charged Bolt 11155, Attack 2664, Frost Nova 237, Frozen Armor 65, Static Field 26.
- `mana potions < 2` route-guard blocks: 444 lines (U the old build's count; not recorded). `combat: watchdog cannot cast` lines: many (about 30 sampled in minute lines up to 1411); sampled list not counted exactly.
- Seed 12 only: the new build levelled faster to clvl 15 (minute 661 against 873) and 16 (1008 against 1529) and wall was 36 percent shorter, but it died twice and ended at the same clvl 16 with more xp (269068 against 233606; the old seed 13 reached 276852 and clvl 17). Whether the faster pace is the sorcstd table and the mana fixes or the lockstep difference is U (one seed each).

## 5. Verdict (V and U)

The assertion (the full row, including Teleport at clvl 18 and Glacial Spike at clvl 24) is RED on the new build for the same reason as the old build: the hero stops at clvl 16 within the budget, so no skill beyond Charged Bolt, Frost Nova, Frozen Armor and Static Field is cast. Teleport is NOT proven and nothing is promoted; `docs/skill-proof-matrix.md` is not touched. One seed does not say the new build is better or worse than the old: it was faster to clvl 16 and had 2 deaths against 0 on this seed.
