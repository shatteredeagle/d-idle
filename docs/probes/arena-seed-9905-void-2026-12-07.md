# Paladin arena seed 9905: why the Andariel gate is "cut off" (offline diagnosis)

> status: current. Card navvoid9905 (TASK-10400). Offline only: no live run, no new map.
> Tags: V = shown by a log line or test named here, S = inferred, U = not shown.

## What failed (V, job 20261207-140535-19689a-be7f21 and its rerun)

The seed's own map was not recorded (no `truth.json`, no grid dump in the job), so the walk cannot be replayed offline for 9905. The bot log shows the transition: Catacombs Level 3 (36) to Catacombs Level 4 (37), the Andariel lair. The hero opens five doors of level 36 (190,100), (160,130), (200,170), (170,160) and then stands at (145,170) with the gate at (145,205): `cut-off gate, no door beside it`, nearest preset object 6.4 subtiles from the gate (a class 29 dummy), the next door (class 64 at (160,200)) 15 from the gate and 33 from the hero. Three tries, then `parked ... gave up after 3 tries`. The arena is never entered.

## Which code ran (V)

The log carries `nav: the gate is cut off by a door, opening it` and `walking to the nearest reachable cell to look for its door` (`gatedoor.go`, the pre-executor `ExitTo` chain) and no `nav: obstacle on the way to the gate` line (the executor's one handler, `obstacle.go`). The Mac lab tree of that job (`bot_tree: mirror`) predates the merged navexec card (TASK-9610). So the void was produced by the old path.

## What the executor does with this class (V offline, U for 9905)

- Table row 36 to 37 is `tile`, obstacle `door_or_breakable`: the handler plans on a grid with every untried door opened and opens the first one the plan meets, so a door 15 from the gate is tried; the old rule stopped at `gateDoorReach`.
- Corpus (31 seeds, `NAV_CORPUS=<raw> go test -run TestCorpusCrossings ./internal/nav/`): 36 to 37 arrives 49 of 54 for the executor and for the old path alike. The 5 failures (seeds 204, 207, 231, 232, 247) are all the `arrival` entry, which is where `navinfer collect` warped the hero (level 36, seed 207: a pocket at x>=186 sealed by a wall that no door preset opens, 166 subtiles from the gate). It is not a play path: the hero reaches level 36 by the stairs from Catacombs 2. Every stairs entry of all 27 seeds arrives.
- New regression test `TestCrossCatacombs3ToLairFromTheStairs` (seeds 204, 207, 246; Paladin walks, Sorceress has a Teleport key). Fixtures: levels 35, 36, 37 of those seeds added to `internal/nav/testdata/transit`.

## Verdict

Not a map shape the walker cannot cross, and not evidence of a nav bug in the merged executor: a lab artifact (stale pre-executor build) on a door chain the old rule could not finish. So do NOT register 9905 as a void by rule. Rerun the seed on a tree that includes navexec: if it still parks at 36 to 37, collect that map (`navinfer collect` for seed 9905, or `D2BOT_NAV_DUMP`) and replay with `navledger walk` and the corpus harness. U until that rerun.
