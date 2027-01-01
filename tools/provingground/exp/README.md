# exp/report.py: one command, the experiment table with provenance

    python3 -I tools/provingground/exp/report.py DIR [--boss Andariel] [--evaluate] [--json]

DIR is either layout (read-only; unfinished runs print `running`, arms with no folder `not started`):

- manifest night (has MANIFEST.json): MANIFEST.sha256, ARM.txt, seeds.json, one run folder per seed with RUN.txt and out/
  (results.json, ledger.jsonl, bot.log). Group = the arm of the seed in ARM.txt.
- door bench (results.tsv): one KEY-VARIANT-SEED folder per run. Group = variant; manifest hash prints `none (door bench)`.

Per run: label (official.label, else ledger run_label), pin, manifest hash, seed source (seed-ledger draw `pool draw EXP line N`,
`registered block` of seeds.json or data/seeds/heldout.d, else `unregistered`), writes after start, runner verdict (status and
reason prefix) and RUN.txt markers (CAPPED, stopread, stall, rc other than 0 and 3). Per group: runs, kills with a Wilson 95%
interval (rowmetrics.wilson), deaths, boss-run attempts and cancel causes per run (`boss run cancelled from outside`).
`--evaluate` appends PASS/FAIL/NOT-EXERCISED per card from asserts/evaluate.py (nice 19). Env: SEEDPOOL_LEDGER (default
~/.cache/andyrecert/seed-ledger.jsonl). Tests: `python3 -I tools/provingground/exp/report_test.py`.

Example (door bench): `baseline  20 runs  16 done  0 kills  0%  0%-19%  16 deaths  40 attempts  ... town trip due 1.25`.

Continuous metrics per group (one value per fight = run folder, percentile bootstrap 95% of the median, 2000 resamples, fixed seed):
boss HP left (last `boss decision` bossLife >= 0 at or before the last attempt; -1 ignored), fight duration (sum of `boss run` elapsed;
Go durations), potions used (sum of drops of the decision lines' `potions`; lower bound, purchases ignored), attempts per fight, and
the median time into the attempt at death (`ran` of the `character died` cancel line).
