# kolbotlane2 no-regression arena (TASK-2300), 2026-12-05

Tags: V = checked in this card, U = unverified.

- Seeds registered before any run: `data/seeds/heldout.d/kolbotlane2.json` (key `kolbotlane2_noregression`, four cells of 8: pal18 before 3100-3107, after 3108-3115, sor18 before 3116-3123, after 3124-3131). Judge: the runner's result file; pass rule: kills of 8 after must not drop beyond A/A noise.
- STATE (V): the Mac minis refused starts for about ten minutes (other agents' arenas); the Paladin after cell (seeds 3108-3115) then started on the M4 as job 20261205-163903-3b3302-648b77 and was still running at the hand-off, no result yet. The Paladin before cell, and both Sorceress cells, were refused or not started. The desktop worker was not used (overloaded, heavy lab window). So there is no kills-of-8 number yet for either arm: writes after start 0 is not measured, and the rules are on without the arena check.
- Rules that changed play: awaydensity (position.go score, every retreat and crowd step), escapecc (one Howl or Terror before a crowd-abandon portal). hammerspot and shrinewell are decision code that no loop calls yet, so they cannot change a run.
- Commands (after arm from the agent/kolbotlane2 worktree, before arm from a worktree at the base commit bf44a4444), Paladin: `tools/labmac.sh run --host m4 --env ARENA_PARALLEL=2 bossarena -class Paladin -axis level -values 18 -gear auto -merc on -retreat on -from-town -budget 20 -seeds <8 seeds of the cell> -tag kolbotlane2-pal-after`. Sorceress adds `-class Sorceress -build sorceress_normal30_atk -belt hp1,hp1,mp1,mp1 -strength 20 -retreat off -budget 12`. A refusal exits 75: retry later, nothing started.
- Crowd row: no ready crowd row recipe was found in the repo, so none was registered.
