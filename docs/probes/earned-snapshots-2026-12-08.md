# Earned snapshots: what exists and the plan for before-andariel (2026-12-08)

Card earnedsnap (TASK-19000). Read-only inventory plus plan; no scenario, code or save was changed. Tags: V = read or listed today (how is named), S = another doc, U = unverified.

## 1. Question

The 36 official Andariel cells use `pre.hero_profile: banked` and setup writes, so they read Unverified. The long-term fix is `pre.from_save: <milestone>` from a played clone (`docs/process/test-heroes.md` 3a, `docs/design/legit-hero-generator-2026-11-28.md`). What is already captured, how is a save exported, and what is the minimum to start the official rows from a `before-andariel` save per class?

## 2. What exists

| item | state | tag |
|---|---|---|
| `$PG_EARNED_DIR` (`<milestone>/<class>/manifest.json`, `didle.pg-earned/1`) | not set, no such directory on the worker host or the head box; no milestone save was ever exported | V (listed the lab and cache dirs on the worker host, read-only) |
| `d2scenario earned export` verb | does not exist: `docs/probes/pg-nightly-earned-handoff-2026-11-27.md` item 5 calls it "the natural next piece, not written". Only `scenario.NewManifest` / `ResolveSave` (`internal/scenario/earned.go`) exist, with no caller that exports | V (grep `cmd/` and `internal/`) |
| hero corpus `$PG_HERO_CORPUS` (the lab hero corpus dir, mirrored to the M4 `maclab/corpus`) | three sets only: `pal-canary-clvl20`, `sorc-earned-clvl20`, `sorc-earned-clvl21` | V (listed on both) |
| the cold split dir on the worker host | older act-1 split snapshots of lab nights (names `act1.*__den` and so on); dates, labels and clvl not checked | V listing, U content |
| split snapshots of the earned Andariel runs | EXIST on the M4 as `maclab/runs/<job>/snaps/<row>_<class>_<seed>__<split>/` for all 11 jobs (Paladin 2620-2627 on `level.fresh-andariel-b`, Sorceress 2720, 2721 on `-sorc-a`, 2722 on `-sorc-b`). Each dir holds `.d2s`, `.d2s.bak`, `.key`, `.ma0`, `.map`, `manifest.json` (`didle.splits-snap/1`, label EARNED, clvl, game minute, bot commit, d2d pin, file hashes) and `set.json` (`didle.pg-heroset/1`, provenance `lab-played`, `run_setup: EARNED`). They are written by the runner (`cmd/d2scenario/splitwatch.go`) on a bot `split ... saved=true` line | V (listed, read manifest and set.json of 2627 countess) |
| earned runs' results | 10 of 11 jobs have `results.json` with status GREEN, `tags: [EARNED]`, `writes after start: 0`; the Sorceress 2722 job has no `results.json` on the head box copy (still running or lost, U) | V (the earned-run summary cache on the worker host) |

## 3. What is missing

1. No snapshot is at the milestone `before-andariel` ("town of act 1, Catacombs open, before Andariel", clvl 18 or more). The splits that fire in these runs are `den`, `blood_raven`, `cain`, `countess` only (V: the 2627 bot log has exactly four `split` lines). `smith` (Tools of the Trade) never fired, and `andariel` fires at the kill, after the fight, so it is useless as a start. The latest usable snapshot is `countess`: Paladin clvl 14 to 15 (game minute 189 to 250), Sorceress `-sorc-a` clvl 14 and 16 (minute 338, 589), Sorceress `-sorc-b` 2722 only `cain` clvl 17 at minute 1953 (V manifests). The Paladin 2627 hero was clvl 18 when it entered the Catacombs (V bot log, area 34 zone entry), so the missing stretch is clvl 15 to 18 plus the kit that comes with it.
2. The earned rows end at the kill (`stop_on: boss_killed`), so no end-of-run save exists either. A GREEN run exports nothing by itself.
3. Necromancer: no earned run exists at all (`necro.act1-andariel` is a setup-written row). Nothing to export.
4. The catalogue/corpus mismatch: milestones.json names `before-andariel`, but `pre.from_save` is resolved as a CORPUS key (`cmd/d2scenario/run.go` 384-389, `StageHeroSet`), and `validateFromSave` only checks the id shape. So the working path is a corpus entry, key per class (for example `before-andariel-paladin`), not `$PG_EARNED_DIR`. The `didle.pg-earned/1` manifest path is unused by the runner (V by reading `run.go`; U whether any other caller wants it).
5. The M4 prunes finished runs older than 6 hours when its data volume has less than 25 GB free (`tools/labmac.sh maybe_prune`); the volume was at 37 GB free, 92 percent used when read. The snapshots of the earned runs can vanish: copy them first (V `df`).
6. The official rows carry `gear_tier` (T10 or T18) in `pre` next to `from_save` for Paladin (`official.paladin-andariel-t10`, `official.sorceress-andariel-t18`). A tier kit is a setup write of items; whether `gear_tier` with `from_save` is accepted, and what the T18 kit would do on top of an earned kit, is U. An earned save carries the kit the bot earned, so the tier axis must be redefined (see 5, card E4).

