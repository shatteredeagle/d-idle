---
status: accepted
date: 2026-11-28
decision-makers: user
---
# 0031: Synthetic proof replaces "the user has seen it work live"

Source: user policy, 2026-11-28 (card userlook).

## Context

Dark-launch rows and knob descriptions carried conditions such as "owner go", "owner looks" or "live check by the user". They stalled flips although a scenario, script or replay could prove the same thing.

## Decision

1. A condition that needs the user to see or approve something live is dismissed. Synthetic proof is enough: scenarios, scripted API calls, headless-browser clicks with screenshots, replays, differentials.
2. The user reports anything that feels off afterwards; the fix goes through the normal fast lane ([fast-lane](../process/fast-lane.md)).
3. A user look is reserved for what cannot be proven synthetically and confirmed (taste, feel).
4. A genuine product OWNER DECISION is not a look and stays: mode gates (`ladder.enabled`), the player-decides rows (`resource.pointsDecisions`, `resource.gearDecisions`), `items.ladderRunewords`, the Nightmare hop grant. (Since then: ladder runewords decided ON everywhere, ADR 0024 banner; pointsDecisions answered by ADR 0034 item 3 and ADR 0036 item 1; gearDecisions by ADR 0036 and the earned `auto_equip` unlock; the Nightmare hop is the owner's go, docs/diffready.md.) (The Nightmare hop grant is an unlock row of ADR 0046 item 6; UNVERIFIED cross reference.)

## Consequences

The sweep is in `docs/probes/userlook-sweep-2026-11-28.md`. Open ledger rows were rewritten; closed rows are history. Where an older ADR names a look (ADR 0028 stages 3 to 5), this policy wins in the same way "Current truth" wins, (edited 2026-11-28: ADR 0028 status and Delivery line).
