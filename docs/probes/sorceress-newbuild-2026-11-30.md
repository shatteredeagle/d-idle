# Sorceress proof on the new build, 2026-11-30 (card sorcnew, TASK-1411)

> status: PREP DONE, RUN ARMED, NOT YET READ. Tags: V = read on the worker host or in the repo, S = other doc, U = unverified. Follows [sorceress-proof-2026-11-29.md](sorceress-proof-2026-11-29.md) (sections 6 to 9 are the old-plan numbers this run is compared with).

## 1. What this run is

The full row `loadout.sorceress-example-fresh` (1800 virtual minutes, wall cap 600; V `tools/provingground/scenarios/loadout.json`), one seed (12), one slot, on `origin/main` at `45c6888a4` (V `git rev-parse`): the community Sorceress table (sorcstd #1865: Charged Bolt, Frost Nova, Static Field, Telekinesis, Frozen Armor, Teleport 18, Ice Bolt, Ice Blast, Glacial Spike, Blizzard; Izual points) and the mana, route and link-wait fixes. Hero: a fresh clvl 1 Sorceress made by the lab d2d (`pre.hero_profile: banked`, no setup verb), so UNCHEATED / EARNED (S section 2 of the old proof; `writes after start` must be 0).

Comparison target: agent `sorcproof4` (TASK-1292) runs the OLD pre-merge plan, seeds 11, 12, 13 in sequence (V `~/d2d-lab/sorcproof4/seeds.log`: seed 11 11:23 to 16:14 EST, seed 12 started 16:20). Seed 12 on both sides is a paired comparison: same fork d2d, same row, different bot and plan table. Do not touch that run.

Binary (same as the baseline): `~/d2d-lab/fork/bin/d2d.rebase-20261130-d7e6d776-linuxbuild`. U: the bot builds from this worktree at start; keep the worktree's `cmd` and `internal` clean and at `45c6888a4` until the run starts (`D2LOD_BOT_DIRTY` is stamped otherwise).

## 2. How it is armed (V, 17:50 EST)

- Script `~/d2d-lab/sorcnew/runseed.sh`: waits (60 s sleeps) until 23:00 EST today, waits for load average below 12 (as the baseline script does, at most 60 min), then `PG_DIR=~/d2d-lab/sorcnew/w-fresh PG_D2D_BIN=<binary above> PG_DATA=~/d2d-lab/data D2D_AGENT=sorcnew nice -n 19 tools/provingground/run.sh -id loadout.sorceress-example-fresh -class Sorceress -seed 12 -parallel 1 -out ~/d2d-lab/sorcnew/fresh`.
- Started as `tools/agentrun.sh sorcnew --ttl 57600 -- ~/d2d-lab/sorcnew/runseed.sh` (registered; `tools/agentreap.sh --list` shows `sorcnew`; stop with `tools/agentreap.sh sorcnew`). TTL 16 h covers the 5 h wait and the 11 h run cap.
- Dry run passed (V, 1 run, slot script `tools/d2dslot.sh`, `-w 3000 -t 36600`).
- Capacity at arming (V `labrun orion -- top`): load 11.5, idle 35 percent plus nice 11 percent. Heavy runs overall: the baseline plus this one (at most 3 allowed). `tools/capacity.sh` hangs and was not used.

## 3. Resume checklist (read after the run)

Output dir `~/d2d-lab/sorcnew/fresh`; logs `~/d2d-lab/sorcnew/seeds.log` (start and `done rc=`), `fresh-12.log`.
1. Did it start and finish: `cat ~/d2d-lab/sorcnew/seeds.log`; row status in `fresh/results.json`. BLOCKED (wall cap) is not judged: say so.
2. Writes after start (must be 0): `d2cheat --ledger fresh/loadout.sorceress-example-fresh_Sorceress_12.cheats.jsonl ledger --since-run loadout.sorceress-example-fresh_Sorceress_12` and the runner's `writes_after_start`. N above 0 means CHEATED, never counted.
3. Table for the doc, as section 9 of the old proof: row status, writes after start, first minute at clvl 13, 15, 16, 18 (minute lines of `*.bot.log`), final clvl and xp, deaths, wall s. Compare with old-plan seed 12 (section 9: clvl 13 at 362, 15 at 918, 16 at 1651, final 16, 8 deaths) and with `sorcproof4/fresh` seed 12 once it is done.
4. `grep -c "points not spent" <bot.log>` (V source: `internal/bot/leveling.go`, warn with attempt, stat and skill counts); non-zero is a finding.
5. Plateau: does clvl 17 and 18 appear (the old plan stalled at 16, `docs/research/sorc-clvl16-plateau.md`)? Count `mana potions < 2` blocks.
6. Barracks and link-wait: `grep -E "link wait over|Barracks" <bot.log>` (V source: `internal/d2dworld/world.go` line `link wait over after ...`); record counts, durations and the area ids, and whether level 37 (Catacombs 4) was entered (the old run never entered it).
7. Skills with the new table: attribution via `python3 -I docs/probes/sorcproof/attrib.py ~/d2d-lab/sorcnew/fresh loadout.sorceress-example-fresh`; Static Field, Telekinesis, Teleport (clvl 18), Blizzard (clvl 24) now in the table: note which ever cast (U whether attrib.py knows Blizzard and Telekinesis).
8. Fill section 4 below, tick card AC #2, set `result:` (say verified live), commit.

## 4. Results

Not read yet (run armed for 23:00 EST 2026-11-30).
