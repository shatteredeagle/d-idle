# Prebrief for grill 0007: the unlock ladder and metaprogression (what the player earns, and how the idle cap grows)

status: ready (not yet grilled). Written 2026-12-27 for the interviewee (the owner) and the grilling model. How the session runs: [../../process/grill-workflow.md](../../process/grill-workflow.md). Topic chosen by the owner on 2026-12-27 after the product-focus audit: grill 0006 settled the agency contract and parked the ladder; the ladder now blocks the player-facing cards.

## 1. The decision in one sentence

What the player earns over time and by what: which feats or currency open which automation, sense or order, in what order and at what pace, and how the idle cap (30 minutes at the start, owner 2026-12-27) grows through metaprogression.

This is ONE decision (the progression contract). The unlock rungs of the four shipped automations, the cap steps and the pace are the output.

## 2. Sources to read first

- [ADR 0036](../../adr/0036-idle-vs-play-balance.md) and [grill 0006 outcome](../0006-idle-vs-play-balance/outcome.md): the contract sentence "The hero fights and survives on its own; the choices are yours until you earn the automation that makes them", rounds 8 to 16 (unlock scope, cap rule, Earned versus Order).
- [docs/decisions.md](../../decisions.md) lines of 2026-12-14 (ADR 0040: quest auto-start at the Andariel kill, accepted 2026-12-27), 2026-12-27 (idle cap starts at 30 minutes; earned-unlock rule, respec excepted).
- [docs/automation-unlocks.md](../../automation-unlocks.md) and `data/unlocks/automations.json` (the four earned automations), [docs/unlock-ladder.md](../../unlock-ladder.md) and `data/unlocks/ladder.json` (the sense, UI and pact rows and their triggers), [docs/playcap.md](../../playcap.md) and `data/playcap/playcap.json`.
- The audit and ready-queue draft of 2026-12-27 (coordinator handoff; cards uiplaycap, nextunlockchip, playcapunlock).

## 3. What exists today (V = read in a file on main)

| piece | state | where |
|---|---|---|
| Earned automations (4) | Auto-equip: Baal on Nightmare. Quest auto-start: Baal on Normal in the data (ADR 0040 says Andariel on Normal, data change pending). Vault tidy: Baal on Normal, a marked PLACEHOLDER. Mercenary care: Andariel on Normal. | automations.json (V) |
| Scopes | Hero unlock, or account unlock when the same feat is counted on 3 heroes (hardcore hero counts 2). Per-hero switch once unlocked, default On. | automation-unlocks.md (V) |
| Ladder rows (ui, senses, pacts) | about 20 rows opened by first kill, level, quest stage, kills of a kind, first waypoint, near-death survived, boss kill, or bought with tally (loot 40, danger 80, alerts 60). | unlock-ladder.md (V) |
| Idle cap | 30 minutes decided; the shipped data still says 60; no unlock raises it; the UI is being built. | playcap.md (V), decisions.md |
| Presentation | the app has an Unlocks panel with a "Next unlock: X, have n of m" line (V per the audit); whether locked rungs show ahead of time is not settled. | audit (S) |

Two systems exist side by side: the automations table (boss-kill feats, hero and account tiers) and the ladder table (reveals, senses, tally). Nothing links either one to the cap.

## 4. Questions for the owner (one at a time)

1. **Two currencies or one?** Today feats open automations and tally buys senses. Keep both, or make feats the only road, or tally the only road?
2. **How does the cap grow?** Options to react to: a fixed step per named feat (for example per act boss), steps bought with tally, a slow time-based growth, or account-wide steps. How many minutes per step, and what is the ceiling (the 8 to 12 hour overnight idea of ADR 0041 is closed; is an overnight cap ever the goal)?
3. **What is the order of the first hour of play?** Name the first three things a new hero can unlock and when each should arrive in real time. The pace target: first unlock after how many minutes, the whole ladder after how many hours.
4. **The four automation rungs.** Confirm or change each: Auto-equip (Baal on Nightmare), Quest auto-start (Andariel on Normal, accepted), Vault tidy (placeholder, what should it be), Mercenary care (Andariel on Normal). Where do the deferred earned features go: difficulty step, runewords, imbue, gamble, cube, merc swap, the route picker and rotations?
5. **Hero or account.** Which unlocks are per hero, which per account (the 3-hero feat today)? Does a hardcore hero count double (today weight 2)? What survives a retire or a death?
6. **Visibility.** Locked rungs shown in advance (tech tree), shown as teasers, or hidden until earned (reveal)? The "next unlock" chip depends on it.
7. **The first tester evening.** Which unlocks must a tester be able to reach in one evening, and which are shown only as goals?
8. **What the ladder must never do.** Gate survival, or the core fight, behind an unlock? Hide gold or loot? Write the red lines.

## 5. Proposed output

An ADR (unlock ladder and metaprogression) amending ADR 0036 item 5 and 6, a rung table for `data/unlocks/automations.json` and `ladder.json`, the cap step table for `data/playcap/playcap.json`, and at most 8 cards (data cards first, then the UI cards that read them).

## 6. Parked

Hardcore as its own mode, a prestige reset, paid or tester-only unlocks, and anything beyond Act 5 content stay out of this session unless the owner raises them.
