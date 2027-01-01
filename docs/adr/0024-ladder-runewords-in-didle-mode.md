---
status: accepted; amended 2027-01-01 (owner: ladder runewords ON everywhere, including gates and fidelity differentials)
date: 2026-11-19
decision-makers: user (popup, Fable review 2026-11-19)
---
# 0024: Ladder-only runewords enabled in d.idle mode

> Amended 2027-01-01 (owner, decision review): ladder runewords are ON everywhere, including gates and fidelity differentials; the text below that keeps gates and fidelity runs vanilla is superseded. The 2026-12-17 pins and baselines need a second look (UNVERIFIED which of them ran vanilla). See docs/decisions.md, section 2027-01-01. The ON default is about ladder runewords existing in the rules (the fork flag); whether the bot makes them is an earned unlock (docs/decisions.md 2026-12-27).

Source: user popup, 2026-11-19, on the Fable design review ([06-roadmap](../design/fable-review-2026-11-19/06-roadmap.md) section 7). Builds on [ADR 0020](0020-proving-ground-and-stat-skill-agency.md), which listed this question as open.

## Context

Ladder-only runewords (Spirit, Insight and more) are part of normal play for the hero's builds but are not in the vanilla offline rules (Q4).

## Decision

> (SUPERSEDED 2027-01-01, see the banner above: the sentence that keeps gates and fidelity runs vanilla.)

They are enabled in d.idle mode as a visible rule in the fork. Gates and fidelity runs stay vanilla.

## Consequences

> (SUPERSEDED 2027-01-01, see the banner above: the line that switches runewords off for gates, soaks and fidelity differentials, and the gate-scenario restriction of the second Consequences bullet.)

- The rule is a flag in the fork, shown to the player, off for gates, soaks and fidelity differentials.
- Build files may use these runewords only in d.idle mode; a gate scenario must not depend on them.
