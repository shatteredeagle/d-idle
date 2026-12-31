# Hire list built once per NPC (game.exe) vs rebuilt on open (d2d) - trace

> status: DRAFT, verdict pending (card hirelist2, TASK-76242).

## Question
game.exe builds the mercenary hire list once per NPC (FUN_00578b30, FUN_00576070). d2d is said to rebuild it on every open. Do the lists differ, or does it only matter for rerolling by reopening?

## Files to read
docs/upstream/hirepack-assessment-2026-12-23.md, docs/research/pr-hire-list-evidence-pack.md, docs/upstream/next-pack-pick-2026-12-23.md (ranks 2, 4), docs/upstream/pack-inventory-2026-12-17.md (row 4), tools/emu hire oracles, the upstream checkout (read-only).

## Verdict
Pending.
