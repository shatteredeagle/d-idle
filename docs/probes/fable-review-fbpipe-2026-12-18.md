# Fable review A: the d2bot data pipeline (card fbpipe, 2026-12-18)

> status: review only, read-only. No Go change, no lab run, no game. Scope A of five (A data pipeline, B loops and timing, C combat and safety, D recovery, E lab logging). The cards at the end are proposals as text; nobody has filed them.

Tags: V = read in the repo at this branch's base or run here (the command is named). U = unverified, usually arithmetic on V numbers or a mechanism I could not measure. The live profile is of pin `0ecc4857b`, which is BEFORE d2botgc, d2botgc2 and d2botgc3; every live share below is a "before" number.

## 1. Answer in short

1. At the profiled pin the allocator was dominated by two things that are now merged away: `friendCat.Monster` building a 1.3 KB struct per monster per call (10.3% cum in w2) and `Friendlies` rebuilt per unit (16.4% cum). V benchmarks at this base: the per-snapshot friendly pass is 1.2 KB and 4 allocations for 53 monsters; the display frame is 24 KB. The derived views are no longer the problem.
2. What remains is the decode. One fight-sized `d2dsrc.Source.Read` allocates 413 KB and 1030 objects (V, section 3). That is more than 15 times the next per-snapshot consumer, and every reader (walker, fighter, poll, looter, merc, town) pays it in full on each call. About 30 percent of it is plain waste (duplicate report entries, slices regrown from nil), and a further third goes when an unchanged item dump is not decoded again; neither touches a value a decision reads.
3. The "GC mark workers 39 to 46 percent" headline is partly not marking. In w2, 20.3 s of the 45.1 s under `gcBgMarkWorker` is `gcMarkDone -> mProf_Flush`, the memory-profile bucket walk; real marking (`gcDrain`) is 24 s in both windows (V). That flush cost grew 7 times between process minute 1 and minute 25 and is not caused by the pprof listener (V code read, section 2). It deserves its own card and one cheap measurement before anything else is tuned.
4. The re-profile (d2botreprof, TASK-75045) should run before any card below is started; group 1 changes what it must record.

## 2. Group 1 (highest): the memory-profile bucket walk, a cost that grows with uptime

Evidence (V, `go tool pprof -top -cum` and `-peek` on `cpu-w1.pprof` and `cpu-w2.pprof`, plus `ps-w1.txt`, `ps-w2.txt`):

| | w1 (process age 0:51) | w2 (process age 25:04) |
|---|---|---|
| `runtime.gcBgMarkWorker` cum | 26.79 s | 45.14 s |
| of which `runtime.gcDrain` (real marking) | 23.78 s | 24.78 s |
| of which `gcMarkDone -> gcMarkTermination -> mProf_Flush` | 2.81 s (4.1%) | 20.14 s (20.4%) |
| `runtime.(*bucket).mp` flat, only caller `mProf_FlushLocked` | 2.17 s | 16.49 s |
| `runtime.mProf_Malloc -> runtime.callers` (taking the samples) | 1.63 s | 1.89 s |
| `runtime.bgsweep` cum | 3.12 s | 20.01 s |
| of which `sweepone` (real sweeping) | 2.33 s | 3.87 s |
| of which `freeDeadSpanSPMCs` + `freeSomeWbufs` + lock/unlock | 0.70 s | 15.09 s |
| RSS | 113 to 119 MB | 176 to 185 MB |

