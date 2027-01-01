# Variable control: the checklist for tests, probes and gates

> status: current (card testrules, owner decisions 2026-12-04 on [the testing methodology review](../research/testing-methodology-review-2026-12-04.md), sections C, E and F). Binding for every card of kind `probe`, `drill`, `model-check`, `d2d-measure` or with the `gate` label. Labels and claim wording stay in [labels-and-claims](labels-and-claims.md); the statistics are in section E of the review.

A run's label says what was written to the hero; it says nothing about whether the run measured the thing the claim is about. This page lists what else must be held equal and written down.

## 1. The checklist (the card key `controls:`)
A measuring card is not started until each line has a value or `free: <reason>`. Fill `controls:` on the card (`new_task.py` writes `controls: TODO`; `tools/backlog/check.py` reports a finding for a card of those kinds in Verify or Done with it empty; cards created before 2026-12-05 are grandfathered).

1. **Claim**: the one sentence the result may support, and the label it needs.
2. **Measured event**: what must happen for the run to count (boss run ends, quest word changes). A run without it is VOID, not a fail.
3. **Hero entry state**: class, build table (name and sha), clvl, stats, gold, merc, quests done, waypoints; source (fresh, clone sha, setup).
4. **Gear and supply**: tier and kit sha; nothing the gate reads comes from drops, shop stock, quest rewards or the bot equipping.
5. **Seeds**: which, from which range, state fresh; independent n per arm (replays of one seed count once).
6. **Code and engine**: bot commit on main and `bot_sha256`, d2d build and sha, game data version; equal across arms except the named factor.
7. **Clock and host**: budget in virtual minutes, wall cap as VOID only, parallelism, load limit, speed-up ratio recorded.
8. **Judge**: runner verdict from a committed row; stop condition built into the row; no hand stop.
9. **Can fail**: the assert was seen RED once (must-fail arm or a known-bad commit).
10. **Decision rule written before the run**: pass threshold, what a fail changes, what happens to the seeds afterwards.

## 2. Claims rules (owner decisions 2026-12-04)
1. **First-release pass rule** (Andariel): 8 kills of 10 fresh seeds per class, one attempt per class per pin per set of fresh seeds, judged by the runner. A fail spends that set; a new pin gets a fresh set; the record lists every set drawn for the claim. Earned evidence on an older pin stays valid for the release gate unless there are signs the later changes may affect it (a merge since the pin touched that class's behaviour paths or moved its effective config, or a lab regression signal), judged by a per-class impact note (`docs/probes/g1-impact-<class>-<date>.md`, written by the lead of the owning lane and confirmed by lane-lab; owner, 2026-12-27); a config-hash change alone no longer invalidates it (owner 2026-12-27; docs/decisions.md 2026-12-20 line, amended 2026-12-27). The older 2-of-3 result is a smoke bar and never supports the word "solid" (data: `release_rule` in `data/seeds/heldout.json`).
2. **Arena evidence**: an arena result may set a readiness level only when the arena hero is faithful (kit, stats and skills as in the staged runs) and n is at least 8 per cell, judged by the runner; otherwise it is direction only (which of two arms is better). The gate rows Paladin 15/14 (+retreat) and Sorceress 18 in `actgates.json` are PROVISIONAL until re-derived; that evidence and [boss-arena](boss-arena.md) belong to the card arenagates.
3. **kit-solid** certifies a hero at the gate's own level, with the tier for that level, a capped purse, the gate's potions and the merc as the gate says. kit-solid speaks only for the smoke bar and arena readiness, through the certification rule; never for G1 or the release check. G1 counts Earned only (docs/decisions.md section 2027-01-01, question 8); kit-solid speaks for the smoke bar and arena readiness only.
4. **Certification** is a runner verdict on a committed `official.*` row at a commit on main, with the stop condition in the row, launched by a mechanical agent that fixes nothing. A hand-judged result is exploratory by definition.
5. **Clock**: budgets are in virtual minutes; wall time is only a VOID cap (a run cut by it is VOID, rerun with the same seed and code). The release claim also needs one real-time (1x) twin run per class on the shipping engine.

Not yet built (runner and code side, another card): `official.*` rows, `budget.stop_on`, the VOID-INFRA status, the seed register and the `d2scenario` preflight. Until they exist, a claim under these rules says which parts were done by hand.
