# Synthetic check of the 60-minute park (Neo checklist item 10), 2026-12-10

Card: parksynth. Owner request: do not wait an hour. Promises: `docs/releases/0.1.6-neo-checklist.md` item 10, `docs/releases/0.1.6.md`, ADR 0036 item 6, `docs/playcap.md`. No live game, no production change. Tags: V = verified by a test that runs here (fake clock, fake game view, in-process HTTP); S = read from code only; U = not covered.

## Tests (all new, test files only)
- `internal/bot/playcapsynth_test.go` `TestSynthParkedHeroWaitsInTownAndQueuedErrandsWait`: real Runner loop, fake world, fake gate and fake `VaultKeep` (the keeper that carries Keep, scroll Identify, old Sell and Equip), Sorceress and Paladin.
- `internal/watch/playcapsynth_test.go` `TestSynthParkInstantSaleRunsAndQuoteTapUnparks`: real cap on a fake clock behind the real `PlayCapAPI.Observe`, the real vault POST routes (`/api/vault/sellquote`, `/api/vault/sell` with a fake sale actor) and `GET /api/playcap`.
- `cmd/d2bot/playcapsynth_test.go` `TestSynthParkBannerOverHTTPAndResume`: real cap, real quest board desk (scripted fake world), `/api/glance` fetched over HTTP from an in-process hub (`watch.NewSim`), real `POST /api/playcap/resume`. Two classes.
- Existing, unchanged and still green: `internal/playcap` (clock, park once, Act releases, pause, restart), `internal/bot` `TestPlayCapParksInTownAndResumes`, `internal/questboard` `TestParkHint*`, `cmd/d2bot` `TestPlayCapNeedStates`.

## Promise by promise
| # | Promise | Test | Result |
|---|---|---|---|
| a1 | Below the cap: not parked, no banner | glance test at 59 min; watch test at 50+50 min after a tap | PASS (V) |
| a2 | At the cap: parked, banner "Parked: waiting for you", hint names the next quest | glance test: row `playcap:parked`, sev warn, Sub "Next: Den of Evil. Akara asks you to clear the cave north of the Blood Moor. Tap Start on it, or give any order, to send" (both classes); `GET /api/playcap` shows parked, parkedSince, schema `watch.playcap/1` | PASS (V); see finding 1 |
| a3 | Hero stands in town, state is not the player's Pause | bot test: area 1, `Status().Activity` "Parked: waiting for you", state InTown, no field work | PASS (V) |
| b1 | Queued Keep / scroll Identify / old Sell / Equip wait while parked (also "Keep now") | bot test: fake keeper with 2 pending and a trip wanted, 300 ms parked, 0 runs; after the gate opens they run | PASS (V for the loop gate; the real `Keeper` queue is S: `Pending()` carries all four kinds per docs/vault.md) |
| b2 | Gold reveal and instant sale run at once | watch test: the sale POST answers 200 and calls `SellNow` while parked | PASS for the instant sale (V). Gold reveal and direct Equip share the route-level path (no park check anywhere in `internal/watch/vaultapi.go`, grep V) but are not driven separately here (S) |
| c1 | A Sell quote tap (changes nothing) resets the clock | watch test: tap at 50 min, still not parked at 100 min, parked at 111 | PASS (V) |
| c2 | Any accepted tap unparks and restarts the clock | watch test: a sale POST while parked: parked false, remaining 3600 s | PASS (V) |
| c3 | A refused tap does not count | watch test: sell without confirm gives 400, still parked | PASS (V) |
| c4 | Resume ends the park | glance test: `POST /api/playcap/resume` gives 200, cap unparked, banner row gone, clock restarts (parks again 61 min later) | PASS (V) |
| c5 | Start ends the park | existing `TestPlayCapObserveCountsAcceptedPlayerPostsOnly` (stub accept route) and `playcap` tests; the real quest accept route is not driven here | PASS with a stub (S for the real route) |
| d | Mac dashboard banner string | recorded above from the JSON the dashboard reads; DOM golden `internal/watch/testdata/glancepanels/needs-you_parked.txt` shows the generic hint | PASS (V); the Mac rendering itself is U |

## Mutation checks (each reverted with `git checkout`)
| Mutation | Tests that failed |
|---|---|
| `playcap.go` Tick never parks | watch and d2bot synth tests |
| `playcap.go` `Act` does not reset or unpark | watch and d2bot synth tests |
| `goal.go` `playCapStep` call removed | bot synth test (timeout waiting for the parked state) |
| `playcapapi.go` Observe does not call `Act` | watch synth test |
| `playcapwire.go` banner text changed | d2bot synth test |

## Findings (no production change made)
1. `internal/watch/glance.go:429` `cleanNeed` cuts `Sub` at `glanceTextMax` (120). The real hint for the Den of Evil is longer, so the dashboard JSON ends "...Tap Start on it, or give any order, to send" without "the hero on". The quest name and "Tap Start" survive, so the checklist promise holds; cosmetic only. The DOM golden does not show it because it uses the short generic hint.
2. `internal/bot/goal.go:822-831` and `:767-777`: a parked hero runs `rest`, which starts a chores trip when `needChores` says so; stage 2 of that trip calls `VaultKeep.Run` when `Pending() > 0`. So queued Keep, Identify, old Sell and Equip are NOT strictly held while parked if the hero also needs a chores trip (potions, repair). `docs/vault.md` line 269 already says "unless a chores trip happens to run"; the 0.1.6 notes and checklist item 10 say they simply wait. Not driven here (U): the synthetic tests use a hero that needs no chores. Whether this should be a note change or a code change is the owner's call.
3. Neo checklist item 10 text says "Parked: waiting for you" is a banner; in code it is a Needs-you row (`playcapwire.go:68-85`) and `docs/playcap.md` says the Resume verb is carried in the API and drawn later ("Not in this card"). Whether the Mac panel shows a Resume button is U.

## Not covered
Mac rendering, real `Keeper` queue under a parked runner, the real quest-accept route, the launcher notification (`cmd/didlebundle/monitor.go`), gold reveal and direct Equip as separate POSTs, restart while parked (covered by `internal/playcap` `TestPersistsAcrossRestart`).

Commands: `go test -p 1 -count=1 -run TestSynth ./internal/bot ./internal/watch ./cmd/d2bot` at nice 19.
