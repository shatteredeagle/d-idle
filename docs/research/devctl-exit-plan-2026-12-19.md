# Leaving devctl: how the fork and the bot follow the maintainer's plan

> status: current, 2026-12-19 (owner-requested planning job, branch agent/devctlplan). Docs only: nothing built, run, pushed or posted; the cards were filed as Proposed backlog cards on 2026-12-19 (keys dx*, fk*; see backlog/tasks, branch agent/dxcards); no ADR or decision was created (the texts here are proposals). Card texts: [devctl-exit-cards-2026-12-19.md](devctl-exit-cards-2026-12-19.md). Consumers: the cards of that file, cut by the coordinator. Fork code is not in this repo (GPL); fork commits are cited by hash only and are on the fork's private remote per the records named.

Tags: **V** = read or run this session (what, said); **S** = taken from a record or inferred from code read, not run; **U** = not checked or cannot tell. Hours are my estimates (S) unless a record is named.

Upstream state read: public repo `psi29a/d2decomped`, main at `406318668` (2026-12-19), GET only: `docs/design/modding.md` (364 lines) and `docs/design/determinism.md` (93 lines) in full, `multiplayer.md` "Order", `control_channel.md` head, `CMakeLists.txt` options, and the file tree. `modding.md` last changed 2026-12-05 (V commits API).

## 0. Answers in short

1. **The maintainer gives a home to almost everything except the one thing the bot is: an outside program that drives and reads a running session.** His runner has "no socket, no wall clock"; bots come "later", as "clients on the game connection, once a d2d host speaks game.exe's protocol" (3.3). Between today and that day his plan has no channel for us. That gap is ours to carry, in the fork, behind one adapter.
2. **Nothing of his plan exists on his main yet** (V tree and grep at `406318668`): no scenario runner, no lockstep, no devctl CMake option, no `--mod`. The World-tick determinism test and `rules::GameClock` exist. So "re-home to his home" is possible today for zero items; it is possible in his *shape* for four (section 5, D3).
3. **"devctl removed from release builds" does not break us by itself.** The product ships our own fork build (decision 2026-11-06, `docs/decisions.md` line 36, V), so the option is ours to set. What breaks us is the later line "devctl removed" (3.3, last bullet) and, before that, every upstream change under the verbs. The product starts d2d with `--headless --devctl` and has no other path to the game (V `deploy/d2d-container/entrypoint.sh:165`, `internal/d2dctl/client.go`). One finding rides on this: his control channel page says "Never enable in shipped builds. There is no auth" (V `control_channel.md` lines 7 to 9), and we ship it (section 6, R7).
4. **The cheap move now is on our side of the wire**, not in the fork: pin the wire text with golden tests, put a verb map with a family and a future home on every verb the Go client can send, and make the lockstep `Pacer` step through a two-method interface. About 20 hours, no behaviour change, and each later stage then has a test that says whether the transport change was invisible.
5. **Lockstep is the worked first case (section 3).** Its engine half already sits on the fork's scenario runner (one injected time source, stepping source, `hash` and `events` verbs; V records sr-p1b-clock, sr-p4-driver, sr-sessiontick). What is left is to make that line the lab's binary without the night runs or the determinism proof noticing, in six stages with an off-switch each.
6. **Do not build toward his stage 2 or 3 API now.** Sections 2.3 and 3.3 are headings with bullets ("Later (to fill in)"); anything we write against them is a guess.

## 1. What the plan says, and where it is silent

Quotes are from `modding.md` at `406318668` (V).

| Topic | His words | Section |
|---|---|---|
| devctl's fate | "devctl stays a development tool until this replaces it, then goes." | Goals |
| devctl rules | "Development only (control_channel.md): not an API, not for tools, bots or mods. Replies change with any commit." / "New verbs only for d2d's own tests." / "A CMake option leaves it out of release builds." | Dev tooling, "devctl until then" |
| Runner | "Headless; it owns a GameSession and its tick. Deterministic by construction: no socket, no wall clock. Scenarios are C++ tests at first" | "Scenario runner" |
| Setup | "Setup operations (spawn, give, set a stat, go to a level, quest state) exist only here, never in play. Today's `debug` setters move here." | same |
| Input | "Input at two levels: `Command`s for rules tests; key, click and pad input for input and UI tests." / "Screenshots to a fixed folder." | same |
| Determinism done | "two runs of one scenario (same seed, same commands, with monsters, missiles and drops in it) give the same event log and state hash at fixed ticks" | 1.5 |
| Events | "hit, death, drop), plus miss, block, kill, quest step, state on and off ... Emitted in tick order" / "#849's combat journal maps onto this." | 1.4 |
| Reads | "What a handler may read ... Plain values and ids, not pointers or engine types" | 2.3 |
| Bots | "Tools and bots as clients on the game connection, once a d2d host speaks game.exe's protocol" / "devctl removed." | 3.3 |
| When | "Work in this plan that is also 1:1 work (stage 1) goes ahead now. Nothing in stages 2 and 3 starts before then." Dev tooling: "any time". | Order of work |

Silent or ambiguous (each matters to a row of section 2):

