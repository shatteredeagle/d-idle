# Boss arena: tool delivered, sweep not run (2026-12-03)

> status: current. Tool and design: docs/process/boss-arena.md. All results from this tool are CHEATED/IMPOSSIBLE-setup, MECHANICS ONLY.

Tags: V = checked by a command or unit test in this card, U = not run live.

- V `go test -short -count=1 -p 1 ./cmd/d2scenario -run 'Arena|ParseAttempt'` (Paladin and Sorceress cells, refusals, parser on synthetic logs shaped like the bot's `minute`, `combat kill`, `character died`, `merc: died` and `boss run` lines, report table).
- V `go run ./cmd/d2scenario bossarena plan -class Paladin -gear T10 -axis level -values 15,17,19 -out X` then `d2scenario validate -dir X/scenarios` (ok) and `run -dry-run -repeat 3` (3 cells plan); `d2scenario setup <cell> -class Paladin -seed 11` prints the verb list (level, xp, points, purse, potions, goto 37 ...).
- V the brief's cell "T18 at level 15 or 17" is refused (tier clvl 18).
- Not run: the sweep. At 00:22 EST the worker host load average was 14 of 16 cores with the Paladin Andariel row and the Sorceress chain running, so no extra run was started (U for every live behaviour).

Exact command for the first sweep (Paladin, merc on, retreat off because the adapter is not merged, T10 because T18 needs level 18):

```
labrun BUILDER --lane long --detach --notify --pull provingground-out -- tools/provingground/bossarena.sh -class Paladin -axis level -values 15,17,19 -gear T10 -merc on -attempts 3 -seed 11
```
A T18 variant: `-gear T18 -axis level -values 18,19,20`. Results: `OUT/report.json` and the printed table; record them here with the header line above.
