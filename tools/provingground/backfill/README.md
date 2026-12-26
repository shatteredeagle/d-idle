# Backfill queue

`queue.json` lists short rows (tier S1 or S2, `max_min` under 90) that `../backfill.py` starts when a slot frees and the
5-minute load is under `load_gate`. Row keys: `id`, `tier` (S1|S2), `kind` (a lane-lab row kind, never a heavy one),
`cmd` (list of strings), `max_min`. Heavy kinds (whole-repo race, build, queue preflight) are refused at load time.
Run state lives outside the repo (`--state FILE`).