- **External drivers.** "no socket" is a property of the runner; the plan does not say whether a fork may put an adapter in front of it, nor whether a client "on the game connection" could ever hold the tick. A game connection to a host that ticks every 40 ms of its clock cannot step (S). So bot-in-the-loop determinism has no home in the plan. He wrote of #855 as an open question: "#855 (lockstep): the scenario runner's clock, or a stopgap until the runner exists?" and answered it on the PR with the runner (S `priorart/upstream-design-direction.md`).
- **Which connection.** 3.3 says "game.exe's protocol"; 3.1 keeps d2d's own LAN protocol "as the d2d-to-d2d path" (`Command`s in, View and Events out, rule 4). Whether a tool may join over the LAN protocol before the D2GS codec exists is not said (U).
- **Reads before stage 2.** Items 2, 3 of #849 go to "read calls in the engine's API (2.3), the View (3.3)". Until then there is no read path but devctl. No date ("the bar is an open question").
- **Input and item verbs.** "`Command`s; they already cover item moves and NPC trades": true inside the process; there is no way to *send* a `Command` from outside but devctl or a connection.
- **Vault.** "their fork": the only row that is ours by his word.
- **Release option.** Which build types count as release, and whether `--headless` (which "needs `--devctl`" today, S build plan 1.1) keeps working without it, is not said.
- **`d2ds` admin.** "gets its own admin path, not devctl" with no design; not a home for us.

## 2. The dependency table

One row per family of wire verbs or start flags. "Use" is where the Go side or the tools need it (V by grep and read this session unless tagged). "Home" is his section, or none. Options: **RH** re-home to his home; **UP** contribute upstream as a PR in his shape; **FK** keep in the fork behind a flag; **OWN** replace by something we own outside the engine. "Breaks" answers: what stops if this family is gone from the binary the product or the lab runs. Class is the fork map's (`priorart/fork-patch-direction-map.md`).

