# Boss aura mods trace (bossaura, TASK-76253)

> status: DRAFT, verdict pending (U). Written first so work survives a dropped run.

## Question
How does game.exe 1.14d set up auras on uniques, champions and bosses (MonUMod aura mods Might, Holy Fire, Holy Freeze, Holy Shock, Conviction, Fanaticism, Thorns, Cursed): aura skill id, level source, which monsters get it, when the state is applied. Does d2d `rules/uniques.hpp` (boss aura table, formerly near line 282) match? Origin: the open U row `:282 boss auras` in the umoddeath trace (`BossAuraRow kRows[7]` from `FUN_00650e30 / FUN_0045c390`, superunique 37 Fanaticism), tagged U (not re-read).

## Files to read
- docs/research/monster-mods-trace.md, uniqmods-trace.md, decomp58c-duriel-hf-verify-2026-12-10.md (Duriel Holy Freeze claim refuted), d2d-fidelity-riskmap.md (uniques rows), pal-aura-trace.md
- agent/umoddeath and agent/immcap sibling traces (git show)
- d2d upstream main rules/uniques.hpp (read only); upstream PRs with "aura" (read only)
- internal/combat/affix.go (bot expectations)

## Verdict
Pending.
