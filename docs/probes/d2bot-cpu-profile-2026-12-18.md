# d2bot CPU per slot: what cmd/d2bot costs (card d2botcpu, 2026-12-18)

> status: partial. Offline benchmarks of the code cmd/d2bot runs per poll (V); NO profile of a live idle or fighting slot (needs a lab slot, checklist in section 5). Follows docs/probes/bot-cpu-2026-11-16.md, bot-cpu-live-2026-11-16.md and bot-cpu-fix-2026-11-16.md.

Question (owner, 2026-12-18): each d2bot process shows about 110 to 125 percent of a core on the worker host while it mostly waits.

## 1. Reading result (code read, U for the live share)
cmd/d2bot has no hot loop of its own: every ticker in it is slow (display 500 ms, senses feed 500 ms, feedHub 2 s, heap guard 2 s,
save guard 5 s, watchdog 15 s, automation scan 30 s, pace 60 s; no `Sleep(0)` or busy loop) and a pprof endpoint already exists
(`D2BOT_PPROF_HTTP=1`, docs/probes/bot-cpu-fix-2026-11-16.md). The code that runs once per poll (10 Hz walking) inside cmd/d2bot is the
`Deps.OnSnapshot` chain (`display.frame`, the agency minute limiter, `cubeSnap`) and the `OnObserve` senses feed. The poll loop, the
snapshot decode over the d2d socket (68 KB and 1015 allocations per read, V in bot-cpu-2026-11-16.md), the guard and the navigator are in
internal/, outside this card's owns. So a share above 100 percent is U for cmd/d2bot and very likely internal (see follow-ups).

## 2. Method (V)
`cmd/d2bot/cpuprobe_test.go`, run on the worker host at nice 19 while the box had load 26 on 16 cores (timings carry that noise; the
ratios are what counts): `go test -p 1 -count=1 ./cmd/d2bot -run XXX -bench 'Display|Units' -benchtime 3s -cpuprofile P`, then
`go tool pprof -top -cum`. Scenario: a fight-sized snapshot, 150 monsters (a third dead, an NPC, summons), 40 ground items, 8 belt
potions, a stub catalog (no game tables needed).

## 3. Top of the profile BEFORE (V, `BenchmarkDisplayFrame`, cumulative)
| Share of samples | Function |
|---|---|
| 57 | `display.frame` (per snapshot, 131 us, 202 KB, 213 allocs) |
| 35 | `combat.Friendlies` -> `friendlyKind` (33) |
| 29 | `bot.friendCat.Monster`: builds a fresh `data.Monster` (1.3 KB) per monster per call |
| 31 | GC (`gcBgMarkWorker`), caused by the two lines above |
| 26 | `runtime.mallocgc` / `newobject` |
| 14 | `heapSetTypeSmallHeader` (the 1.3 KB structs) |
Separately (`BenchmarkUnitSourceUnits`, the 2 Hz minimap list): 505 us, 39 KB, 193 allocs per call; `combat.FriendlyWhyOf` rebuilt the
whole `Friendlies` map for every monster, so it grew with the square of the monster count (about 44 percent of that benchmark).

## 4. What was fixed (cmd/d2bot only; same decisions)
| Fix | Before | After |
|---|---|---|
| `display.frame`: per-class memo of the monster lookup and of the friend catalog's answer; Monsters slice sized once | 131 us, 202 KB, 213 allocs | 24 to 28 us, 19.7 KB, 55 allocs (about 5x, allocation 10x) |
| `unitSource.Units`: one `combat.Friendlies` per snapshot instead of one `FriendlyWhyOf` per monster | 505 us, 39 KB, 193 allocs | 18 us, 20.7 KB, 3 allocs (about 28x) |
In process terms (U, arithmetic on V numbers): at 10 polls/s the old frame cost 1.3 ms per second, the new one 0.25 ms, i.e. about 0.1 percent
of a core saved; the Units list saves 0.1 percent at 2 Hz. These are real but tiny: they do not explain 110 percent, and I claim no
change of the live per-slot CPU (U, not measured live). They do cut garbage (about 1.8 MB/s at fight size), which feeds GC.
Equality: `TestDisplayFrameUnchanged` (old frame kept in the test as the reference; Sorceress and Paladin, with and without a catalog, three scripted
snapshots incl. an owned summon, two rounds so the memo is hit), `TestFriendsOncePerSnapshotMatchesPerUnit` (the map answers every
unit as `FriendlyWhyOf` did, Sorceress and Paladin, owner chain, hireling), plus the existing senses and unit tests. Build-specific: nothing.
`Friendlies` keys by unit id; two live monsters with one id would now share an answer (ids are unique per unit type, V in friendly.go comment).