## 4. How a save is exported, and the Paladin saves on the M4

- Automatic capture is the existing path: runner tails the bot log, on `saved=true` copies the slot save folder to `$D2SCEN_SNAP_ROOT` (the M4 job's `snaps/`). Manual: `d2splits snapshot -save <save folder> -run -split -class -hero -label EARNED -clvl -min -seed -commit -fork [-log bot.log]` (`cmd/d2splits/main.go`); `d2splits restore` is guarded to throwaway heroes and hidden or lab targets.
- Each snapshot dir already is a corpus entry: it has `set.json` (provenance `lab-played`, run_setup EARNED, hashes). Putting `snaps/<key>/` into `$PG_HERO_CORPUS/<key>/` is what test-heroes.md 3a prescribes ("add a set") and makes `pre.from_save: <key>` work (S/V reading `StageHeroSet`; U: a live load, the first live check).
- Paladin saves on the M4: CAN be copied now, read-only: `scp -r <M4 alias>:maclab/runs/<job>/snaps/<key> <staging dir>` (never write on the M4, never touch `~/macsoak-*`). They are only `countess` and earlier, so they cannot start the official rows (clvl 15, 3 levels short, Catacombs not open yet U). They are still worth keeping as the clvl-12/clvl-15 starts for earlier rows (`clvl-12`: Paladin 2620 `cain` clvl 12 and 2625 `cain` clvl 13; `cain-freed`: any `cain` snapshot).
- Whole-run end-state save: not exported today. Needs a new split `before_andariel` (see 5).

## 5. Minimum cards and rerun plan

Agent-hour estimates are for implementation and docs; a live run is machine time.

| card | what | size |
|---|---|---|
| E1 `splitbandy` | add a split `before_andariel` to `internal/splits/splits.json` and the bot's split emitter: fires in town of act 1 when `sisters_to_slaughter` is the open quest (Catacombs level 1 reachable) and clvl >= 18, `saved=true`. Offline tests with a recorded log; the bot's quest-flip trigger decides the saved flag, U where it can fire | about 3 agent-hours (Sonnet) |
| E2 `d2scenario snapshot promote` (or a script) | copy a snapshot dir to the corpus under `before-andariel-<class>` and write the hashes; refuse a non-EARNED label or a snapshot with writes after the start; print the row for `docs/probes/test-characters.md`. Replaces the unused earned-export idea; `milestones.json` then names the corpus key | about 2 agent-hours |
| E3 rerun | one earned run per class with E1 in the bot: `tools/labmac.sh run --host m4 run -id level.fresh-andariel-b -class Paladin -seed <N>` (about 35 wall minutes each on the M4 at pace 13.5, V job 2627: 1965 s), Sorceress `-sorc-b` (the `-sorc-b` run 2722 needed 1953 game minutes to clvl 17: long, expect 2 to 3 hours, U), Necromancer needs a Necromancer earned row first (card below). Keep the snapshot of the first GREEN seed per class | Paladin 1 run, Sorceress 1 to 3 runs, no agent time but a babysitter hour |
| E4 `officialfromsave` | switch the three official Andariel rows (and their tier cells) to `pre.from_save: before-andariel-<class>`, drop the setup verbs, decide what `gear_tier` means on an earned save (keep as a label only, or move the T-axis to "which earned save"), regenerate goldens, label the cells Earned or Verified from gate. Not done now | about 4 agent-hours |
| E5 `necroearned` | `level.fresh-andariel-necro-*` row cloned from the Sorceress one (`sorcearned` pattern) with a Necromancer build entry in the plan data; the Necromancer campaign bot may not clear Act 1 yet (U) | about 3 agent-hours plus runs |
| E6 hygiene | copy the 11 existing snapshots off the M4 to the head box cold dir before the prune takes them (copy only); this is a 10-minute command, not a card | 0.2 |

Order: E6 now, then E1 and E2 in parallel, E3 after E1 merges (needs the bot commit on the runner), E4 after the first save per class exists, E5 in parallel with E3 for the Necromancer.

## 6. Limits and caveats

- One saved hero per class is one character, not a seed distribution: seeds of an official row that starts from the save only vary the dungeon and fight RNG after the load. Say so on the row (S).
- A save that went through any gear verb is `setup-equipped`, never lab-played (test-heroes.md 3). The earned runs had zero writes (V results).
- Whether a save loads unchanged on a newer d2d is the first live check (`proving-ground.md` section 11; U). The saves were written by the lab d2d with hash `1b55cc76...` (V ledger of 2627).
- Nothing here was run on a game instance.