Reading:
- V: `mProf_FlushLocked` walks every memory-profile bucket once per GC cycle. Its cost is cycles times buckets. Real marking stayed flat and real sweeping grew 1.7 times, so the cycle count did not grow 7 times; the bucket list did (U, arithmetic). Buckets are one per distinct allocation stack and the runtime never frees them.
- V (code read): memory profiling is on in every d2bot process. `cmd/d2bot/heapguard.go:99` calls `pprof.Lookup("heap")`, so the profile is linked in; nothing in the repo sets `runtime.MemProfileRate` (grep, no hit), so the default rate applies. `D2BOT_PPROF_HTTP=1` (`cmd/d2bot/ladder.go:445`) only mounts the on-demand CPU profile route. So the open question in the live-profile doc ("a profiler artifact of the listener?") is answered: no. AC 2 of d2botreprof (ps CPU with and without the listener) will show no difference from this cause.
- U (mechanism, fits the V stack shapes): the guard poll runs inside whatever stack is sleeping (`LateClock.Sleep -> Pacer.dueWatch -> guard.func1 -> guardOnce -> pollWith -> Read`, 21.05 s cum in w2). Every allocation site of the read therefore appears under every distinct sleeping call path, so the number of distinct stacks, and with it the bucket count, keeps growing as the bot visits new code paths.
- U: the sweeper's housekeeping loops (`freeDeadSpanSPMCs`, `freeSomeWbufs`) grew 20 times as well. I cannot separate "more wake-ups" from "longer lists" from the profile.
- U but important: with the allocation fixes merged, cycles per second fall, and this cost falls with them. It still grows with uptime, and a soak slot lives for hours, not 25 minutes.

Proposal:
1. Measure first (free): `runtime.ReadMemStats` already runs every 2 s in the heap guard (`cmd/d2bot/heapguard.go:43-47`). Log `NumGC`, `BuckHashSys`, `PauseTotalNs`, `HeapAlloc` and `TotalAlloc` once a minute. Cycles per second, bytes allocated per second and the bucket table size then stand in every slot log and settle every U above. (This is a log line, so it overlaps review E; it is listed here because the numbers decide this group.)
2. Then set the sampling rate on purpose: `runtime.MemProfileRate` at the top of `main` from an environment value, default much coarser than 512 KiB (for example 16 MiB) or 0 with the heap guard switching it to the default once heap in use passes half the limit. The runaway the guard exists for allocates gigabytes after that point (V comment at `heapguard.go:20`), so its heap profile still names the culprit.

Can it change a decision: no. Nothing in the bot reads the memory profile; it is written only when the heap guard fires. Test: `TestHeapGuardFiresAndKeepsThreeProfiles` and `TestHeapGuardOffAndSoftLimit` keep passing and a new test asserts the guard's profile file is non-empty after the switch; no equality test of play is needed because no play code is touched.
Expected CPU effect: V upper bound at the pin 22.3% of samples in w2 (flush 20.4% plus sampling 1.9%); U after the merged fixes. Risk: low (a coarser profile of a runaway).

## 3. Group 2: what one snapshot read allocates today

Method (V): on the worker host at nice 19, `go test -p 1 -count=1 ./internal/d2dsrc -run XXX -bench ReadLate -benchmem -benchtime 2000x -memprofile M -memprofilerate 1`, then `go tool pprof -sample_index=alloc_space -top`. The checked-in fixture is small (6 carried items, 4 monsters), so I also ran a temporary benchmark built from the same replies with 122 monsters, 30 ground items and 80 carried items (the file was deleted after the run and is not in this branch). Timings were taken at load 23 and are not quoted; bytes and counts do not depend on load.

| Read | B/op | allocs/op |
|---|---|---|
| `BenchmarkReadLate` (checked in; 68 KB and 1015 before the flat tape, V in the earlier doc) | 45 710 | 289 |
| fight-sized, 122 monsters, 30 ground, 80 items | 413 002 | 1030 |
| 80 items, no monsters | 210 103 | 527 |
| 122 monsters, no items | 194 133 | 625 |

