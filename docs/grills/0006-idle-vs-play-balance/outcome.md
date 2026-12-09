# Grill 0006 outcome: idle versus play balance

Session 2026-12-09, the owner as interviewee, grill agent. Result: [ADR 0036](../../adr/0036-idle-vs-play-balance.md) (proposed; the owner flips it to accepted). The owner asked to step through the questions one at a time instead of numbered rounds.

## Rounds (question, owner's answer)

1. Status of "every default ON" (2026-12-09): reframed by the owner: list every automation and classify it Always, Earned (off in player runs, on in lab runs) or Order.
2. Gear: all gear choices are the player's in player runs, empty slots included; auto-equip by the gear score is a later unlock; lab and Earned runs have it on, standing in for the player. Shop buys and merc gear the same.
3. Unlock trigger: one named unlock row; the rung is left to the unlock-ladder decision (progression path not pinned).
4. Lab runs: all lab runs use the stand-in (a long run needs automation in the player's seat). Known non-blocking gap: the shipped config is not long-soaked; human playtests close it.
5. Gear score: the agent pointed out it is a heuristic (no runewords, +skill items, breakpoints); the owner: that makes it a median player, the right tuning target.
6. Points: Always, with Auto-spend default On and the player able to break out (switch, at creation or later).
7. Free Rogue: Always. Paid hire: Order.
8. Quests: each quest waits for a Start tap; auto-start is an unlock. Friction first, resolved by later unlocks, like gear.
9. Unlock scope: two tiers, hero unlock (a feat, example Baal on Nightmare) and account unlock (the feat on N heroes, example 3). Owner favours Baal on Nightmare for auto-equip (gear turns from fun to chore as Hell begins; agent: about clvl 60 to 70 then, U).
10. Account unlocks apply to all heroes, whenever created.
11. Hero with no quest started: grinds, but under a play-time cap (1 h, raised by unlocks or currency) that forces check-ins. The owner's retort accepted: it still fits ADR 0018 item 5 and ADR 0034 item 2 (refines, not amends).
12. Cap rule: one clock from the last player action; everything pauses at the cap, running quests included (a boss loop ends in a check-in); quest stored; park in town with a notification; lab stand-ins never park; auto-start does not reset the clock.
13. Zones follow the started quest; "grind zone X" is an Order (amends ADR 0018 item 3).
14. Farm routes: the player assigns (Order); any reachable place; list shows what, never why; goal picker and rotations are Earned (the "aha" reveal).
15. Loot: the hero's upkeep pickup Always; vault actions Orders; finer filters, auto-sort, auto-sell, auto-cube, auto-gamble Earned. Owner added: a drop may be both vaulted and sold by the hero, the player never knows; the hero sells only when poor and is otherwise funded by stash gold; double gold accepted (option a).
16. Earned automation becomes a per-hero setting in the options, default On.
17. "No advertised feature ships off" withdrawn for automation: manual start is normal for automation games (Factorio, Satisfactory).
18. Contract sentence accepted: "The hero fights and survives on its own; the choices are yours until you earn the automation that makes them."

Prebrief author's recommendation (read after the answers): R2 with R3 switches (everything on, earn only power). The owner chose the opposite; the plateau evidence is answered by the cap and the stand-in rule.

## Parked
- Unlock ladder: feats, counts, prices, visibility of locked automations (tech tree versus hidden reveal).
- 0.1.6 release timing against ADR 0036 (coordinator).
- Farm route content; notification cadence beyond the park notification; a pace promise.
- Hardcore heroes counting toward account unlocks.
- Questions system, Marks sink and altar (unchanged parks).

## Gates
- U: the hero leaves player-equipped gear alone with auto-equip on (check before auto-equip ships).
- U in repo: "the hero is funded by the stash gold unless poor" (owner statement; write it down in the docs card).
- U: which drops the Vault preset records versus what the hero picks up for its purse (now both may happen; document it).

## Proposed cards (at most 3)
1. **appdefaults**: drop `resource.gearDecisions`, `leveler.gearScore`, `quests.autoAll` from `DIdleTuning`; add an `unlock` state to `release/features.json`; keep the lab stand-in under `D2BOT_RUN`; check the player-equipped-gear gate. Goal: ADR 0036 items 2, 7, 9.
2. **playcap**: quest Start tap as the default, the play-time cap clock (last player action), pause and store at the cap, park in town with the notification, stand-in never parks; two-scope unlock rows and the per-hero switch in the options. Goal: items 5, 6.
3. **agencydocs**: rewrite docs/standalone-quickstart.md, the 0.1.6 release notes, docs/vault.md (one-place rule reversed), the purse versus stash funding rule, docs/questboard.md; the "Current truth" bullet of docs/decisions.md. Goal: Consequences.

## Proposed glossary terms
Added: **Earned automation** (with hero unlock, account unlock, player stand-in in its text). Proposed, not added (one entry per grill): **Player stand-in**, **Hero unlock / Account unlock**, **Play-time cap**, **Park (play-time cap)**.

## For the coordinator
- Owner standing rule stated in this session: "challenge me when you disagree". Please save it to the owner's notes; the grill agent writes no memory.