| # | Family (wire verbs, flags) | Class | Use on our side | His home | Option | Effort (h), risk | Breaks without it |
|---|---|---|---|---|---|---|---|
| 1 | **Lockstep**: `--lockstep`, `step n [render]`, `clock`, `lockstep on/off`, level builds waited for | A1 | `internal/d2dinput/pacer.go` (every Sleep is a `step`), `internal/d2denv` `LateClock` (`Detect`, `Watch`, `AfterGame`, `StopAfter`), `internal/scenario/d2dargs.go:23,40`, `tools/d2ddet/pair.sh`, `internal/d2dreplay`, 30+ tools scripts | 1.5 and the runner (the clock); an outside stepper: **none** | FK as an adapter over the runner's time source (done in the fork, S); UP only the build-wait as a 1.5 item | 25 to 35 for section 3; risk medium (touches every lab run) | every measured lab run, the determinism proof, replays, faster-than-real-time runs. The product does not start with `--lockstep` (V `internal/apppreset/apppreset.go:10`) |
| 2 | **Runtime `lockstep on/off` as the player's Pause** | A1 | `internal/d2denv/freeze.go` (product feature, `docs/pause.md`) | game.exe's own pause: the game menu stops the server's frames in a local game (V `determinism.md`, "the game menu") | OWN: open the game menu through the input path; FK as fallback | 4 plus one live check; low | the Pause button in the app |
| 3 | `--time-scale` | A1 | only the container entrypoint's `D2D_MODE timescale:N` (V grep); no Go caller found | none | drop from our use; FK costs nothing while A1 stays | 1 | nothing found (U for ops-repo scripts) |
| 4 | **Engine hash and event log**: `hash`, `events [since n]`, `scenario-setup`, `--scenario` | new (runner) | `internal/d2dctl/journal.go` (`CheckpointVerbs` holds `hash`, optional), `cmd/d2ddet` | 1.5 "done when" (hash, log); the runner (setup). The verbs: none | FK verbs; UP the runner library, hash and log (the plan's P6 split, owner decides) | 3 on our side; fork side built | the engine column of every determinism compare; the proof T1 to T7 |
| 5 | **State reads**: `ping`, `info`, `state`, `dump <sections>`, lists `monsters`, `npcs`, `ground`, `items`, `menu`, `caps` | C2 (+ upstream's own verbs) | `internal/d2dsrc` (the bot's only eyes), `internal/d2dworld`, `internal/d2dtown`, health beat, journal checkpoints | 2.3 read calls, the View (3.3); nothing today | FK now; RH when 2.3 exists; never OWN (no screen reading by design) | 4 to pin; re-home unknown (U) | the bot is blind: nothing runs |
| 6 | **Debug reads**: `debug level, levelmap, levelmonsters, presets, objects, objectlist, warps, warptriggers, doors, portals, players, missiles, grid, blocked, itemat, corpses, states` | C2 | navigation (`internal/d2dworld`, `d2dctl/levelmap.go`, `doors.go`, `warptriggers.go`), nav corpora, buffs | 2.3, 3.3 | FK; part already re-pointed at main's `warp_click_spot` (S forkmap section 5) | 4 to pin; carry cost per upstream round | navigation between levels, doors, waypoints, missile dodging |
| 7 | **Combat journal**: `--read-combat`, `debug combatlog, minions, skillstate` | A2 | `internal/d2dctl/combat_reads.go`, `internal/d2dcombat`, shipped flag (V `apppreset.go:11`) | 1.4 world events ("#849's combat journal maps onto this") | FK re-placed on upstream's event raise sites; UP the missing event kinds as 1.4 work (stage 1, "goes ahead now") | 8 fork; UP 10 to 16; medium (`strike.cpp` conflicts each round) | fight measurements (casts per kill, refusals), summon counts, the session-tier event log |
| 8 | **Raw input**: `click`, `rclick`, `move`, `key`, `text`, `wheel` | upstream's own | `internal/d2dinput/controller.go`, `d2dctl/town_verbs.go`, character select and creation, panels | "key, click and pad input for input and UI tests" (runner); in play: none until 3.3 | FK (they are his verbs today; they go when devctl goes) | 3 to pin | menus, panels, character screens, every click fallback |
| 9 | **Command verbs**: `cmd move, interact, skill, skillhold, pickup, belt, select, stat, skillpt, hand, place, use, resurrect, repair`, `buy`, `sell`, `waypoint`, `portal`, `pickup`, `menu choose`, `cast` | A3 (+ upstream's `cmd`) | `d2dctl/verbs.go`, `world_verbs.go`, `combat_verbs.go`: all movement and fighting | "`Command`s; they already cover item moves and NPC trades" (#849 items 8, 9); sending them from outside: none | FK through one feeder file in the fork; RH when a connection carries `Command`s | 8 fork, 4 pin; medium (each upstream signature change, S the `cmd::Buy` round) | the bot cannot act |
| 10 | **Item, gold, merc and quest verbs**: `item equip, unequip, move, identify, drop, merc-equip, merc-unequip, imbue, socket, personalize, reward-state`, `gold deposit/withdraw`, `labels`, `quest talk, hear, close, service, status, text`; flag `--item-verbs` | A3, C9 | `d2dctl/item_verbs*.go`, `item_service.go`, `quest_verbs.go`, shipped flag | `Command`s (as row 9) | FK; same feeder | in row 9 | gear changes, stash, quest hand-ins. Which C9 verbs the pinned binary has: U (the verb map card records `caps`) |
| 11 | **Lab setup verbs**: `--lab-verbs`, `debug goto, stat, statpts, skillpts, points, give, spawn, kill, die, quest, difficulty, mana, states, clearinv, enter, equip, hit, mon set, merc hire, object, belt, durability` | C1 | `internal/scenario` `pre` blocks (60 scenario files), `cmd/d2drill`, `cmd/d2dspawn`, `cmd/d2dsetup`, probes | the runner: "exist only here, never in play. Today's `debug` setters move here." | RH onto the fork's runner setup operations (scenario file at start, sealed at tick 0), then drop `--lab-verbs` from measured rows | 11 lab; fork side built (S sr-p2-loader) | CHEATED set-up rows, drills. Never shipped (V `apppreset.go:10`) |
| 12 | **Frame feed, cursor, screenshot**: `framefeed`, `cursor on/off`, `screenshot`, `step n render` | C3 | `cmd/d2dview` (stream), `tools/videofeed`, `tools/uishots` | "the scenario runner's screenshots" (#849 item 7): frames for tests, not a live stream; streaming: none | FK; OWN only if the product needs a stream after devctl (then a View client, 3.3) | 3 to put an interface in the viewer; low | the live game view in the app |
| 13 | **Vault**: `--vault-verbs`, `ground full/take`, `item full, vault, create, decode, purge`, `vault stats` | C5 | `internal/vaultkeep`, `internal/loot/vault.go`, `d2dctl/vault_verbs.go` | "their fork" | FK for good | 3 to pin (a fake exists, V `vault_fake.go`) | the vault |
| 14 | **Vault gold and respec**: `--vault-pay`, `debug paygold, creditgold`, `item price`, `debug respec, respecgold` | C5, C9 | `d2dctl/paygold.go`, `credit.go`, `respec*.go` | "their fork" (vault); respec: none | FK | in row 13 | paid vault actions, the Plan page respec |
| 15 | **Direct equip**: `item equipdirect, unequipdirect, wearset`, direct merc | C6 | `d2dctl/direct_equip.go`, `direct_merc.go`, vault equip | none ("their fork" by kind) | FK | in row 13 | vault equip in the app |
| 16 | **Overlay folder**: `--overlay-dir` | C4 | `internal/overlay`, `cmd/d2bot/d2dbackend.go:193`, bundle | 1.1 (`-direct -txt`), 2.4 (a mod slot; "#867's `--mod` is a candidate") | FK now; RH when 1.1 lands: our rows become a txt data mod | 6 at re-home; low | d.idle-mode table rows |
| 17 | **Ladder runewords**: `--ladder-runewords` | C8 | `d2dbackend.go:196`, knob `items.ladderRunewords` | "a data mod: Runes.txt `server` (#876)" | RH with row 16 (one data mod carries both) | in row 16 | Spirit and Insight in d.idle mode |
| 18 | **Cube make**: `cube make` | C7 | `d2dctl/cube_make.go`, `internal/vaultcube` | "a read call into the cube rules (2.3)" | FK; RH at 2.3 | 1 to pin | cube planning |
| 19 | **Save, quit, session**: `save`, `quit`, `--no-save`, `--seed`, `--toggle`, character select and create through rows 8 and 9, managed start and stop (`internal/d2denv/proc.go`) | B2 + upstream's own | `Client.Save`, `Quit`, `SaveCharacter`, the stop-rule save (`cmd/d2bot/d2dbackend.go:552-566`), `Cycler.LeaveGame` | atomic save: "on main (`components/d2s/save_file.hpp`)"; `save`/`quit` as verbs: none | B2 writer dropped at merge (S forkmap); verbs FK | 3 to pin; review card runendsave exists | clean shutdown, save at the stop rule, hero cycling |
| 20 | **Recording tap** (`internal/d2dreplay`, contract `replay.md`) | ours | a tap between client and d2d | none; survives any transport that is line-based | OWN (already) | 0 now | replays |
| 21 | **Tools that open the socket themselves** | ours | 10 Python files with their own socket code (V grep `AF_UNIX`: `tools/probes/*`, `tools/videofeed/*`, `tools/itemverbs/*`, `tools/emu/det_scenarios_lab.py`, `tools/bounce3/repro_kick.py`), about 40 scripts that pass `--lockstep` or `--lab-verbs` | none | OWN: one client, one arg builder | 3 to list, then per tool | each is a second place a wire change must be made |
| 22 | **Fidelity patches** B1 itemgen, B3 ladder uniques, B4 Tyrael door, B5 candidates | B | none on the wire | upstream main (merged, or decomp lane packs) | RH at each merge (drop ours); B4 needs one lab drill | in the line merge | nothing; B4 unknown (U) |
| 23 | **Fork housekeeping** C10, release CI | C10 | bundle releases | none | FK | in the line merge | releases of the bundle |

Reading the table: rows 5, 8, 9 are the bot's eyes and hands and have no outside home until 3.3. Rows 1, 4, 11 are the lab and already have a fork-side home in his shape. Rows 13 to 15 are ours for good by his word. Rows 16, 17 are the only ones a *stage 1* item of his (1.1) removes from the fork.

## 3. Lockstep: the first fully worked case

### 3.1 What "lockstep" is today (V unless tagged)

| Layer | Piece | Where |
|---|---|---|
| Fork, old | patch A1: `--lockstep`, `--time-scale`, verbs `step`, `clock`, `lockstep`, `timescale`, skip-draw while stepping, idle frames waiting on the socket, 13 call sites in `main.cpp` | S forkmap A1 |
| Fork, new (branch `scenario-runner`, `5051ddd36`; fixes `sr-sessiontick` `63100bb9e`, `sr-r3-levels` `b7887427d`) | one injected time source; the stepping source runs one tick per requested frame and no idle frames; `lockstep.cpp` is verbs over that source; `AppSession`; verbs `hash`, `events`, `scenario-setup`; `--scenario FILE` (implies `--headless --lockstep --no-save`); `ScriptDriver`, `PolicyDriver`; world-tier binary `scenario-run` | S records sr-p1b-clock, sr-p4-driver, sr-sessiontick, sr-r3-levels |
| Bot clock | `Pacer`: `Sleep(d)` sends `step k` (k up to 50 per exchange) and maps the reply's `game_ms` to virtual time; `Watch`, `AfterGame` run on the stepping goroutine | `internal/d2dinput/pacer.go` |
| Bot env | `LateClock.Detect` asks `clock` once and installs the Pacer; `StopAfter` (stop rule in ticks); `Poll`; readers and the world tracker take `clk.Now` | `internal/d2denv/env.go:93-124, 185-440` |
| Wall reads left in lockstep paths | tooltip age, link guard throttle, link wait ends | review F4; card lockstepclocks2 proposed there |
| Journal | every command with its tick and a reply digest; a checkpoint every N ticks over `dump player,stats,items,quests,ui,merc`, `monsters`, `ground`, `hash` (`hash` optional) | `internal/d2dctl/journal.go:95-103` |
| Compare | `cmd/d2ddet compare` (exit 0, 1, 3) | `tools/d2ddet/pair.sh` tail |
| Run end | save at the stop rule on the stepping goroutine | `cmd/d2bot/d2dbackend.go:552-566`; review F7 |
| Runs that depend on it | Proving Ground rows (`SetupD2DArgs`, `BotD2DArgs` both begin with `--lockstep`), the pair runs, night arms and recert on the pinned binary, the proof rows T1 to T7, replays, drills | `internal/scenario/d2dargs.go`; S build plan section 5 |
| Product | starts without `--lockstep`; uses `lockstep on/off` only for Pause | `apppreset.go:10`, `freeze.go` |

### 3.2 What his plan gives instead

- **The clock**: the World's tick. On his main `World::tick(orders, now, last)` takes time as arguments and `rules::GameClock` maps the frame clock to game time (V `determinism.md`). The seam the fork's stepping source feeds is his own mapping, so the engine half of A1 is in his shape already (S sr-p1b-clock).
- **Who steps**: the runner. In the fork that is three drivers: `ScriptDriver` (commands from the file), `PolicyDriver` (a C++ function), and the socket path. The record is plain that the last is "a verb set over today's socket pump, not a `Driver` subclass" (S sr-p4-driver, "Left"); it gave the same hashes as the auto-run path in five runs of two scenarios (S sr-sessiontick).
- **The proof**: his "done when" (same event log and state hash at fixed ticks). Met for the World and for the scripted session tier on one host and one build (S Fable review verdict); not met in any wording that includes the bot beyond a 13 to 15 second run (review F1).

### 3.3 What in our lockstep has no home in his plan

| Piece | Why no home | What we do |
|---|---|---|
| An outside process that holds the tick | "no socket"; bots are real-time clients "later" | fork-only adapter for good; ask him the design question once (D2) |
| Reads and input between two ticks from outside | rows 5, 8, 9 | same adapter |
| `step n render` (a drawn frame per tick so the hover pick follows the mouse) | his runner has "Screenshots to a fixed folder", no per-tick draw for a client | keep; pin its text; count its callers (verb map) |
| Runtime `lockstep on/off` as Pause | not his concern; game.exe's own pause is the menu | row 2: move Pause to the menu |
| `--time-scale` | none | stop using (row 3) |
| The journal of dump digests | ours by design (bot-side oracle) | stays; the engine `hash` is the second column |
| Pay and direct-equip verbs refused under lockstep | fork rule (ADR 0029 writes) | stays with rows 13 to 15 |
| Level builds waited for in id order | 1.5-shaped but not on his main | the one upstream offer of this family (D3) |

### 3.4 How the bot's stepping loop changes

Three possible shapes; the Go side should not care which one is under it.

1. **Today, and through stage L4**: the bot is the master. `Pacer.Sleep` sends `step k`, the engine runs k frames of one tick each, replies with the clock. Reads and commands go between two `step` exchanges; a command lands in the first frame of the next step. Nothing changes in Go when the engine implements `step` over the runner's stepping source (it already does on the new line).
2. **A blocking driver in the engine** (plan 2.1's shape): the runner calls `orders(tick)` and the adapter pumps the socket inside it until the client says go. On the wire this can still be `step k` (the adapter counts down k calls), so shape 2 is invisible to Go. It is only worth building if upstream wants that shape; for determinism the record calls the two equivalent.
3. **Tick-granular wire** (the engine announces each tick, the client answers with orders): `Sleep(d)` becomes k round trips instead of one. The hooks that must keep their order (`Watch`, `AfterGame`, `StopAfter`, the journal checkpoint "right after the step that crossed a multiple of Every") already run on the stepping goroutine after each chunk, so they survive with chunk size 1. Cost is socket round trips per tick (U, not measured; today's rate is about 3,000 ticks per second in town per the `Step` comment).

What cannot move to the runner's world tier at all: the bot acts through the client (clicks, keys, panels, menus: rows 8 and 9 are bound to the app's UI objects, S build plan 2.1 "Honest limit"). The bot's home is the session tier until its input is `Command`s only.

So the Go change is small and can be made now: `Pacer` and `LateClock` take a `Stepper` (`Step(ctx, n)`, `Clock(ctx)`) instead of `*d2dctl.Client`; a test fake implements it with chunk 1 and chunk 50 and shows the same hook order. That is the template for the other families: **narrow interface at the adapter, golden text under it, transport free to change.**

### 3.5 What must keep working during the transition

- Night arms, earned runs and recert on the **pinned** binary; the recert script refuses any other engine (S build plan section 5 step 1). No stage below touches the pin before L3.
- The world-tier proof values of sr-p5-proof and its day-2 repeat: a new line build must reproduce them or say why (hash format change is a finding, not a pass).
- `d2ddet compare` semantics and exit codes; journals of old and new binaries stay comparable on the dump columns.
- Proving Ground rows start unchanged (`d2dargs.go`) until L5.
- Replays (`internal/d2dreplay`, contract `replay.md`).
- The Pause button (row 2) until its own card lands.

### 3.6 Staged path, with the off-switch of each stage

| Stage | What | Where | Off-switch | Gate to pass |
|---|---|---|---|---|
| L0 | Pin the lockstep wire text (requests and reply grammar of `step`, `step n render`, `clock`, `lockstep on/off/pause`, `hash`, `events`), and the `Stepper` interface under `Pacer` | bot repo (cards dxwirepin1, dxstepper) | plain revert; no behaviour change | unit tests; pair run unchanged |
| L1 | Close the bot-side holes the review named: lockstepclocks2 (F4), runendsave (F7), t6stretch (F1) | bot repo (cards exist as proposals in the Fable review) | each is its own revert | stretched T6 green or first divergence named |
| L2 | One fork line: current line + upstream main + `scenario-runner` + `sr-sessiontick` + `sr-r3-levels`; build as a side binary | fork (card fkline) | it is only a file beside the pin | fork ctest; world-tier proof values; live wire check (card dxwirelive) |
| L3 | Lab default binary flips to the L2 build at a paired-batch boundary (standing rule of 2026-12-08) | lab (card dxlabcut) | point the default link back to the old pin | held-out seeds on both binaries compared by journal; owner decision D4 for anything earned |
| L4 | The engine `hash` becomes required when `caps` lists it; `d2ddet` says engine-first or bot-first | bot repo (card dxhashfirst) | `optionalVerb` entry back | five-run compare without `-ignore` |
| L5 | Set-up by scenario file at start (sealed at tick 0) instead of `--lab-verbs` after start, row by row | lab (cards dxsetupfile, dxsetupflip) | env switch per run, default `verbs` until flipped | same journal after the start for the converted rows |
| L6 (wait) | His runner or 1.5 work lands: re-base the fork runner onto his shape; the adapter stays ours | fork (card fkrunnerrebase) | stay on the last line | check at every merge (build plan K4) |

### 3.7 Tests that pin the wire

Exists (V): `internal/d2dctl/client_test.go:413-417` (`step`, `clock` against the in-process fake), `journal_test.go` (record format, `clock=` masking), the fake's lockstep model (`internal/d2dctl/fake/fake.go:46,91`), fork-side `test_sr_p1b_stepping`, `sr_p4_scenario_d2d`, `sr_sessiontick_d2d` (S records). Missing: text recorded from a **real** binary and replayed against both the Go parser and the next binary. That is cards dxwirepin1 (golden files, offline) and dxwirelive (the same files against a binary on the worker host), with a fork-side test that reads the same files so a break shows on the side that caused it.

## 4. The other families, same block each

Each: home; option; effort; breaks; first safe step; off-switch. Cards are in the cards file under the key named.

- **State reads (row 5).** Home 2.3 and the View, not built. FK. Pin 4 h. Breaks everything. First step: golden replies of `info`, `state`, each `dump` section and the five lists from the pinned binary, parsed by `internal/d2dctl/parse.go` and `internal/d2dsrc` in tests (dxwirepin2). Off-switch: none needed (tests). Later (wait): when 2.3 read calls exist, the fork's dump handlers call them instead of reading the World (fkreadsapi); the wire stays.
- **Debug reads (row 6).** As row 5; same card for the pin. Fork step now: verbs registered from fork-only files, one line each in upstream files (fkverbfiles), which is what makes each upstream round cheaper. Off-switch: the old line.
- **Combat journal (row 7).** Home 1.4. Two moves. Fork: place the notes where main raises attack and kill events, ring and verbs in their own files, wire unchanged (fkjournal); off-switch `--read-combat` absent. Upstream: the missing event kinds are stage 1 work in his own list; a PR that adds one kind with a tick-order test and no devctl is in his shape (upevents, needs D3). Bot: nothing until an `events` reply can replace `debug combatlog` (dxeventsread, wait).
- **Raw input (row 8).** Home: runner input level for tests only. FK. Pin 3 h in dxwirepin3. Breaks menus and character screens. Off-switch none. Wait item: nothing to build.
- **Command verbs (row 9) and item, gold, merc, quest verbs (row 10).** Home: `Command`s, in process only. FK through one feeder file (fkcmdfeed): every verb builds a `Command` or the client's own message in one place, so an upstream signature change is one edit. Pin in dxwirepin3. Off-switch: `--item-verbs` off for the gated ones; the old line for the rest. Wait item: a connection that carries `Command`s (dxgameconn spike, only on D6).
- **Lab setup verbs (row 11).** Home: the runner. This is stage L5 above (dxsetupfile, dxsetupflip). Drills that poke state mid-run (DIAGNOSIS writes) stay on `--lab-verbs`: the runner seals at tick 0 by design, and that is the correct boundary for measured runs only. Off-switch: env per run.
- **Frame feed, cursor, screenshot (row 12).** Home for tests only. FK. First step: `cmd/d2dview` reads frames through a small source interface (dxviewsrc), so a second source can be added without touching the mux. Off-switch: none needed. No new video work (freeze): this is a seam, not a codec.
- **Vault, vault gold, respec, direct equip (rows 13 to 15).** "their fork". FK for good. First step: pin (dxwirepin4; `vault_fake.go` already models the verbs). The one engine fix inside C5 (the item id counter, S forkmap) is B-shaped and belongs to the decomp lane if a differential can be built (U).
- **Overlay folder and ladder runewords (rows 16, 17).** Home 1.1 and 2.4. FK now. Wait: when `-direct -txt` is on his main, the bot writes its rows as a txt data mod folder and both flags leave the fork (dxdatamod). Off-switch: knob `items.ladderRunewords` (0 by default in code, 1 in the app preset) and the `--overlay-dir` argument stay until the mod path has run a night.
- **Cube make (row 18).** Home 2.3. FK. Pin in dxwirepin4. Wait.
- **Save, quit, session (row 19).** Atomic save is on his main: the fork's writer copy goes at the line merge (fkline). `save` and `quit` are his own verbs today and go with devctl; character select and creation ride on rows 8 and 9. First step: pin `save`, `quit` and the character-screen `state` tokens (dxwirepin3); the review's runendsave card fixes the shutdown path. Off-switch: none needed.
- **Recording tap (row 20).** Ours; add the golden files of the pins as replay fixtures where the formats match (no card; note in dxwirepin1).
- **Tools (row 21).** First step: a list of every script and binary that opens the socket or builds d2d arguments itself, with dead ones marked (dxtoolsweep). Then one arg builder (`internal/scenario/d2dargs.go` is the model) and one client per language. Off-switch: per tool.
- **B list (row 22).** Dropped at the merge; Tyrael door needs one lab drill on the merged line (a regression check under the freeze, not progress evidence). B5 candidates are the decomp lane's.
- **C9 side branches.** Whether the pinned binary has the quest, service and respec verbs is U: the verb map card records the binary's `caps` and marks Go methods whose verb no deployed binary answers.
- **C10 (row 23).** Carried; `ci.yml` conflict resolved in fkline.

## 5. Order, and the decisions that need the owner

### 5.1 Sequence

Numbered in filing order. NOW = cheap, needs nothing from the maintainer. GATE = needs an owner decision named. WAIT = needs something on his main.

| # | Card | Lane | Depends on | Class | Hours |
|---|---|---|---|---|---|
| 1 | dxverbmap | bot (+ core test) | - | NOW | 4 |
| 2 | dxwirepin1 (lockstep family) | core | - | NOW | 3 |
| 3 | dxstepper | core + bot | 2 | NOW | 3 |
| 4 | dxtoolsweep | ops | - | NOW | 3 |
| 5 | dxwirepin2 (reads, debug reads, combat reads) | core | 1 | NOW | 4 |
| 6 | dxwirepin3 (input, command, item, session) | core | 1 | NOW | 4 |
| 7 | dxwirepin4 (vault, gold, equip, respec, cube) | core | 1 | NOW | 3 |
| 8 | dxcontract | api (it owns the wire contract doc) | 1 | NOW | 2 |
| 9 | lockstepclocks2, runendsave, t6stretch | bot, lab | - | NOW (texts in the Fable review) | per review |
| 10 | dxwirelive | lab | 2, 5, 6, 7 | NOW | 4 |
| 11 | fkline | fork | 10 | NOW | 8 to 12 |
| 12 | fkdevctlopt | fork | 11 | NOW | 3 |
| 13 | fkverbfiles | fork | 11 | NOW | 6 |
| 14 | dxpausemenu | bot | - | NOW (live check box) | 4 |
| 15 | dxshipcheck | ship | 1, 12 | NOW | 3 |
| 16 | dxlabcut | lab | 9, 10, 11 | GATE D4 | 4 + a night |
| 17 | dxhashfirst | core + lab | 16 | NOW after 16 | 3 |
| 18 | dxsetupfile | lab | 16 | NOW after 16 | 8 |
| 19 | dxsetupflip | lab | 18 | NOW after 18 | 3 |
| 20 | fkjournal | fork | 11, 5 | NOW after 11 | 8 |
| 21 | fkcmdfeed | fork | 11, 6, 13 | NOW after 13 | 8 |
| 22 | dxviewsrc | api | - | NOW, low value until 12's home moves | 3 |
| 23 | upoffers (devctl option, build-wait, event kinds; runner split is the plan's P6) | decomp (drafts) | 12, 11 | GATE D3 | 3 per draft |
| 24 | dxdatamod | bot + fork | his 1.1 on main | WAIT | 6 |
| 25 | dxeventsread | core + bot | his 1.4 on main, or 20 | WAIT | 6 |
| 26 | fkreadsapi | fork | his 2.3 on main | WAIT | U |
| 27 | fkrunnerrebase | fork | his runner or 1.5 work on main | WAIT | U |
| 28 | dxgameconn (spike, docs) | commons | D6 | GATE D6, WAIT | 4 |

NOW total before the first gate: about 60 to 70 hours across lanes (S), of which about 23 are the bot-repo items 1 to 8.

### 5.2 Decision points (questions for the owner, with my recommendation)

> DECIDED (owner, 2026-12-19 and 2026-12-22, coordinator-relayed; recorded in docs/decisions.md section "earlier owner decisions recorded late"): D1 PIN (V); D2 asked of the maintainer, unanswered (S); D3 held, the D3(b) level-id-order offer dropped (U); D4 as recommended with the lab flip gated on wire pins and the earned Andariel re-run (V); D5 probe first (dxpausemenu), switch only if it passes (U); D6 no code spike, a docs-only bot-client protocol design card (U); D7 remove the `timescale:*` case from the container entrypoint (done, U for the PR number). The recommendations below are kept as written.

- **D1. Do we accept that the product ships a fork with the control channel compiled in until a game-connection client exists?** Recommend yes, written down as a decision, with R7's mitigation card (dxshipcheck) as its condition. The alternative (no devctl in the product) has no path today.
- **D2. Do you ask the maintainer the design question: what is an outside driver to the scenario runner, and may a fork keep a socket adapter in front of it?** Recommend yes, once, by you, short (the slice note's 4.2 item 1 has the wording). His answer decides whether shape 2 of section 3.4 is ever worth building. Agents send nothing.
- **D3. Which pieces do we offer upstream, in his shape?** Recommend, in this order: (a) the CMake option that leaves devctl out (his own bullet, a few lines, nothing of ours in it); (b) level builds waited for in id order as a 1.5 item with a two-process test; (c) one 1.4 event kind with a tick-order test; (d) the runner library, hash and log only after D2 is answered. None is a decomp claim, so the decomp lane's standing go does not cover them: each needs your go.
- **D4. When does the lab default binary flip to the scenario-runner line, and does the product engine follow?** Recommend: lab default at the next paired-batch boundary once dxwirelive is green (standing rule 2026-12-08); the product pin only after the earned Andariel gate is re-run on it, because a new line is a new shipping engine under the earned-evidence rule.
- **D5. Pause: move the player's Pause to the game menu (game.exe's own pause) and keep `lockstep on/off` as a fallback?** Recommend yes after the probe in dxpausemenu; it removes the product's only use of patch A1. U until the live check: whether the socket keeps answering and the frame keeps drawing with the menu open.
- **D6. Do we want a spike on the bot as a client of d2d's own LAN protocol before the D2GS codec exists?** Recommend not now. The plan words bots onto "game.exe's protocol"; the LAN protocol is his to change and has a strict reader. Revisit when his multiplayer order reaches step 4.
- **D7. Does `--time-scale` stay in the container entrypoint?** Recommend remove on the ops side unless a tester uses it (U).

## 6. Now versus wait, and the risks of each

**Do now** (cheap, lowers every later cost): items 1 to 8 of the sequence (verb map, four golden pins, `Stepper`, tool sweep, the contract line). They cost about 23 hours, change no behaviour, and turn "replies change with any commit" from a surprise at night into a failing test at merge. Then one fork line (item 11) so there is a single stack to carry, with the verbs in fork-only files (item 13).

**Wait for** (building early is guessing): the 2.3 read API, the View client, `--mod`, his event set, his runner. Each has a WAIT card with the trigger to look for at every upstream merge (add the four greps to the merge checklist: `scenario`, `DEVCTL`, `--mod|-direct`, new `Event` kinds).

| Risk | If we wait | If we move early |
|---|---|---|
| R1 His plan changes (draft "for discussion"; stage 2 bar is an open question) | nothing lost | interfaces built against 2.3 or 3.3 are thrown away. Mitigation: build only our side of the wire (section 3.4 template) |
| R2 Our determinism proof rests on the socket path | it stays a fork-only path; every upstream merge can break it silently | the pins and dxwirelive make a break loud; the world-tier proof does not use the socket at all (S sr-p5-proof), so the engine claim survives a socket change |
| R3 He lands his own runner or clock work | our 173-commit stack plus the runner conflicts with it at once (build plan K4) | a line already merged with his main, with the clock behind one seam, is the smallest possible conflict |
| R4 Upstream drift under the verbs (2,390 commits in 9 days, S forkmap) | each round needs hand ports in `strike.cpp`, `world.hpp`, `cmd` | fkverbfiles, fkjournal, fkcmdfeed cut the touch points; cost about 22 hours once |
| R5 devctl deleted from his main | far (3.3, after a protocol host) but total: rows 5, 8, 9 lose their base | the fork carries `components/devctl` itself from that day; it is small and already a dispatcher (S build plan 1.2). No action now beyond knowing it |
| R6 Offering upstream too early (he called devctl "not an API") | none | a declined PR costs standing; so offers are his own bullets only (D3) |
| R7 We ship a channel he says never to ship ("no auth ... can drive input, dump state, and in principle write files") | exposure stays whatever it is today (U: socket directory mode and bundle layout not audited here) | dxshipcheck audits and pins the socket's place and mode in the bundle and the container; the Go client already dials only unix sockets (V `client.go:8-9`) |
| R8 Cutover skews evidence | none | L3 changes the engine under measured runs: held-out seeds on both binaries, and nothing earned moves without D4 |

## 7. Not settled here

- U: whether the lab's default binary is still the 2026-12-09 line; the records say the runner was built beside the pin, and nothing read here says the default moved.
- U: which C9 verbs any deployed binary answers; whether ops-repo scripts use `--time-scale`.
- U: the product's socket location and permissions (R7).
- U: cost of a tick-granular wire (section 3.4, shape 3); not needed unless D2 is answered that way.
- U: whether the game menu pause leaves the channel and the frame feed alive (D5).
- Card keys were not checked for clashes across worktrees; check at filing (`ls` of every worktree's `backlog/tasks`).
- No glossary term is proposed. Proposed decision text, for the coordinator or the owner's session only: "The d.idle product ships its own d2d fork build with the control channel compiled in; the bot reaches the engine only through the verbs listed in the verb map, each with a family and a future home in the maintainer's plan; the channel leaves the product when a game-connection client exists" (D1).

## 8. Files read and commands run

Read in full: upstream `docs/design/modding.md`, `docs/design/determinism.md` (GET, tip `406318668`); `docs/research/priorart/upstream-design-direction.md`, `fork-patch-direction-map.md`, `scenario-runner-slice.md`; `docs/research/scenario-runner-build-plan.md`; `docs/upstream/MAINTAINER-INDEX.md`; `docs/probes/fable-review-scenariorunner-2026-12-19.md` (`git show 4fcd66832:`); `docs/probes/sr-p4-driver.md`, `sr-sessiontick.md`; `internal/d2dinput/pacer.go` (first 200 lines), `internal/scenario/d2dargs.go`, `internal/d2denv/freeze.go`, `internal/apppreset/apppreset.go` (head), `tools/d2ddet/pair.sh`. Read in part: banners of all `docs/probes/sr-*.md`; `docs/decisions.md` (Current truth and the fork and upstream lines by grep); `docs/contracts/backend-contract.md` (first 40 lines); `internal/d2dctl/client.go` (120 lines), `journal.go` (lines 20 to 115), `verbs.go` (515 to 547); upstream `multiplayer.md` "Order", `control_channel.md` (25 lines), `net-host.md` (grep). Not opened: `docs/d2d-determinism.md` beyond what the build plan and review quote, the fork drafts under `docs/upstream/drafts/`, the fork checkout itself (no git checkout of the fork is on this box; everything about fork code is S from the records).

Commands: `gh api` GET on the public repo (commit, contents, tree, commits of one path); `git worktree add`, `git fetch origin`, `git show`; `grep` over `internal`, `cmd`, `tools`, `deploy`; `python3 -I tools/lanes/check.py --lane-of <path>` for every `owns:` path in the cards file; `go run ./cmd/leakcheck -mode fail`; `tools/preflight-local.sh`.
