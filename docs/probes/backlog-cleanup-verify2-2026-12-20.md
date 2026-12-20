# Backlog cleanup, shard verify2 (2026-12-20)

> status: current (card bcleanverify2). Tags: V = read or run in this job, U = not verified. Running table of the 92 Verify cards of shard verify2: old status, new status, lane, reason and evidence, open question. Evidence base: the earned Paladin and Sorceress GREEN runs of the andyrecert nights (zero writes after start), the update drill, soak and monitoring probes in docs/probes.

| TASK | old status | outcome | lane | one-line reason and evidence | open question |
|---|---|---|---|---|---|
| TASK-1103 | Verify | Verify kept | later | live check still wanted: no earned run uses bot.portalRetryWaitSec 0, so the spin fix is unproven for that knob. |  |
| TASK-1104 | Verify | Deferred | parked | Act 2 stepexec drill (Summoner, Arcane Sanctuary) is a CHEATED Act 2 drill: frozen as progress evidence (AGENTS.md Freeze). |  |
| TASK-1105 | Verify | Deferred | parked | combat and necro drills (Barbarian, Necromancer main attacks) belong to third classes, frozen. |  |
| TASK-1106 | Verify | Verify kept | later | live check still wanted: board.sm.* scenarios last read RED in the 2026-11-28 lab night, no later rerun in docs/probes. |  |
| TASK-1107 | Verify | Deferred | parked | Act 2 stepexec drills (Duriel stall, shaft road, cube potion) are CHEATED Act 2 drills, frozen. |  |
| TASK-1108 | Verify | Verify kept | later | live check still wanted: the earned Paladin run has 0 'town plan: route' lines, so the route-stops line is not seen in normal play. |  |
| TASK-1110 | Verify | Done (live) | - | the ledger split is in git and in use: data/darklaunch/ holds 73 design files, data/darklaunch.json is gone, and the flip tool's runtime state file ledger-state.json exists on the worker host (V ls of the flip state dir, 2026-12-20), which closes box 6 (watcher restarted on the new code, state seeded). Later flips (dlgrad1 on a sandbox) ran on it. |  |
| TASK-1114 | Verify | Verify kept | later | live check still wanted: the lab d2d has no vault verbs (earned log: 'the vault is inert'), so direct Equip, Carry, Stow need a sandbox. |  |
| TASK-1120 | Verify | Verify kept | later | live check still wanted: board.sm.restart-mid-chain Paladin 11 not rerun since the fix. |  |
| TASK-1126 | Verify | Deferred | parked | Tyrael-door fix was proven only in CHEATED Act 2 drills (docs/probes/act2-tyrael-linux-2026-12-13.md: mechanics only); Act 2 cheated drills are frozen. |  |
| TASK-1127 | Verify | Deferred | parked | Barbarian and Necromancer driver drills, third classes, frozen. |  |
| TASK-1132 | Verify | Verify kept | later | live check still wanted: no earned or lab log shows a save repair or backup line. |  |
| TASK-1135 | Verify | Verify kept | later | live check still wanted: zone5 8-seed rerun not done. |  |
| TASK-1137 | Verify | Deferred | parked | Amazon bow table, third class, frozen. |  |
| TASK-1141 | Verify | Verify kept | later | live check still wanted: nav.barracks-return and evid.missile-dodge not rerun on the fix; the earned Paladin run reaches and kills the Smith (Barracks) but does not exercise the unproven-strip door case. |  |
| TASK-1142 | Verify | Deferred | parked | Amazon thrown path and Barbarian aura-off checks are third-class work, frozen. |  |
| TASK-1143 | Verify | Verify kept + needs-triage | next | needs-triage: the earned Paladin run shows the cancel burst this card fixed: 1069 'action cancelled: re-plan (character level changed, area 8, level 4)' lines in 55 s wall at Den of Evil right after the level-up (andyrecert night 2026-12-18 row F run level.fresh-andariel-b-recert-6140 (Paladin seed 6140, bot tip 6c033f5d1 on main, engine e882f88b, run_label Earned, writes_after_start 0, GREEN)); AC2 asked for no cancel burst after a level-up. | t 'action cancelled: re-plan' lines per level-up; success: one per level-up, no burst (the card fixed poverty mode, gold order and gear gate; this burst is on the quest chunk den_of_evil/clear_den). Question: does the Runner.target level guard still compare with ob.stepLevel on the quest-chunk path? |
| TASK-1144 | Verify | Verify kept | later | live check still wanted: the quest-reward hold stays current truth (2026-12-07: a pending reward never blocks town service, the reward stays the player's to claim). |  |
| TASK-1249 | Verify | Done (offline) | - | probe result is the doc: per binary per seed fight-row table (30 table rows) with the verdict; no live check applies to a read-out. |  |
| TASK-1327 | Verify | Verify kept | later | live check still wanted: the earned Paladin run only logs the route guard floor lines of the Countess dungeon, not a mid-route leave verdict. |  |
| TASK-1328 | Verify | Verify kept | later | live check still wanted: verb built offline with fake docker only. |  |
| TASK-1346 | Verify | Done (offline) | - | the by-eye box (look at the Vault tab on the phone) is dismissed by ADR 0031 (synthetic proof over user look); the server side is proven by Go tests (name and art on every place, dim cell draws the icon). |  |
| TASK-1462 | Verify | Done (live) | - | manifest schema 2, strict parse, Admit floors and Verify ran on a real signed 0.1.6 manifest in the real drill (verified live, macOS M4, owner-pasted output). |  |
