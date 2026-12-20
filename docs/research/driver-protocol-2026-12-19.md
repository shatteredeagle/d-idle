# The driver protocol our bot needs (needs first, upstreamable parts marked)

> status: current, 2026-12-19 (card drvproto, TASK-75145). Docs only: no code, no card filed, nothing posted. Order of priority (owner, 2026-12-19): the best direction for d.idle's bot first, the best for the d2d project second; upstream fit is a goal, never a gate; the maintainer's 3.3 is one option. Builds on [devctl-exit-plan-2026-12-19.md](devctl-exit-plan-2026-12-19.md) (the verb families, numbered as its section 2) and [sr-p5-t6-stretch.md](../probes/sr-p5-t6-stretch.md) (the two wall-time divergences).

Tags: **V** = read or counted this session (what, said); **S** = from a record or a code read by a helper agent, not run; **U** = estimate or not checked. Counts of verbs come from `data/d2dverbs/verbs.json` (V, 131 verbs, 105 shipped; "caller files" there is the number of Go files outside `internal/d2dctl` that send the verb, summed over the verbs of a family, so it measures reach, not call sites).

Upstream read (GET only): `psi29a/d2decomped` main at `8df787b31` (2026-12-19): `docs/design/modding.md` (last changed `dacaffadb`, 2026-12-05) sections Goals, 1.4, 1.5, 2.3, 3.3, devctl, Scenario runner, open questions; `docs/design/determinism.md` (last changed `3a1657ac4`, 2026-12-09) in full; `multiplayer.md` by grep. Fork code was not read (no fork checkout on this box); fork facts are S from the sr-* records.

## 0. In short

