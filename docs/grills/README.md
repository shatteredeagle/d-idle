# Grills

Decision interviews run in a dedicated session ([workflow](../process/grill-workflow.md)). One folder per topic: `NNNN-slug/prebrief.md`. Topic is archived when its ADR is accepted and its cards are merged.

| # | topic | status | why it is next |
|---|---|---|---|
| 0001 | [d2d primary backend](0001-d2d-primary-backend/prebrief.md) | prebrief ready | everything else (container, soak plan) depends on it |
| 0002 | GPL / licence plan for the private d2d fork (stub) | resolved by ADR 0010 | decisions.md: nobody is named to review; blocks any image leaving the NAS or any upstream PR; see [gpl.md](../d2d-container/gpl.md), [ADR 0003](../adr/0003-d2d-fork-private-gpl.md) |
| 0003 | [Merc strategy and Act 2 entry](0003-merc-and-act2/prebrief.md) | prebrief ready; SME-grill done ([digest](0003-merc-and-act2/sme-grill.md)), claims UNVERIFIED ([claims-to-verify](0003-merc-and-act2/claims-to-verify.md)) | the Monastery route and Andariel stay blocked without a merc or clvl 20; [ADR 0006](../adr/0006-free-rogue-merc.md), [merc.md](../merc.md), [act2.md](../act2.md) |
| 0004 | Container / NAS plan (stub) | to write | follows 0001 and 0002: ports, viewer, one image or fleet; [d2d-container](../d2d-container/README.md), [ADR 0001](../adr/0001-container-end-goal-native-dev.md) |
| 0005 | [Automation ladder](0005-automation-ladder/prebrief.md) | resolved: [ADR 0016](../adr/0016-automation-ladder.md) accepted 2026-11-05, [outcome](0005-automation-ladder/outcome.md) | turned the 2026-11-05 product direction into ADR 0016 and at most 3 cards; [research draft](../research/automation-ladder.md), [ADR 0015](../adr/0015-goals-acceptance-on-game-exe.md) |
| 0006 | [Idle versus play balance](0006-idle-vs-play-balance/prebrief.md) | prebrief ready (user chose the topic 2026-12-09) | how much of d.idle is automatic versus the player's call, and the 1.0 agency promise; the 2026-12-09 "every default ON" ruling meets the earned-automation principle; [ADR 0016](../adr/0016-automation-ladder.md), [ADR 0034](../adr/0034-no-live-questions.md), [0.1.6 notes](../releases/0.1.6.md) |
| 0007 | [Unlock ladder and metaprogression](0007-unlock-ladder/prebrief.md) | prebrief ready (owner chose the topic 2026-12-27) | what the player earns and by what, and how the idle cap grows; blocks the cap-raising, next-unlock and route-picker cards |
