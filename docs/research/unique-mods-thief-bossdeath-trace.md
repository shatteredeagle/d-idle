# Unique monster mods: the thief and the act bosses' deaths (umoddeath, TASK-76249)

> status: DRAFT, verdict pending. First pass written before reading; every row below is U until filled.

## Question
docs/research/d2d-fidelity-riskmap.md (specials rows, todo 26) says "unique monster mods untraced: the thief, the act bosses' deaths". d2d `rules/uniques.hpp` lists untraced picks (:62 fast/teleport picks, :238 at most two immunities skipped 005a1370, :282, :141).

- Q1. Which monster is "the thief" and what does game.exe 1.14d do for it (MonUMod / steal behaviour)? Verdict: pending (U).
- Q2. What happens on the death of an act boss (quest hooks, death blast, drop, minion death), and does d2d match? Verdict: pending (U).
- Q3. Did an upstream PR (psi29a/d2decomped) already address either item? Verdict: pending (U).

## Files to read
docs/research/d2d-fidelity-riskmap.md, monster-mods-trace.md, uniqmods-trace.md, decomp50-act1-unique-mods-trace.md, decomp-row27-trace.md, boss1-trace.md, boss-fidelity-static-2026-12-04.md, docs/d2d-gaps.md; d2d rules/uniques.hpp (read-only upstream).

## Verdict table
| Item | Verdict | Tag |
|---|---|---|
| thief | pending | U |
| act boss death | pending | U |