Where the 413 KB goes (V, alloc_space of the fight-sized read, per read; about 30 KB of it is the test's own fake server):

| KB per read | Share | Site | Why |
|---|---|---|---|
| 58.2 | 14.3% | `(*rep).have`, `internal/d2dsrc/report.go:91` | `Report.Present` got 1493 strings for 232 units: the same five names appended per monster (`items.go:518`) and per item (`items.go:174`), plus the slice regrowing |
| 53.3 flat, 77.7 cum | 19.1% | `parseList` for monsters, `internal/d2dctl/verbs.go:16-30` | `Items` grows from nil by doubling; the row struct is wide (three strings, two slices) |
| 50.9 | 12.5% | `parseObjString`, `internal/d2dsrc/jsonx.go:58-61` | the tape of the 80-item dump, a fresh `[]node` each read |
| 35.1 flat | 8.6% | `(*builder).monster`, `items.go:491,520` | one `MonsterInfo` per monster and `snap.Monsters` regrowing from nil |
| 30.4 | 7.5% | `(*Client).readLine`, `internal/d2dctl/client.go:326-337` | one string per reply line |
| 25.0 | 6.1% | `strings.Fields` in the row parsers | one slice per row |
| 24.6 flat, 42.1 cum | 10.3% | `(*builder).dumpItem`, `items.go:98,172` | one `d2.Item` per item and the unsized `Extras.Items` map regrowing (`source.go:216`) |
| 23.9 | 5.9% | `(*builder).addItem`, `items.go:61` | `inv.Items` regrowing from nil |
| 18.3 | 4.5% | `(*Source).remember`, `cursor.go:71-86` | the cursor memory copies every carried unit on every read |
| 9.7 | 2.4% | `(*builder).ground`, `items.go:591,597` | same pattern as items |
| 4.4 | 1.1% | `DuplicateCarriedIDs`, `items.go:607` | a map over every carried item on every read to find shared ids |

Three changes, in order of return:

2a. `Report.Present` without duplicates (58 KB, 14%). Call `have` once per list, not once per row, or keep a seen-set in `rep`. `Report.Has` is the only reader outside the package (`internal/d2dmerc/d2dmerc.go:84,94`, V grep).
Can it change a decision: no, when `Has` answers the same for every field. Test: a table test over every checked-in reply fixture asserting `Has(f)` old against new for the union of field names, and that `Unknown`, `Derived` and `Source` are `reflect.DeepEqual`. Risk: low.

2b. Size the slices and slab the per-unit structs (about 60 KB, 15%; U, my split of the regrowth share of the V rows above). The row counts are known before the loops (`len(r.Lines)`, `len(mons.Items)`, the item list length): give `parseList`, `snap.Monsters`, `snap.Ground`, `inv.Items` and the `Extras` maps their capacity, and take the `MonsterInfo` and `d2.Item` values from one slice per read (`infos := make([]d2.MonsterInfo, n)`; `u.Monster = &infos[i]`).
Can it change a decision: no; the same values at different addresses. One caveat that the test must cover: a retained `*MonsterInfo` now keeps its whole slab alive, so nothing may hold unit pointers across many snapshots (U; `observe.go` keeps ids, not pointers, as far as I read). Test: `reflect.DeepEqual` of the full `Result` (Snap, Extras, Report) old against new over the fixtures, with the old builder kept in the test as the reference, the way `TestDisplayFrameUnchanged` does. Risk: low.

2c. Do not decode an unchanged item dump again (up to about 160 KB, 39% of a fight read and about three quarters of a town read). The carried items change on a pick-up, a drink, a sale; the dump is decoded 10 or more times a second regardless. Keep the last raw `dump items` line and its decoded result; when the next line is byte-equal, hand out a copy of the decoded `Inventory` and `Extras.Items` (two slice copies and one map copy instead of the tape, 80 `d2.Item`, the regrowth, `remember` and the duplicate-id scan).
Can it change a decision: no, on one condition that the card must prove: decoding is a pure function of the line, the tables and the tooltip cache. The cursor step (`cursor.go:14-48`) and `addrFromID` (`internal/d2denv/reader.go:85`) write into the inventory after decode, so they must run on the copy, every read, as today. Test: a scripted sequence (same dump three times, an item moved, an item on the cursor, the item put down, a tooltip arriving) read with the memo on and off, `reflect.DeepEqual` on every `Result`; plus a test that mutating one returned snapshot does not show in the next. Risk: medium (shared state between snapshots is exactly how a stale-item bug would be born); this is why it is third and not first.

Expected CPU effect of group 2 (U, arithmetic): the read is the largest remaining allocator, so GC work should fall roughly with its bytes, 30 to 60 percent of decode garbage depending on how far 2c goes. In process terms I will not give a number: the live cost of `Source.Read` was 6.0% cum (w2) to 12.0% (w1) before the flat tape, and the share of GC that belongs to it after the friendly fixes is unknown until the re-profile.

## 4. Group 3: every reader pays for a whole snapshot

V (code read): six call sites run the full eight-verb read and the full decode, each for its own use: `d2denv.Reader.Snapshot` (`internal/d2denv/reader.go:65`, behind the walker's observe, the fighter's `viewReader.Snapshot` and the poll), `d2dloot.Source.Snapshot` (`internal/d2dloot/d2dloot.go:49`), `d2dmerc.Reader.State` (`internal/d2dmerc/d2dmerc.go:51`), `d2dtown.Adapter.read` (`internal/d2dtown/adapter.go:72`). `Reader.Player`, `Reader.UI` and `Reader.Units` (`reader.go:106-125`) are each a full read too. Only the guard reuses a recent snapshot (`guardSnapshot`, `internal/bot/observe.go:1409`).
V (profile): in w1, 3.11 s of the 8.25 s in `Source.Read` came through the looter's own read; the walker's observe was 3.08 s.

This group is mostly review B's (who polls how often, and whether a reader may take a 100 ms old snapshot is a timing and therefore a decision question). Two parts are pure data shape and stay decision-equal:
- The merc reader needs the head dump only. A `Source.ReadMerc` that sends `dump player,stats,skills,ui,merc,time` and runs `builder.head` gives the same `MercState` without the item dump, the monster list and the ground list. Test: `FromResult(full read)` equals `FromResult(head-only read)` over the merc head fixtures in `internal/d2dsrc/testdata`.
- With 2c in place the looter's and the town's reads cost a fraction, with no change to when they read.
Sharing one snapshot between readers by age is NOT proposed here: it can change a decision and needs B's judgement.

## 5. Group 4: the sell count is judged up to three more times per `choresDue` (hot file, patch only)

V: `sellableOnce` (`internal/bot/sellable.go:44`) memoizes the town's sell judgement per snapshot, but only `resInputOpt` uses it. `choresDue` calls the raw `r.sellable(s)` at `internal/bot/goal.go:617`, `:624`, `:627`, and `makeRoomDue` at `goal.go:2429`. Profile, w2: `tripState -> choresDue` 3.71 s (3.75%), of which `sellable` 1.02 s and `makeRoomDue` 0.56 s; w1: 1.02 s and 0.45 s. Each judgement walks the pack through the rules engine and the shadow pass.

Patch for the integrator of `goal.go` (text only, I did not edit the file):

```
goal.go:617   if sell, left := r.sellable(s), ...        ->  r.sellableOnce(s)
goal.go:624   lowGoldSellOK(r.sellable(s), ...           ->  r.sellableOnce(s)
goal.go:627   fmt.Sprintf("%d items to sell...", r.sellable(s), ...  ->  r.sellableOnce(s)
goal.go:2429  return r.sellable(s) > 0                   ->  return r.sellableOnce(s) > 0
```

`goal.go:759` (`setSellLeft` after a vendor visit) stays as it is: it must judge the pack as it is after the sale.
Can it change a decision: no for the count; `sellableOnce` returns `sellable(s)` for the same snapshot pointer and fingerprint (level, gold, every pack item's id, cell, container and flags). One side effect changes and the card must say so: `sellable` also calls `ReconcileMarks` and the shadow pass's `Observe`, which then run once per snapshot instead of up to four times (V profile: `ShadowPass.Observe` is 75% of `shadowSell`). If the shadow pass counts observations, its counters change; that is review E's ground. Test: `TestSellCountOncePerSnapshotAndNeverFromTheGuardWorld` extended with `choresDue` and `makeRoomDue` on two builds, asserting the same `ChorePlan` and `emergency` with and without the memo and one judgement per snapshot.
Expected CPU effect: V about 1.6% of samples at the pin; mostly CPU, little garbage. Risk: low.

## 6. Group 5: one friendly set per snapshot, shared

V: after d2botgc2 and d2botgc3 each caller builds the set once per call, but there are many callers per snapshot: `observeKills` (`internal/bot/observe.go:811`), every `hostiles` closure (`observe.go:725`, one per `hostileNear`, and `resInput` runs several times a tick), `combat.Hostiles` (`internal/combat/target.go:177`), the missile readers with a nil catalog (`threat.go:137`, `dodge.go:75`), the necromancer and druid helpers, the rig's `FriendlyFn`, the display and the unit list. V benchmark: 1.2 KB and 4 allocations per build at 53 monsters, so this is now small: a few KB per snapshot each.
Also V: `friendlyKind` lower-cases the monstats AI string per unit per build (`internal/combat/friendly.go:69`); when the value has an upper-case letter that is one small string per catalogued monster per build (U whether monstats writes them capitalised; `BenchmarkFriendCatMemo` shows 13 allocations for a pass that needs 4 with a nil catalog, V).

Proposal: memoize the class answer (class id to `FriendlyWhy`) beside the monster memo, and let one holder per snapshot (keyed on the snapshot pointer and on "catalog or nil") serve every caller.
Can it change a decision: no, if the key includes the catalog variant; the nil-catalog callers get a different set today and must keep it. Test: `TestFriendlyInMatchesPerCall` and `TestFriendsOncePerSnapshotMatchesPerUnit` extended to the shared holder, Sorceress and Paladin, plus a snapshot mutated in place (the test rigs do that, V comment at `sellable.go:19`) to prove a stale set is not served.
Expected CPU effect: small (U, under 1%); it is listed fifth because the big part is already merged. Risk: low to medium (pointer-keyed caches and in-place mutation).

## 7. The rest

| Finding | Where | Evidence | Can it change a decision; proof | Size |
|---|---|---|---|---|
| A map of three maps is built for every NPC row with a monstats name | `internal/d2dsrc/items.go:567-571` | V: 6 allocations per read in `BenchmarkReadLate` | no; hoist to a package variable, existing `TestSnapshot*` act-class cases | tiny |
| `context.WithTimeout` plus `AfterFunc` per read and per verb | `source.go:102`, `reader.go:66`, `client.go:243-246` | V: over 20 allocations per read (alloc_objects of `BenchmarkReadLate`) | no | tiny |
| Unknown-field reasons built by string concatenation on every read even when the field is already known | `items.go:71`, `cursor.go:47` | V read | no; build the reason only on first sight | tiny |
| The command journal hashes every reply (sha256 after three regexp passes) and resolves its call site with `runtime.Callers` | `internal/d2dctl/journal.go:18-34,133-145,169-210` | V: 2.04 s (3.0%) in w1, 1.34 s (1.4%) in w2, 70% of `Prefetch`; on only with `D2DCTL_JOURNAL` | review E's; a lab slot pays it, a player's does not | 1 to 3% in the lab |
| `Reader` keeps the last whole `Result` alive, and the observer keeps `lastSnap` | `internal/d2denv/reader.go:80`, `internal/bot/observe.go:256` | V read | reason why snapshots cannot be recycled in place: do not pool `d2.Snapshot` itself | constraint |
| Quest board: the state file is loaded and the board derived on every tick | `questboard.(*Exec).derive` 5.60 s (8.2%), `(*Store).LoadSM` 2.32 s in w1 | V profile; not a snapshot view | review B or D | 8% in w1 only |
| `taskEnv.World -> fillRoute -> fillEarly` | 4.14 s (6.0%) in w1, 0.10 s in w2 | V profile; I did not read it | review B | w1 only |
| `d2bot-cpu-profile-2026-12-18.md` says the display frame and unit list are tiny in process terms | `main.chainSnap.func1` 0.05 s (w1), 0.23 s (w2) | V: confirmed live | none needed | closed |

## 8. Proposed cards (text only)

1. gcfacts: one line a minute with GC cycles, bytes allocated, bucket table size. owns `cmd/d2bot/heapguard.go`, its test; lane bot. Acceptance: the slot log carries `NumGC`, `TotalAlloc`, `HeapAlloc`, `BuckHashSys`, `PauseTotalNs` deltas per minute; no new ticker (the guard's 2 s read is reused); d2botreprof quotes them for both windows. Review E should confirm the line.
2. memprofrate: choose the memory-profile sampling rate. owns `cmd/d2bot/main.go`, `cmd/d2bot/heapguard.go`, tests; lane bot; after card 1. Acceptance: rate set before the first goroutine starts; the heap guard still writes a usable heap profile in its runaway test; the card result quotes `mProf_Flush` share and `BuckHashSys` at process minute 1 and minute 25 before and after. Not a play change; no dark launch.
3. readlean: no duplicate `Present`, sized slices, slabbed `MonsterInfo` and `d2.Item`, hoisted act-class table. owns `internal/d2dsrc/report.go`, `items.go`, `source.go`, `cursor.go`, `internal/d2dctl/verbs.go`, tests and a checked-in fight-sized benchmark; lane core (the card must name the files in `owns:`). Acceptance: `reflect.DeepEqual` of the whole `Result` against the old builder over every fixture; fight-sized read at or under 300 KB and 750 allocations (U targets from section 3, to be set by the first run); `go test -p 1 ./internal/d2dsrc ./internal/d2dctl ./internal/d2dmerc` green.
4. itemsmemo: reuse the decoded item dump while its line is byte-equal. owns `internal/d2dsrc/items.go`, `source.go`, `cursor.go`, tests; lane core; after card 3. Acceptance: the scripted equality sequence of section 3 (2c) with the memo on and off; the isolation test; items-only read under 60 KB.
5. mercread: head-only read for the merc reader. owns `internal/d2dsrc/source.go` (new `ReadMerc`), `internal/d2dmerc/d2dmerc.go`, tests; lanes core and bot (two cards if the lane rule asks for it). Acceptance: equal `MercState` over the merc head fixtures.
6. sellonce (patch for the `goal.go` integrator of the day, section 5). owns `internal/bot/goal.go`, `internal/bot/sellsnap_test.go`; lane bot. Acceptance: the extended memo test on two builds; the result names the shadow-pass observation count as the one thing that changes.
7. friendshare: class memo of the friendly kind and one set per snapshot. owns `internal/combat/friendly.go`, `internal/bot/observe.go`, tests; lane bot. Acceptance: the two equality tests extended, the in-place mutation test, two builds. Lowest priority; start only if the re-profile still shows `Friendlies` above 1%.

Order: 1, then the re-profile (TASK-75045), then 2 and 3 in parallel, then 4. Cards 5 to 7 only if the re-profile still shows their lines.

## 9. Not done, and limits

- No live measurement; every live share is from the pin before the three merged fixes. The fight-sized benchmark is synthetic (one monster row and one item repeated), so its bytes per unit are a lower bound for uniques with names and enchants.
- I did not count reads per second; that is review B's, and it is the multiplier for all of section 3.
- I did not read `fillEarly`, the quest board or the navigator; their lines in section 7 are profile numbers only.
- The mechanism for the growing bucket table and for the sweeper loops is U until card 1's numbers exist.
