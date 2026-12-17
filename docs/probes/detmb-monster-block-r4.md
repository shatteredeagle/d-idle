# detmb: determinism of upstream main versus monster-block r4 (2026-12-17)

> status: PARKED 2026-12-17, live-bot gate replaced by the scenario runner (docs/research/scenario-runner-build-plan.md)

Card: TASK-74979 (detmb, partial: true). Upstream-PR contract "Nothing else moved" for monster-block r4 was not shown. Acceptance criteria 1 and 2 are NOT met. Not verified live.

Tags: V = read this session from the named file or counted from the named journal; S = derived from V data, method stated; U = unverified.

## Run record

Lab lane, 2026-12-17, run from the lab checkout on the worker host. Seed 23, 50000 ticks, serial, fresh Sorceress, `tools/d2ddet/pair.sh` with the bot `d2bot.det` built from origin/main a5c348987 (V, from the lab note).

- Base binary: branch `detmb-base` (scenario-runner@0d3e596ed, P0 merge of the lab patch set on upstream d4533c915), sha256 `4b326292f19331bbe5f8...` (V).
- r4 binary: branch `detmb-r4` (0a7407ec7, base plus the 3 r4 commits), sha256 `9493a93dfd3a...` (V).
- Not a valid set: PAR=2 ran both games on the fixed bot address 127.0.0.1:8479, and B died with "address already in use". Moved to `failed-par2` and not used (V).

## Finding 1: same-binary pairs are not equal, so base and r4 were not compared

- Base A against base B (`detmb-base-*.jnl`) and r4 A against r4 B (`detmb-r4-*.jnl`): both DIVERGE at record 73, tick 15, the reply to `state` (checkpoints every 250 ticks) (V, journal diff).
- Rerun of the base pair with `D2DCTL_JOURNAL_EVERY=1` (`detmb-j1-A.jnl` and `detmb-j1-B.jnl`): the first difference is record 75, line 77, tick 15, `state` (A `a5129fe8ddb1`, B `907fd20259e5`) (V).
  - Before it: `click 660 578` at tick 5 has the same reply (`e3b0c44298fc`), `step 10` gives tick=15, and the checkpoint at tick 15 is identical (`8c594977926bee5f`) (V).
  - After it: debug players, dump player, stats, skills, ui, merc, time, dump items, monsters, npcs and ground all have identical hashes (V).
  - So the world is equal at tick 15 and only the `state` text differs (S).
- The differing field is U. The journal keeps hashes only. Source (scenario-runner `apps/d2d/devctl/verbs.hpp`, `state` verb): clock=session.now_ms, cam=player x,y (not a smoothed camera, as `docs/d2d-determinism.md` source 6 says), walking, dir, hotkeys, panels, touch fields (V, source read). Likely clock= or a UI/touch field. To name it, capture two raw `state` replies (U).

## Finding 2: with `-ignore state` the pair is identical until a command divergence

- With `-ignore state` the same-binary pair is identical for 23792 records and 1581 equal checkpoints, up to tick 4411 (V).
- Then a command divergence: A sends `debug players`; B sends `debug missiles`, `debug level` twice and `cmd move 17.9 37.1`. B refetches the level, A does not (V).
- Same shape as p4 and p5 in `docs/d2d-determinism.md` (source 4, neighbour-level install) (S).
- The 4.1 fork fix is in the branch (`gamedata.hpp:52`, `--lockstep` makes `poll_levels` wait). So the wait does not cover this path, or the P0 merge lost part of it (U).

## Conclusion

- The tick-2 guard divergence (`docs/d2d-determinism.md` source 1) is fixed, per the lab note (U here; the same-binary pair shows no tick-2 divergence, V).
- The live-bot detmb gate is parked (coordinator, 2026-12-17).
- "Nothing else moved" for monster-block r4 moves to the scenario runner: scripted, no Go bot (docs/research/scenario-runner-build-plan.md).
- AC 1 (four journals, equal within a binary, verdict lines) and AC 2 (first differing tick between binaries) are NOT met. Base against r4 was never compared.
- Artifacts are left in the lab checkout on the worker host: the journals, the bot logs, `run-detmb.sh` and `run-detmb-j1.sh`.
- Lab cost: about four games of the lab slot pool. The note does not record a `writes after start` count for these runs (U).
