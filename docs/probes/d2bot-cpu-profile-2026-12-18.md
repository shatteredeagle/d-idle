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

## 6. Follow-up cards (proposals, outside cmd/d2bot)
| Title | Owns | Why |
|---|---|---|
| d2botcpu2: live idle and fighting profile with the HTTP profiler | none (lab run) | closes AC 1; decides where the 110 percent is (U now) |
| d2dsrc: decode snapshot without `map[string]any` | internal/d2dsrc | 41 percent of the 68 KB / 1015 allocs per read is `encoding/json` into maps (V, bot-cpu-2026-11-16.md); 10 reads/s |
| combat: `FriendlyWhyOf` quadratic, `Friendlies` map per call | internal/combat | other callers (targeting, danger) still rebuild per unit; a per-snapshot cache keyed on the snapshot pointer would help every caller |
| bot: `friendCat.Monster` allocates a `data.Monster` per call | internal/bot | return a shared read-only copy per class (what the display memo does here) |
| automation: skip unchanged saves in `scanSaves` | cmd/d2bot (small) | parses every `.d2s` of the folder every 30 s; cache by size and mtime (not done: `ObserveAs` also takes `now`, behaviour not proven equal) |
