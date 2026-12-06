# Certifying run of the two official Andariel rows from town (2026-12-06)

> status: current (card officialcert, TASK-2838). Follows officialtown (TASK-2655, docs/probes/official-town-2026-12-06.md), whose runs were EXPLORATORY. Tags: V = read from the runner's own results.json, U = not shown.

## Result (V): label OFFICIAL, runner verdict per seed
| class | seeds | GREEN (Andariel killed) | RED | VOID | writes after start |
|---|---|---|---|---|---|
| Paladin clvl 18 / T18 (setup-equipped) | 9810-9819 | 9 of 10 (RED: 9818, no kill in the 45 virtual minutes) | 1 | 0 | 0 in all 10 |
| Sorceress clvl 18 / T18 (setup-equipped) | 9820-9829 | 10 of 10 | 0 | 0 | 0 in all 10 |

Both classes meet the release rule (8 of 10). Every row of `results.json` carries `official.label` OFFICIAL, `seed_register` held-out, `seed_spent` true (one attempt per seed, none rerun), `code_on_main` true, `code_commit` 86d9f8d2f8aa3265229b12d980a5e3d4ca223e0b, `engine_commit` and `game_data` set, `bot_sha256` 0c7386ef..., `d2d_sha256` 1b55cc76... (per-seed table: `official-cert-2026-12-06/results.tsv`). The Paladin RED is a real failed fight and stays in the count. The words stay "kit-solid Paladin/T18 (setup-equipped)" and "kit-solid Sorceress/T18 (setup-equipped)": clvl, kit, merc and purse are SETUP writes (CHEATED/IMPOSSIBLE by the provenance rule), never earned or uncheated.

## How the guards were met (no override flag)
- Seeds 9810-9819 and 9820-9829 were registered in `data/seeds/heldout.d/officialcert.json` and that file was merged to origin/main (86d9f8d2f) before any run.
- The Mac lab mirror has no `.git`, so the runs did not use it. A bundle of origin/main (`git bundle create ... origin/main`) was copied to the M4, a clone was made there (`~/maclab/cert/repo`, `git fetch` of the bundle into `refs/remotes/origin/main`, detached HEAD at 86d9f8d2f, clean tree), and `tools/mac/pg-mac.sh` was run from inside it (the guards want an absolute `-dir` inside the repo: `-dir <clone>/tools/provingground/scenarios`; a relative dir is refused as outside the repo).
- `D2D_ENGINE_COMMIT=d7e6d7769aeffc95b19458974d806ed6bf8f3f60` is the commit in `~/maclab/engine/ENGINE.txt` on the M4 (the lab engine in use, sha256 1b55cc76...). `D2D_DATA_VERSION` has no VERSION file on the Mac data folder, so it names what is there: `1.14d Patch_D2.mpq sha256:531bad76d520eea8cb0601bea5a40e1ec52f51fe7b94a6892dc483d18170c607` (the sha256 of the lab data folder's Patch_D2.mpq). Both are real values read on the host, passed with `--env`.
- One run per seed (`cert-driver.sh`, saved here), `-parallel 1`, one Paladin stream and one Sorceress stream at the same time on the M4. Host busy (exit 75) was retried without starting anything (Sorceress 9820 started on its fifth try).
- Results fetched to `~/.cache/officialcert/results/`. No Windows lab, no desktop worker, no override.

## Gaps to know (U or noted)
- `virtual_min` reads 0.0 on GREEN rows and `load_start`/`load_end` 0 in the Mac runs (same as the officialtown dry run); wall time per seed was about 30 to 40 s. Why the Mac lab reports no virtual minutes is not looked into here.
- The Mac clone approach is a by-hand recipe, not a tool: `tools/labmac.sh` mirrors the working tree without `.git`, so every certification on a Mac needs this bundle clone until the dispatcher learns it. Needed in the dispatcher (outside this card's files): ship a bundle of origin/main and run `pg-mac.sh` from a clean clone at that commit, and export D2D_ENGINE_COMMIT / D2D_DATA_VERSION from ENGINE.txt and the data folder.