1. **The bot needs five things from whatever drives the game: reads, input, stepping, hash and events, session control.** Today all five go over one unix-socket line protocol (devctl plus the fork's verbs). Reads and input are 104 of the 131 verbs; stepping is two verbs used from almost everywhere.
2. **The T6 bugs are not a transport problem.** Both stretched-T6 divergences come from the game consuming input, or the bot reading, at a point fixed by wall time instead of by a tick. Any of the three shapes below can carry that bug; only a tick-synchronous contract removes it by construction.
3. **Recommendation: shape B (a tick-synchronous policy contract) on our side, carried over today's socket (shape A, cleaned up) as its first transport.** The bot keeps every read it has. The main decision loop is already one goroutine that does the stepping (S, section 3.2), so the cost is the off-loop actors plus a guard, not a rewrite: about 25 to 40 hours (U), sized first by a 4-hour spike.
4. **Shape C (a client on the game connection, his 3.3) is not a first step for us**: it cannot step, so it gives up measured determinism, it drops most of what the bot reads, and the host it needs does not exist. It stays the long-term home for a real-time product client and is the shape upstream wants for bots.
5. **What could go upstream**: input applied at a defined tick (a 1.5 item the runner needs for its own UI tests), the runner's `Driver` contract with a remote implementation in mind, and the bug report behind T6 divergence 1. Each needs the owner's go.

## 1. The five needs of an outside driver

| Need | What the bot does today | Verbs (families of the exit plan) | Count (verbs.json) |
|---|---|---|---|
| **Reads** | One snapshot is one batched write of 8 verbs (`state`, `debug players`, `dump player,stats,skills,ui,merc,time`, `dump items`, `monsters`, `npcs`, `ground`, `debug portals`; plus `debug states` for buffs), answered within one d2d frame (V `internal/d2dsrc/source.go:212-216`). Navigation adds level reads (`debug levelmap`, `presets`, `warps`, `warptriggers`, `doors`, `objects`, `grid`, `blocked`); fights add `debug missiles`, `debug combatlog`, `minions`, `skillstate`. | 5 state reads, 6 debug reads, 7 combat journal, 12 frame feed, 18 cube | 16 + 21 + 3 + 3 + 1 = **44 verbs**, all shipped; 1,100 + 703 + 12 + 3 + 0 caller files |
| **Input** | Two levels. Raw: `click`, `rclick`, `move`, `key`, `text`, `wheel` for menus, panels, character screens and fallbacks. Semantic: `cmd move/skill/interact/...`, `buy`, `sell`, `waypoint`, `portal`, item, gold, quest and merc verbs that build the engine's `Command` directly. Vault, paid gold and direct equip are fork verbs. | 8 raw, 9 command, 10 item/quest, 13 to 15 vault | 6 + 20 + 19 + 7 + 5 + 3 = **60 verbs** (59 shipped); 427 + 36 + 42 + 28 + 25 + 2 caller files |
| **Stepping** | Lab only. `Pacer.Sleep(d)` sends `step k` (k up to 50) and maps the reply's `game_ms` to virtual time; `Watch` and `AfterGame` callbacks run on the stepping goroutine after the chunk that crossed them (V `internal/d2dinput/pacer.go:88-135`). `env.Clock` is the seam (about 444 uses, S). The product does not step: it runs real time and uses `lockstep on/off` only as Pause (V `internal/apppreset/apppreset.go:10-11`). | 1 lockstep, 2 runtime switch | 2 + 2 = **4 verbs**, none shipped as stepping; 239 + 2 caller files |
| **Hash and events** | The journal records every exchange with its tick and a reply digest and a checkpoint every N ticks over dumps plus the engine `hash` when present (S `internal/d2dctl/journal.go`). `events` (the fork runner's log) has no Go method (V: not in verbs.json). The combat journal (family 7) is the bot's event source for fights. | 4 hash, 7 (as events) | **1 verb** (`hash`, 0 callers outside the journal) + the 3 of family 7 |
| **Session control** | Start flags (`--headless --devctl`, `--item-verbs --vault-verbs --vault-pay --read-combat`, `--overlay-dir`, `--ladder-runewords`, `--seed`, `--toggle`; lab adds `--lockstep --lab-verbs --no-save`), process start, stop and re-entry in `internal/d2denv/proc.go`, character select and create through raw input, `save` and `quit`; lab setup through `debug` setters. | 19 save/quit, 11 setup (lab), 8 for screens | 2 verbs (34 caller files) + **20 setup verbs** (376 caller files, never shipped) |

Total: 44 + 60 + 4 + 1 + 2 + 20 = 131 (V, sums of verbs.json families).

What the bot reads that a player does not see (relevant to shape C): the whole current level's monsters with exact life (`monsters`, `HP` is a pair, V `internal/d2dctl/parse.go:228-242`), the level layout and every preset, warp and door of a level before it is seen (family 6), every missile, server-side combat notes (family 7) and `debug states`. A game.exe client gets units near it, life as a fraction and the map seed (S `multiplayer.md`: the client builds the same rooms from the seed).

## 2. Three shapes

### A. Socket adapter in front of the runner (devctl, cleaned up)

The bot stays master: it reads at any time, sends input at any time and asks for `step k`. Clean-up means: the grammar pinned by golden files (dxwirepin1 to 4, started), `caps` as a version, a `tick=` on every reply, and input that the engine applies at a defined tick (the fix of T6 divergence 1).

- Cost to us: lowest. It is what runs; the pins and the tick rule are about 10 to 15 hours on our side (S, exit plan section 5) plus the fork's input change (U, a few hours).
- Determinism: possible, not guaranteed. The protocol lets any goroutine read or step between ticks, so a T6-class bug (a read whose tick depends on wall time) stays one careless `go` away. The guard has to be ours (section 3).
- What the bot loses: nothing.
- What upstream could use: little. He wrote "no socket" for the runner and "not an API" for devctl; the adapter is fork-only for good. The defined-tick input rule is the one part he needs too.

### B. Tick-synchronous policy contract (transport pluggable)

The engine owns the tick. Once per decision tick it hands the bot an observation and receives orders; between those two points the engine does not move and the bot may issue more reads (a query phase), so the bot loses no read. The fork already has this shape inside the process: `Driver` with `orders(tick, read access)`, the tick, then `observe(tick, events, checkpoint)`; `ScriptDriver` and `PolicyDriver` implement it (S sr-p4-driver). Shape B is that contract with the bot as a remote implementation.

- Transport: today's socket works unchanged if the bot calls `step 1` (or `step k` for a declared wait) and then acts; the exit plan's section 3.4 shows the wire can stay `step k`. A framed pipe or a later connection can replace it without touching the bot's decision code. dxstepper (`Stepper` interface under `Pacer`) is its first step.
- Cost to us: the bot's acting code must run only inside the call. The main loop already does (section 3.2); the work is the off-loop actors and a guard. Sized in section 3: 25 to 40 hours (U).
- Determinism: by construction for anything the bot does through the contract. Same seed, same bot build, same observations, same orders, whatever the wall clock or the core count. That is the property all T6 bugs broke.
- Real-time play: the same contract runs in the product if the session calls the bot every tick with a deadline (a missed deadline sends no orders, the game goes on). One bot code path for the product and the lab is the main gain for d.idle (S: inferred, no prototype).
- What the bot loses: nothing on reads; free-running background goroutines that act on the game (they become requests to the loop).
- What upstream could use: the contract is his runner's own (`orders`/`observe`, events and hash at fixed ticks, 1.4 and 1.5). A policy written against it is a scenario in his words. The socket stays a fork adapter; the contract does not need it.

### C. Client on the game connection (his 3.3)

The bot speaks game.exe's protocol to a d2d host: `Command`s (C to S packets) in, View and `Event`s out.

- Cost to us: largest and not startable. It needs a d2d host that speaks game.exe's protocol (his multiplayer order, not reached), a packet codec on our side, and every read rebuilt from packets and the map seed. Setup, vault and the fork's paid verbs have no place on it (they stay fork verbs over a second channel). U: hundreds of hours; not estimated further.
- Determinism: none for measured runs. A host ticks on its wall clock (40 ms, catching up at most one frame, V `determinism.md`) and a client cannot hold the tick, so T6-class bugs become normal behaviour. Replays and the pair compare would need a host-side stepping hook, which is shape B again.
- What the bot loses: the reads of section 1 that a player does not see (whole-level monsters, exact life, level layout ahead, combat notes, server states). Some come back from the seed (rooms), some never (exact life, unseen monsters). Our nav and combat would need rework (U, not sized).
- What upstream could use: everything; it is his stated home for "tools and bots", and accessibility clients would share it.

### Side by side

| | A socket adapter | B tick contract | C game connection |
|---|---|---|---|
| Our cost now | ~10-15 h (S) | ~25-40 h (U) + spike 4 h | not startable; hundreds (U) |
| Measured determinism | by discipline | by construction | none |
| Product (real time) | as today | same contract with a deadline | native |
| Reads kept | all | all | player view only |
| Upstream use | the tick-input rule only | his runner's contract | his 3.3 |
| Depends on him | no | no | yes (host, codec) |

## 3. Recommendation for our first step

### 3.1 What to do

Adopt B as the bot's contract and keep A as its transport. In order:

1. **Spike (4 h, below).** Measure who touches the game off the stepping goroutine.
2. **dxstepper** (exists as a card): `Pacer` and `LateClock` over a `Stepper`; it is the seam that later carries a different transport.
3. **Owner guard**: under lockstep, `d2dctl.Client` and `Pacer.Sleep` record the goroutine that owns the tick; any exchange from another goroutine is logged with its stack (log-only first, then refused in lab builds).
4. **Move off-loop actors onto the loop** (3.2): they post a request; the loop runs it inside its own step.
5. **Defined-tick input**: bot side, `step 1` after `key`/`click`/`move` before a dependent read (cheap, ours); fork side, the engine applies queued input at the next step and answers after it (S that this is where the bug sits; the fork's key path was not read, U).
6. **lockstepclocks2** (Fable review F4, proposed): the three wall reads in tooltip age, link guard and link wait.

The goal of the batch is the stretched T6 green with `D2DCTL_DELAY_MS=8` and with one core, i.e. both divergences of sr-p5-t6-stretch gone.

### 3.2 Size of "tick-synchronous" (U, with what was read)

Read for this estimate (a helper agent, Sonnet, read-only, S): every `go` statement in `cmd/d2bot` and `internal/` minus packages that never touch the game; per-package counts of raw `time.` calls; `internal/bot/loop.go`, `internal/d2dinput/pacer.go`, `internal/d2denv`, `internal/d2dsrc`, `cmd/d2bot/d2dwire.go`, `d2dbackend.go`. Pacer and the read batch: V, read by me.

Findings (S unless tagged):
- **One decision loop already.** `Runner.Run` (`internal/bot/loop.go:22`, started at `cmd/d2bot/d2dbackend.go:619`) polls, decides and acts; its waits are `Clock.Sleep`, which under lockstep is `Pacer.Sleep`. So the loop is the stepping goroutine. The per-action guard runs as a `Pacer.Watch` callback under lockstep (loop.go:1173-1190); auto-allocation also uses `Pacer.Watch` (`autoallocwire.go:273`).
- **Off-loop actors that reach the game: 5 to 7.** Quest hand-in, auto hand-in and item choice (`internal/questboard/desk.go:1200`, `auto.go:511`, `choice.go:397`; drive input, wall-time `context.WithTimeout`); the inventory desk's capability read (`internal/invdesk/instant.go:287`); the cheat gate (`internal/cheat/gate.go:47`, setup only); the feat watcher (`watchFeats`, 30 s wall ticker, reads U); the pact controller (2 s wall ticker, may decide away actions, U).
- **No ownership rule.** `Pacer.Sleep` steps the game from whichever goroutine calls it, and the client has one mutex (`client.go:87`), so two goroutines that both "sleep" both advance the game in an order set by the scheduler. This is the likeliest family for divergence 2 (the pinned-core run), U until the spike.
- **Wall reads.** Raw `time.` calls: `cmd/d2bot` 69, `internal/d2denv` 24, `internal/d2dctl` 24, `internal/d2dinput` 9, `internal/bot` 6, `internal/input` 5, nav, combat, town 0 (S, grep `\btime\.(Sleep|After|NewTicker|NewTimer|Since|Now|Tick|AfterFunc)\(` per directory, non-test, comments dropped). Most of `cmd/d2bot`'s are loggers, the save guard and wiring that do not act; which act is what the spike measures. `env.Clock` already carries about 444 uses.

Estimate (U): guard and its tests 3 h; questboard and choice on the loop 8 to 14 h (the largest, it has its own timeouts and API callers); invdesk read and the feat and pact paths 4 to 8 h; lockstepclocks2 4 h; bot-side defined-tick input 3 h; stretched-T6 reruns and records 4 to 6 h. **About 25 to 40 hours**, plus the fork's input change if the bot-side `step 1` is not enough. Replacing the loop's `step()` by an explicit `Decide(obs) -> orders` call is not needed for determinism and is not in this number; it is the step that makes the transport swappable in practice (another 10 to 20 h, U, later).

### 3.3 Spike proposal (4 h)

Add, behind an env switch and log-only, an owner check on `d2dctl.Client.Do` and `Pacer.Sleep`: the first goroutine to step owns the tick; any exchange from another goroutine logs the verb, the tick and a short stack once per call site. Run the plain T6 pair and the one-core variant of sr-p5-t6-stretch (seed 23, 60,000 ticks, autoloot on). Output: a table of call sites off the owner, with counts, and whether the one at record 169580 (`debug itemat` after `key i`) is among them. That table replaces the U in section 3.2 and fixes the card sizes. No behaviour change, revert is deleting the switch.

## 4. Could go upstream

Each needs the owner's go; none is a decomp claim, so the decomp lane's standing go does not cover them.

1. **Input applied at a defined tick.** His runner has "key, click and pad input for input and UI tests" and 1.5 wants "same commands ... same event log and state hash at fixed ticks". If a `key` is consumed on the game thread's wall time (T6 divergence 1, S), that breaks his own UI-test determinism too. A small fix with a tick-order test is in his shape. First check whether stock `key` (his verb) does this on his main (U).
2. **The `Driver` contract as the runner's public face.** `orders(tick, read)` / `observe(tick, events, checkpoint)` is his scenario runner in C++; designing it so a remote policy can implement it (plain values and ids, as 2.3 asks) helps both sides. The socket adapter stays in the fork.
3. **Level builds waited for in id order** (exit plan D3 b) and the three-level ordering check (Fable review F3): 1.5 items.
4. **One 1.4 event kind with a tick-order test** (exit plan D3 c); the bot reads events through the contract instead of `debug combatlog` later.

Not for upstream: the socket grammar (he calls devctl "not an API"), vault and paid verbs ("their fork"), setup verbs after the start.

## 5. Proposed card texts (not filed)

- **drvspike** (bot lane, 4 h): "Owner check on the tick: log-only env switch in `internal/d2dctl` and `internal/d2dinput` that logs exchanges from a goroutine other than the stepping one, with verb, tick and stack; run plain and one-core T6 stretch pairs; record the table in `docs/probes/drvspike.md`. Acceptance: table of off-owner call sites with counts; says whether record 169580 is one of them. Owns `internal/d2dctl/client.go`, `internal/d2dinput/pacer.go`, their tests, the probe doc."
- **ticksync1** (bot lane, after drvspike): "Move the off-loop game actors (quest hand-in, auto hand-in, item choice, invdesk capability read, and any found by drvspike) onto the decision loop as requests; turn the owner check into a refusal under lockstep. Acceptance: drvspike's table empty on both pairs; stretched T6 with `D2DCTL_DELAY_MS=8` identical to a plain run; tests for two builds where a policy is touched. Owns per drvspike's table."
- **tickinput** (bot lane; a fork twin if needed): "`key`, `click` and `move` followed by a read that depends on them take effect at a defined tick: the bot steps one tick before the dependent read under lockstep; if that does not close sr-p5-t6-stretch divergence 1, a fork card makes the engine apply queued input before it answers. Acceptance: delayed and plain pairs agree on `inventory=` after `key i`."
- **drvcontract** (api lane, docs, later): "Write the tick contract (observation, query phase, orders, events, hash, deadline for real time) as a contract file next to the backend contract, with the socket mapping (`step k`) as its first transport. No code."

## 6. Not settled (U)

- Whether stock `key` on his main is applied on wall time (point 4.1); the fork's key path was not read.
- The real cost of the questboard move; the counts of acting wall timers in `cmd/d2bot` (the spike).
- Whether a per-tick deadline in real time keeps the product's reaction speed (no prototype).
- Shape C's cost and which reads come back from the map seed.

## 7. Files read and commands run

Read: this card; `docs/research/devctl-exit-plan-2026-12-19.md` (full); `docs/probes/dx-toolsweep.md` (head and outline); `docs/probes/sr-p5-t6-stretch.md` (full); `docs/probes/fable-review-scenariorunner-2026-12-19.md` (`git show agent/fbsr:`, full); `docs/research/pg-runner-classification-2026-12-19.md` (`git show agent/pgclass:`, sections 0, 1, 6, 7; the brief's `docs/probes/` path does not exist on that branch); `docs/probes/sr-p4-driver.md` (grep); `data/d2dverbs/verbs.json` (summed by a short Python read); `internal/d2dctl/testdata/wire/lockstep.txt`; `internal/d2dinput/pacer.go` (lines 1 to 140); `internal/d2dsrc/source.go` (Read); `internal/d2dctl/parse.go` (Monster); `internal/apppreset/apppreset.go` (head); `internal/d2denv/env.go` (method list); upstream `modding.md`, `determinism.md`, `multiplayer.md` (grep) by `gh api` GET. A Sonnet helper did the goroutine and wall-call inventory of section 3.2 read-only.
