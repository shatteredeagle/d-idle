# detfloor73: plan for the quiet-box probe of the record-73 divergence

> status: plan, 2026-12-22 (card detfloor73plan). Docs only; nothing was run. Tags: V read = read in a file named here, V run = the output of a command run on a file named here (the old journals, read-only), U = unverified, I = inferred.

## What is known (V)

- Symptom: `pair.sh` on the same binary, seed 101, 12000 ticks, two serial runs (`oo-101-A`, `-B`, shipped default d2d `e882f88b`): FULL compare diverges at journal record 73 (tick 15), the `state` digest `6bbc563226a3` against `993f9dade566`; the same record 73 / tick 15 symptom was seen in the 2026-12-17 detmb run (docs/probes/dx-labcut.md "Known property", docs/probes/detmb-monster-block-r4.md).
- V run (python over both journals, first 7415 records): at tick 15 the records `debug players`, `dump player,...`, `dump items`, `monsters`, `npcs` have EQUAL digests in A and B; only `state` differs. Over the whole pair 5998 of 6010 `state` reads differ (99.8 percent), at every tick from 15 on. Record keys (tick, verb, call site) are equal for the first 7415 records; the first record whose key or digest differs outside `state` is index 7415 (tick 1371: A reads `debug presets`, B `debug missiles` at the same place, the same shape as the level refetch in docs/d2d-determinism.md p4/p5). So the 66781 against 64881 line count comes from a later command-stream fork, not from record 73.
- V read: the bot binary of that pair reports `version a5c3489` in `bot-oo-101-A.log`; commit `a5c3489` (2026-12-17) is an ancestor of `d4f031475f` (2026-12-19, "mask the sfx= token of the state reply in ReplyHash") and `c11b337751` ("mask music_old= too") (`git merge-base --is-ancestor`, V run). `d2bot.det` is dated 2026-12-17 15:32. The pair therefore ran WITHOUT the `sfx=` and `music_old=` masks of docs/probes/sr-state-tokens.md (V read of that doc: in the masked runs only those two tokens differed, `sfx=` on 1932 of 1955 reads, wall-time audio, S `docs/d2d-fork.md` "Audio and music run on real time").
- I (strong): the record-73 difference is the unmasked audio token in `state`, not a world difference. Reason: the world-reading replies at tick 15 are equal, the state digest differs on 99.8 percent of reads, and a masked bot of 2026-12-19 showed all other `state` tokens equal over 73,676 records. NOT shown (U): the journals hold digests only, not the reply text, so the differing field in oo-101 A against B cannot be named from them; `D2DCTL_JOURNAL_RAW=state` was not set.
- So the 2026-12-17 detmb record-73 symptom (bot `a5c3489`, also before the masks) is the same I.

## 1. Decision tree (lane-lab, once, quiet box)

Pre-check: the bot binary must be built from main at or after `c11b337751` (the masks) and from the current journal code (`D2DCTL_JOURNAL_RAW`, `D2DCTL_JOURNAL_CHAIN` exist there, V read `internal/d2dctl/journal.go`). `tools/d2ddet/build.sh X` puts it in the det dir as `d2bot.detX`. Idle + nice at least 25 percent (`the worker-host load check (top -bn2 -d1)`), nothing else on the box.

Run R1 (the cheap one, about 2 minutes wall each), shipped default binary, same as before except the bot and raw state:

    D2DCTL_JOURNAL_RAW=state D2DCTL_JOURNAL_EVERY=50 D2D_AGENT=detfloor73 \
      ./pair.sh f1 d2bot.detX 101 100 2m 4

(TICKS=100, RUNFOR 2m, N=4 runs serial, PAR=1; the journals `f1-A..D.jnl` with side files `f1-A..D.jnl.raw`.) Compare: `./pair.sh --compare f1-A.jnl f1-B.jnl f1-C.jnl f1-D.jnl` and `FULL=1` for `d2ddet compare` (no `-ignore`).

| Outcome of R1 (4 runs) | Meaning | Next |
|---|---|---|
| L1: all 4 journals identical, no record differs | the old divergence was the unmasked `sfx=` / `music_old=` tokens (the mask works); box load was not the cause | run R2 (below) to see whether the 12000-tick stretch also holds; if R2 diverges later it is the known level-refetch fork at tick about 1371, a separate card (bot, `d2dworld.update`), not detfloor73 |
| L2: records differ only in `state`, and the `.raw` token diff names `sfx=` / `music_old=` or `cam=`/`clock=` | mask incomplete for this binary (the masked key list is a bot constant) | card to lane-bot: add the named token to `ReplyHash` (one line, test in `internal/d2dctl`) |
| L3: `state` differs and the raw diff names another token (for example `walking=`, a position, `save=`) | a real engine difference at tick 15 | read the token in the fork (`apps/d2d/devctl` state verb), then R3 (below); card to the fork lane with the token and both raw blocks |
| L4: a record other than `state` differs before tick 100 (a `dump`, `monsters`, `npcs` or a command) | start-up is not deterministic: wall-clock or bot start-up | R4 (below) |
| L5: A and B equal but C or D differ | load or scheduling dependent; do not conclude from the pair | repeat R1 with `PIN_RUN=C,D PIN_CPU=3` once (pins those runs to one core), compare equal/diff pattern: differs only when pinned means scheduler, not the binary |

