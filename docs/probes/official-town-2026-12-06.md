# Official Andariel rows from town, Paladin and Sorceress, n = 10 each (2026-12-06)

> status: current (card officialtown, TASK-2655). Tags: V = read from the runner results named below, U = not shown.

## What was done
- The two `official.*` rows of card officialrows stage a corpus clone (`official-paladin-andariel`, `official-sorceress-andariel`) that does not exist in the lab corpus, so no official row had ever run (V: `ls` of the corpus holds only pal-canary-clvl20, sorc-earned-clvl20, sorc-earned-clvl21; solid-status-2026-12-06 section 3 item 1). The validator now also accepts the from-town form: `pre.hero_profile played`, `pre.level`, `pre.start town`, `pre.gear_tier` (internal/scenario/official.go, tested), and the corpus-recipe preflight applies only to a staged clone.
- New rows in `tools/provingground/scenarios/official.json`: `official.paladin-andariel-t18-town` and `official.sorceress-andariel-t18-town`. Setup is the one of the boss-arena cell of solid-status section 2b (`-axis level -values 18 -gear auto -merc on -retreat on -from-town`): clvl 18, fixed T18 kit, Rogue merc, staging retreat on, purse written down to the tier's entry `gold_max` 2900, Sorceress belt hp1,hp1,mp1,mp1, goal `reach:45` with the board's Start tap, the run ends itself 90 virtual seconds after the Andariel kill (`stop_on boss_killed`), virtual cap 45 minutes.
- Seeds, registered before any run in `data/seeds/heldout.d/officialtown.json`: Paladin 9500-9509, Sorceress 9600-9609 (none used before).
- Run: `tools/labmac.sh run --host m4 --ttl 28800 run -id <row> -parallel 2 -exploratory-override`, one job per class, M4 Mac lab. Jobs 20261206-103022-2d45e9-f1e0e6 (Paladin) and 20261206-103555-2df607-961ea2 (Sorceress). Results fetched to `~/.cache/officialtown/`; the runner ledgers are committed here (`official-town-2026-12-06/paladin-ledger.jsonl`, `sorceress-ledger.jsonl`).
- Code tree: origin/main 2c5295ec7 plus this branch (the validator change, two rows, register file, goldens; no bot or combat code touched; bot_sha256 113454d2... in both ledgers).

## Result (V, runner verdict per seed)
| class | seeds | GREEN (Andariel killed) | RED | VOID | writes after start | kit read back at start | kit at end |
|---|---|---|---|---|---|---|---|
| Paladin clvl 18 / T18 | 9500-9509 | 10 of 10 | 0 | 0 | 0 in all 10 | `worn_start_ok` 10 of 10 | 9 of 10 (9501 lost a piece) |
| Sorceress clvl 18 / T18 | 9600-9609 | 10 of 10 | 0 | 0 | 0 in all 10 | `worn_start_ok` 10 of 10 | 9 of 10 (9606 lost a piece) |

Every GREEN has a board `boss run ... killed:true` line in its bot log (path board, not a leveler clear). Entry state per run: clvl 18, gold 2900, Rogue merc on. Both classes meet the release rule (8 of 10).

## Label: EXPLORATORY, not OFFICIAL (honest caveat)
The runner labels these results EXPLORATORY (`official.why`: not inside a git repository). The Mac lab runs a labrun-synced tree without `.git`, the rows were not yet on origin/main, and `D2D_ENGINE_COMMIT` / `D2D_DATA_VERSION` are not exported there; the guards are lifted with `-exploratory-override`. So the runner judged every seed GREEN under the official stop and assert rules, but the certificate label needs a rerun (fresh seeds, one attempt) from a clean checkout at a commit on origin/main that contains these rows, with the two env values exported. Seeds 9500-9509 / 9600-9609 are therefore dry runs of the exact rows (the mandatory DRYRUN); register new seeds for the certifying run.
Setup is CHEATED/IMPOSSIBLE (clvl, kit, merc, purse are SETUP writes): the words are "kit-solid Paladin/T18 (setup-equipped)" and "kit-solid Sorceress/T18 (setup-equipped)", never earned or uncheated.