## 5. Live profile checklist for the lab lane (not run; needs a running slot, no slot was touched)
1. Start (or restart, by the lab lane) one d2bot slot with `D2BOT_PPROF_HTTP=1` in its environment; the routes are on the answer
   listener behind the watch token (docs/probes/bot-cpu-fix-2026-11-16.md has the curl lines).
2. Idle slot (town, no goal active): `POST /api/debug/cpuprofile?secs=60`, then `GET .../file`; same for a fighting slot (a farm goal in
   the field). Record `top -H -p <pid>` thread shares for both windows as well.
3. `go tool pprof -top -cum cpu.pprof | head -25` for each; report the split: runtime GC, `d2dsrc` decode, `bot.pollWith`/guard, `watch`
   handlers, `display`, `nav`.
4. Compare to the same two windows on this branch.

## 5a. Live profile result (V for this setup, 2026-12-31, run by the lab lane)
Setup: d2bot at origin/main 5980a95726, `D2BOT_PPROF_HTTP=1`, lockstep d2d slot 3, throwaway clvl 1 Necromancer, nice 19, load about 2.5.
Idle = town, no goal (60 s). Fight = `farm:Blood Moor`, state clearing (60 s). Files: `cpu-idle.pprof`, `cpu-fight.pprof` and the two `top -H`
dumps (kept in the lane-bot cache, not in the repo).
| Window | CPU samples in 60 s | Share of one core | `top -H` d2bot threads |
|---|---|---|---|
| idle | 170 ms | 0.28 percent | 0.0 to 0.1 percent each |
| fight | 360 ms | 0.6 percent | 0.0 to 0.1 percent each |
Top cumulative (fight): `Runner.Run` 56 percent, `runGoal` to `step` to `do` 47 to 53 percent, `sweep` 33 percent, `flailHold` and
`nav.Navigator.explore` 25 percent; nothing in `cmd/d2bot`, no GC worker above noise. Idle top is `Runner.Run` at 53 percent of 170 ms.
Result: the 110 to 125 percent per slot does NOT reproduce at clvl 1 in a lockstep (stepped, not real time) slot; there is no cheap hot spot to fix
in `cmd/d2bot` from this data. U: an early-game hero has few monsters and small snapshots, and lockstep d2d is not real time; the figure was seen at
Andariel-scale arms on the worker host. Next if the owner still wants the number: profile a running Andariel arm (needs the owner's go and a free slot).

## 5b. Andariel-arm profile (2027-01-01)
Source: lane-lab arm `level.fresh-andariel-sorc-b` seed 129560 (Sorceress, Fire Ball), d2bot at pin e7c2c537ca, `D2BOT_PPROF_HTTP=1`, 30 s CPU profile at about 60 virtual min (`cpu-t60-061408.pprof`, symbols embedded). Box load was about 30 with 7 other arms, nice 19, so the CPU share is contended (U).

Numbers (V, read with `go tool pprof -top`): 30 s duration, 10.98 s samples = 36.6 percent of one core. Allocs and heap files have no symbols (`<unknown>`): 50.28 GB alloc_space total, 256 MB inuse_space (V, totals only).

Top 10 cumulative (V; wrappers first, then work):
| Function | cum s | cum % |
|---|---|---|
| bot.(*Runner).sweep / sweepPass | 7.52 | 68.5 |
| combat.(*Fighter).Clear / fight | 7.07 | 64.4 |
| main.fighterAdapter.Clear (wrapper) | 6.81 | 62.0 |
| nav.(*Navigator).walk | 4.46 | 40.6 |
| d2dinput.(*Pacer).Sleep (dueWatch, guards) | 3.44 | 31.3 |
| bot.(*Runner).guardOnce | 3.23 | 29.4 |
| nav.(*Navigator).GoTo | 3.16 | 28.8 |
| d2denv.(*Reader).Snapshot | 2.75 | 25.1 |
| d2dsrc.(*Source).Read | 2.63 | 24.0 |
| combat.(*Fighter).lowMana | 2.46 | 22.4 |

Flat top: runtime.memmove 8.4 percent, syscall 5.4, strings.ToLower 6.0 cum (71 percent from combat.friendlyKind, 21 from combat.Hostiles), mapaccess 5.6, GC mark about 9.

Split by area (V, focus sums, cumulative so areas overlap): runtime GC and malloc 16.8 percent; internal/d2dsrc decode 21.1 (builder.world 9.0); bot pollWith/guard 24.0; nav 34.2; combat 50.9 (Hostiles 16.2, Friendlies 9.7, friendlyKind 8.7); watch handlers 2.0; display 1.6 (display.frame 1.4); cmd/d2bot own code: no function above 1.5 percent flat+callees beyond thin adapters (mercTown.SellableCount 3.9 is a wrapper over bot.sellable callees, Chores 3.4 likewise).

Verdict: no cheap hot spot inside cmd/d2bot; the profile is in combat, d2dsrc and nav. The clvl 1 result (5a) was idle; here the bot uses 0.37 of a core, not 1.1 (U: contended box, profile at nice 19). Nothing was changed in cmd/d2bot in this round, so there is no before/after.

Follow-up rows (proposals for the coordinator):
| Title | Owns | Why | Share of CPU |
|---|---|---|---|
| combat: cache `Hostiles`/`Friendlies` per snapshot, drop `strings.ToLower` in `friendlyKind` | internal/combat | called per decision in fight/safety/lowMana loops; ToLower alone 6.0 percent | about 17 percent |
| d2dsrc: cut per-read allocation in `builder.world` / `obj.get` | internal/d2dsrc | decode 21 percent of samples, memmove and GC follow | about 21 percent (GC 17 overlaps) |
| nav: `observeWait` / `Field.AddDisc` per step | internal/nav | observe 11.9 percent, AddDisc 2.6 flat | about 12 percent |
| bot: `tripState` per chores tick | internal/bot | 9.8 percent in choresDue | about 10 percent |
| symbolized allocs profile | none (lab run) | allocs/heap files show `<unknown>`; re-take with the matching binary | n/a |

## 6. Follow-up cards (proposals, outside cmd/d2bot)
| Title | Owns | Why |
|---|---|---|
| d2botcpu2: live idle and fighting profile with the HTTP profiler | none (lab run) | closes AC 1; decides where the 110 percent is (U now) |
| d2dsrc: decode snapshot without `map[string]any` | internal/d2dsrc | 41 percent of the 68 KB / 1015 allocs per read is `encoding/json` into maps (V, bot-cpu-2026-11-16.md); 10 reads/s |
| combat: `FriendlyWhyOf` quadratic, `Friendlies` map per call | internal/combat | other callers (targeting, danger) still rebuild per unit; a per-snapshot cache keyed on the snapshot pointer would help every caller |
| bot: `friendCat.Monster` allocates a `data.Monster` per call | internal/bot | return a shared read-only copy per class (what the display memo does here) |
| automation: skip unchanged saves in `scanSaves` | cmd/d2bot (small) | parses every `.d2s` of the folder every 30 s; cache by size and mtime (not done: `ObserveAs` also takes `now`, behaviour not proven equal) |