R2 (only after L1): `./pair.sh f2 d2bot.detX 101 12000 12m 2` (the failing shape; two runs). Equal for all records means the floor is closed and detmb/detdc may use pair.sh gates again. Different later: read `d2ddet compare` output, expect the tick 1371 fork; card to lane-bot.

R3 (after L3): same command with `D2DCTL_JOURNAL_RAW=state,dump` and `D2DCTL_JOURNAL_EVERY=5`, TICKS=30, N=2, so the first differing tick is bracketed to 5.

R4 (after L4): isolate by variable, each TICKS=100, N=2, one change at a time, in this order, stop at the first that flips the result: (a) `DELAY_RUN=B DELAY_MS=8` (a sleep per exchange in run B: if A and B then differ at tick 15 while the L4 pair did not, the start-up reads a wall-time thing the bot controls); (b) the shipped line against the candidate line, same bot (`D2D_BIN=<candidate>`; binary vs bot); (c) `--seed 102` (is it only seed 101); (d) `AUTOLOOT=on`. Leaf cards: binary flips it: fork lane (`D2DCTL` side or `step` start-up); bot flips it: lane-bot (`d2denv.WaitInGame` polls, `Source.Read` order); script (`pair.sh`, ports, `D2DSOAK_HOURS`): lane-lab.

Stop rule: one R1, then at most the single follow-up named by the leaf; no more runs without a new card.

## 2. Counters and log lines wanted for that one run

Existing (V read in the docs named):
- `D2DCTL_JOURNAL_RAW=state[,dump]`: writes full reply text to `<journal>.raw` (docs/d2d-determinism.md, docs/probes/sr-state-tokens.md). This is the one that names the differing field at tick 15.
- `D2DCTL_JOURNAL_EVERY=n` (checkpoint spacing), `D2DCTL_JOURNAL_CHAIN=1` (call-site chains per record).
- The `hash` verb (the statehash with nine sections header, rng, players, monsters, missiles, ground, objects, kept, levels, each with its own FNV: docs/probes/sr-p3-hash.md; the checkpoint carries `hash=`). Ask the same run for `hash` at tick 0, 5, 15 by running the R3 journal with `EVERY=5` and read the per-section FNVs from the `.raw` if `hash` is among the raw verbs (`D2DCTL_JOURNAL_RAW=state,hash`; U: whether the raw switch accepts `hash`, not read). The rng section answers "did the RNG diverge" (S: all game RNGs are fixed-seed constants, docs/d2d-fork.md, so a differing rng section means a different draw count).
- `--lockstep` (the clock starts at 0 on the first `step`, docs/d2d-fork.md section 5); the first journal records show `step 10 tick=15` for both runs (V run), so the start tick is equal.
- The bot's own log (`bot-f1-X.log`) starts with `d2bot start ... version`: record it per run.

Would need a fork patch (U, name only, no patch written here): a log line at engine start of the thread and timer starts, and of the first audio-queue event with its wall time (to prove that `sfx=` is the only wall-time source at tick 15); an RNG draw counter per RNG instance in the `hash` reply. Do not build these before R1 says L3 or L4.

Field at tick 15 that differs in oo-101 A against B: by digest only the `state` verb (V run, above); the field itself U until a `.raw` exists; I: `sfx=`.

## 3. What to send back

1. The R1 outcome letter (L1..L5), the four journal sizes and the `pair.sh --compare` text.
2. If any `state` differs: the token-wise diff of the `.raw` blocks at the first differing tick (the key names only, plus the two values for that token).
3. The bot `version` line of each run, the d2d binary name and sha256 prefix, `the worker-host load check (top -bn2 -d1)` idle+nice before and after.
4. For L4 or L5: the first differing record (index, tick, verb, call site) and which R4 step flipped it.
5. Anything that did not run (a slot wait, a bind clash) listed as harness fault, not a result.

## Matrix-cell / doc updates proposed

docs/probes/dx-labcut.md "Known property": add one line "cause I: old bot a5c3489 predates the sfx/music_old mask; see detfloor73-plan.md" once this branch merges (that file is not owned here).

## Shared-file lines for the merger

CHANGELOG: detfloor73plan: decision tree for the record-73 same-binary divergence (cause I: old bot without the state audio mask) and the decomp-queue status banner.
