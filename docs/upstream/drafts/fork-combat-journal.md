# Draft (local, NOT posted): "A read-only combat journal and its read verbs" (fork feature F4, offer)

> status: 2026-11-29 (card upstreamindex, TASK-1243). Draft only: an offer, not a request. Nothing pushed or posted. Beyond game.exe (instrumentation; nothing in the fight reads it). Commits on the private remote, branch `didle/integrate-20261129` (tip `1475e4828`). Tags: V, S, U. Index: [../MAINTAINER-INDEX.md](../MAINTAINER-INDEX.md).

PR title (if wanted): `fight: an optional combat event ring (--read-combat) and debug minions / skillstate / combatlog`

## What it is and why

A ring buffer of combat events (cast with mana paid, hit with damage and target life after, miss, block, refuse with the skill's status, hurt) noted at the points where the fight already decides them. Off unless `--read-combat`. Three read verbs: `debug combatlog` (the ring), `debug minions` (the player's pets and their state), `debug skillstate` (per skill: usable, cooldown, why not).

d.idle uses it to measure fights (casts per kill, refusals, damage taken) without inferring from screen life bars. Others: balance and regression tests (compare a fight's journal before and after a change), a combat log overlay for players, fidelity work (a d2d journal next to an emulator trace).

## Interface

- Flag `--read-combat` (default off; caps lists `read.*` names when on).
- Verbs: `debug combatlog`, `debug minions`, `debug skillstate`.
- Seams: one `journal.note(...)` call each in `Fight::pay`, `Fight::land` (hit / miss / block), `start_swing` (refuse) and `hurt_side`. With the flag off `note` returns at once.

## Tests

`tests/combat_reads_d2d.py` (minions in the field, a spot cast with its base points, the log after fire bolts) (S: in the fork; U whether it ran on `1475e4828`).

## Files touched

`components/game/combat_journal.hpp` (new), `components/game/fight.hpp`, `components/game/fight/strike.cpp`, `components/game/fight/tick.cpp`, `apps/d2d/devctl/debug_combat.cpp` (new), `apps/d2d/main.cpp`, `docs/control_channel.md`. About 400 lines with the test.

## Commits (pushed)

`1976967d3`, `032395073`, `e79588ecf`, `44cd38dff`, `463176240`, `39ef4822e`, `5664e0c4b`, `4051c6844`, `81b191a94`.

## Risk and maintenance

- The only fork feature that edits fight code paths (call sites only, no rule change). `strike.cpp` is the file most often in rebase conflicts (S: the 2026-11-29 merge preview's one combat conflict is this note against an upstream get-hit change).
- Cost when off: a branch per event (U: not measured).

## Completeness

Built, tested by its verb test, used in d.idle lab drills (S). Not compared to game.exe (it is not a game rule).

## Offer, not request

If upstream would rather not have call sites in the fight, the fork keeps it; this is the feature with the highest rebase cost for us, which is the only reason we mention it.
