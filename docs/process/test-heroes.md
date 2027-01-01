# Test heroes: when, how and what they may prove

> status: current (card herotpl, TASK-1150, owner request 2026-11-28). Tool: `tools/hero-kit/herokit.py`; templates: `data/heroes/<kit>.json`; rules data: `data/heroes/rules.json`. Nothing here was built live by this card; K1 exists as the hand-built clone of card pal19 (docs/probes/clone-sandbox-2026-11-28.md). Inputs: docs/probes/hero-kit-plan-2026-11-28.md (merged), docs/probes/test-characters.md, docs/ops/save-backups.md.

Tags: V = checked in the repo or by a unit test today, S = another doc says so, U = unverified.

## 1. When a test hero is justified

Only when a row, scenario or test needs a hero STATE that no running hero has and no played hero will reach in time (an act, the cube, a merc, a level band, a gear tier, a difficulty). Not justified: "more samples" of a state a sandbox already has (two clones of one hero are one sample), a row whose first blocker is code, a scenario or an owner word (hero-kit plan section 4: 12 of 30 rows), or a fresh class sandbox (that is `new.sh` without a kit, zero writes, cheaper). A kit names its consumer rows in `serves` and expires with them.

## 2. Gear, spec and history matter beyond Act 1 (owner, 2026-11-28)

Past Act 1 a hero's gear, skill and stat spend and play history decide most combat outcomes. So every template carries a BUILD SPEC (section 4) and a rebuild states "same state as before" (same save bytes, sha256 in the instance record, gear snapshot), never "equivalent". A combat claim about a hero beyond Act 1 needs a played source and a spec that matches the plan table (section 3, rule E4).

## 3. Provenance classes and what each may prove

A zero-write clone of a genuinely played hero is not cheated (owner, 2026-11-28).

> Amended 2027-01-01 (owner, the CHEATED split; docs/decisions.md section 2027-01-01): the class **created** below is renamed **generated** when it passes the realism check (legit audit, `herokit.py validate` plausibility, the ADR 0033 gear tier) and stays **impossible** (CHEATED, counts for nothing) when it fails. A generated hero is evidence for whatever its scenario measures on a clean run, except a quantity the setup itself handed over (generated gold says nothing about economy; a generated level or kit says nothing about levelling pace). `CHEATED constrained` becomes `generated`; rule E6 keeps its effect. Where this file still says "created" or "CHEATED" for a realistic setup, read "generated". G1 and the release check stay Earned only.

> Mapping (Q24): played-clone and lab-played = played; created = fresh, generated or impossible (GLOSSARY).

| class | how made | setup writes | tag | may prove |
|---|---|---|---|---|
| **played-clone** | byte copy of a savesafe-valid backup set of a genuinely played sandbox hero plus its bot state, seeded into a fresh volume | 0 | not CHEATED | any evidence (rules E2 to E4) |
| **lab-played** | a hero the bot played in the lab on the virtual clock from a fresh character, zero setup writes, GREEN with the `no_writes` assert, then its earned save (manifest `didle.pg-earned/1`) seeded into a sandbox | 0, `writes after start: 0` from `d2cheat ledger --since-run <run>` | not CHEATED (EARNED) | any evidence (rules E2 to E4) |
| **created** | setup writes on a lab slot (Proving Ground `pre`, ledgered lab verbs), saved, copied in | at least one, each with a reason | generated (setup writes that pass the realism check; the ledger still prints CHEATED until the lane-lab card); IMPOSSIBLE when the plausibility check fails; sub-tag `CHEATED constrained` when the legit audit (docs/design/legit-hero-generator-2026-11-28.md) is clean | What its scenario measures, on a clean run, when the realism check passes (legit audit, `herokit.py validate`, ADR 0033 gear tier); never a quantity the setup handed over (gold for economy, level or kit for levelling pace). A failed realism check is impossible and proves nothing (mechanics load tests only). Until the lane-lab card changes `herokit.py evidence-check`, cards still write `mechanics only` and add the scope sentence (owner 2027-01-01; Superseded 2027-01-01: the old "mechanics only, never behaviour" verdict for a realistic created hero) |

Evidence rules (enforced by `herokit.py validate` and `evidence-check`, V unit tests):
- E1. A created (now: generated) hero is evidence for what its scenario measures on a clean run when the realism check passes, never for a quantity its setup handed over; an impossible one proves only that a mechanic loads. Superseded 2027-01-01 (owner): "a created hero is mechanics only for everything". The `evidence-check` in `tools/ci/check.sh` still demands the words `mechanics only` on a card line until a lane-lab card changes `herokit.py`: write them and add the scope sentence.
- E1a (owner, 2027-01-01, audit answers Q1 a, b, d). A generated save is not a staged-from source and does not join the EARNED chain (same as setup-equipped). The `save_edit` and pgvault seed class is generated when the realism check passes, else impossible. A door hero earned to the door is `played`; a setup-written one is generated, and the door-bench winner is still confirmed by earned arms (see lab-trust-report.md section 1).
- E2. Two clones of one hero are ONE hero for coverage claims. A clone that later gets any setup write becomes created (CHEATED) from that moment.
- E3. A played hero (clone or lab-played) whose spec differs from its plan table (`internal/plandata/build-<plan>.json`) is mechanics only for COMBAT questions; non-combat behaviour (town, quests, UI, economy) still counts.
- E4. Combat behaviour evidence beyond Act 1 needs played-clone or lab-played AND a spec known to match the plan. An unknown spec (no snapshot yet) is allowed for Act 1 combat and is mechanics only beyond it.
- E5. A played hero that fails the plausibility check is an error, not a tag: the record is wrong (or the rule is wrong, or d2d deviates from the original game; the original wins and a deviation is a fork issue).
- E6 (owner, 2026-11-28). Only played, lab-played or `CHEATED constrained` heroes run in long-lived sandboxes; a plain created hero never does. `CHEATED constrained` means the created hero passed the legit audit with no `impossible` finding; it is now a generated hero (owner 2027-01-01): evidence within its scenario's scope, and a clean audit never raises the class to played.
- Item rule (owner, 2026-11-28). An item recalled from the vault or made by an item verb leaves a hero `played`; it is not a setup write for E2 and the item audit does not flag it.
- **META tag (owner, 2026-11-28; design `docs/design/vault-tabs-2026-11-28.md` section 15).** A result that vanilla Diablo II could not have produced, made by a d.idle meta unlock (an added cube recipe, changed cube odds, an item with extra ordinary stats, a later twist), is tagged `META` with the unlock's id. META is not CHEATED: no setup write made it, it is earned inside the product, and a hero that holds it stays in its provenance class (played stays played). The tag is sticky per hero: once a hero holds or has used a META result, its record lists `meta: [<unlock ids>]`.
  - Rule M1. A META hero or item is valid evidence for d.idle's own behaviour (progression, economy, UI, the unlock itself).
  - Rule M2. It is NEVER evidence about the original game: parity with game.exe, drop rates, cube odds, balance or any vanilla baseline. Parity probes, gates and the item-generator equality tests use heroes and items with an empty `meta` list.
  - Rule M3. The legit audit reports a META item as `meta`, not as `impossible`; an `impossible` finding without a matching unlock id is still an error (E5).
  - Rule M4. Every evidence line that cites a META hero says so: `hero: <kit> <provenance> META(<ids>), writes after start: N`.
  - Not META: vault conveniences that never change an item or the hero (tabs, stacks of 5, caps, the filter). The accepted gold double dip is covered by its own caution: gold and item counts of a vault-on hero are never evidence about the game's economy.
  - Where the tag lives (U, built by the first producer): a vault record made by a meta unlock carries `prov: "meta:<id>"`; the hero's state file carries the sticky list. Tabs themselves produce no META result; the first producer will be a meta cube recipe, after the fork's generator matches game.exe.

Which Proving Ground rows are truly zero-write today (V: `pre` blocks read with a script over `tools/provingground/scenarios/*.json`; all eleven declare only `pre.hero_profile: banked` on a fresh hero, which spends nothing at level 1, and assert `no_writes`):
- zero-write: `amazon|assassin|barbarian|druid|necro.level-1-30`, `amazon|assassin|barbarian|druid|necro.earned-act2`, `necro.act1-earned`.
- NOT zero-write: every other row. `pre.hero_profile: played` means `cmd stat`/`cmd skillpt`/`cmd select` after level verbs (created, generated and scope-limited; cards still say `mechanics only` until the tool card); `banked` with `level`, `gold`, `items`, `quests`, `waypoints`, `merc` or a field `start` is created; the five `soak.fault.*` rows set clvl 12, gold, potions and a field start (created, mechanics only).
- Gaps: no Sorceress or Paladin earned row exists. The four level-1-30 rows of lab night c ended RED at clvl 10 to 16 in 700 virtual minutes (V docs/probes/lab-night-results-2026-11-28c.md), the earned-act2 rows have not run, no earned save has been exported yet and `pre.from_save` is wired from a lab corpus (section 3a); its first set is the played-clone `pal-canary-clvl20` (card paladinlate, 2026-11-29). So lab-played is the right class for Act 2+ combat heroes, but it is not available today.

## 3a. `pre.from_save`: starting a Proving Ground run from a hero save set (card fromsave)

V by unit tests (`internal/scenario/herosave_test.go`, `cmd/d2scenario/herostage_test.go`) and live (card paladinlate, 2026-11-29: the lab d2d loaded the staged clvl-20 played-clone `pal-canary-clvl20` by name, V the prep's read of level 20; see docs/probes/paladin-late-proof-2026-11-29.md). Three fixes were needed before a set could run: staging went to the wrong folder, the default difficulty counted as a setup write, and the declared-hero self-check refused the save's level.

- A scenario names a set by key: `"pre": {"hero_profile": "banked", "from_save": "pal-clvl-23"}`. It may declare no setup write and no field start (`validate`, unchanged).
- The sets live OUTSIDE the repo, in the lab corpus `$PG_HERO_CORPUS/<key>/` (`set.json` plus the files it lists; a `.d2s` is never committed, `tools/ci/check.sh` and `TestNoSaveFilesInRepoTree` refuse one). `set.json` (`didle.pg-heroset/1`): `key`, `class`, `hero` (name in the save), `provenance` (`played-clone`, `lab-played`, `created`, `CHEATED`, `IMPOSSIBLE`), `source` (free text), `files` (`name` relative to the entry, `sha256`).
- The runner (`exec-one`) checks every file against its hash, then COPIES the set into the slot's private d2d save folder (`<slot>/pg-<inst>/.../d2d/config/d2d/save/<name>`, XDG_CONFIG_HOME/d2d/save of the d2d; set file names are plain `<hero>.d2s`, `.key`, `.ma0` ...; until card paladinlate it went to `.../d2d/data/`, where the d2d does not look); the original is only read, and a destination inside the corpus entry is refused. The d2d then loads that hero by name instead of creating one. The prep makes no setup write and skips the declared-hero self-check (the hero is whatever the save holds); the default difficulty `normal` is not a write, any other difficulty is refused. A missing key, an unset `PG_HERO_CORPUS`, a changed file or a class that differs from the run's makes the run BLOCKED with a reason naming the key and the path.
- `d2cheat runstart` equivalent: the run ledger starts after the copy, so `writes after start` counts only what the bot did.
- Provenance tag: `played-clone` and `lab-played` give EARNED (not cheated, any evidence); `created`/`CHEATED` give generated (the ledger still prints CHEATED until the lane-lab card: evidence for what its scenario measures) and `IMPOSSIBLE` gives IMPOSSIBLE (mechanics only, section 3). The result and the ledger line carry `from_save`, `save_provenance`, `save_sha256` (hash over the set's file hashes), `save_run` (`corpus:<key>@<sha12>`) and portability `corpus` (byte-identical to the recorded hash; never loaded on this d2d build before the run). The ledger refuses a line whose setup tag differs from the class its provenance gives.
- Promote a split snapshot (card snappromote): `go run ./cmd/d2splits promote [-root <snapshot root>] [-corpus $PG_HERO_CORPUS] -results <the source run's results.json> <snapshot key> <corpus key>` copies `<root>/<key>/` into the corpus as `<corpus key>` (lab-played, which the ledger counts as EARNED; `source_run` and `clvl` filled) and prints the row for `docs/probes/test-characters.md`. It refuses: a label, provenance or setup other than EARNED, a gear tag or CHEATED/IMPOSSIBLE tag on the run, a run missing from the results file, `writes_after_start` missing or above 0 (read from `results[].state`), a changed file, an existing corpus key and a corpus inside a git work tree. V by unit tests (two classes) and by a run on the copied Paladin 2620 `countess` snapshot into a scratch corpus (no game).
- To add a set: copy the backup files into `<corpus>/<key>/`, write `set.json` with `sha256sum` of each file, and add a row to `docs/probes/test-characters.md` (every set, played or created; the first set is `pal-canary-clvl20`). The scenario declares `"hero_profile": "banked"` (the played profile spends points by setup writes). Never hand-edit a played save and keep the class `played-clone`.

## 4. Template format (`data/heroes/<kit>.json`, schema 1)

| key | meaning |
|---|---|
| `kit`, `title`, `card`, `why` | id (file name), one line, the card that owns it, the state no hero has |
| `status` | `ready`, `blocked` (needs `blocked_on`: list of reasons), `retired` |
| `provenance` | `played-clone`, `lab-played` or `created` |
| `serves` | rows: `{row, effect: close or unblock, criteria: mechanics or behaviour, combat: bool}` |
| `hero` | `name` (2 to 15 letters, the name inside the save), `class`, `difficulty`, `act`, `clvl`, `location`; optional `gold`, `stash_gold` (plausibility) |
| `build_spec` | `plan` (plan table id), `skill_order`, `stat_order`, `gear_tier` (with the docs/sme reference), `merc`, `aura`, `spec_snapshot` (null, `{"from": "plan", "clvl": N}` for a created hero whose points are spent by the plan, or `{"stats": {...}, "skills": {name: points}}`), `gear_snapshot` (`{"items": [{code, slot, worn, req_level, quality}...]}` or `{"pending": "why"}`) |
| `source` | played-clone: `container`, `char`, `backup` (`newest-valid` or a `<unix>`), `state_files` (paths under `/data`), `not_copied`. lab-played: `scenario`, `run`, `writes_after_start` (0), `milestone`, `manifest`. created: `lab_recipe`, `seed` |
| `writes` | empty for played-clone and lab-played; for created every `{verb, value, reason}` |
| `sandbox` | `short` (alias and container suffix), `image`, `cpus`, `mem`, `tuning_from`, `drop` (new.sh `--drop`) |
| `instances` | one record per build: `container`, `alias`, `built`, `backup`, `save_sha256`, `release`, `note` |
| `expires`, `cost` | date tied to the consumer rows; `cores`, `mem_gib`, `disk_gb` per running instance |

State copy decision for clones (this card): copy the goal queue, the quest board and points files and the ladder onboarding files; never the vault, the currency ledger (no doubled wallet), logs or incidents; the survival `ledger.json` and the deaths files are left out so the clone keeps its own counters (pal19 copied them; its record says so).

Current kits (V `herokit.py validate`): K1 `k1-doofer-clone` ready (clone, combat evidence allowed in Act 1, spec snapshot pending); K2 `k2-act2-sorc` blocked (created, generated, scope-limited; cards still say `mechanics only` until the tool card); K2L `k2l-act2-sorc-labplayed` blocked (lab-played; no Sorceress earned row yet); K3 `k3-nm-gate` blocked stub (fork answers).

K2 against K2L: a lab-played Sorceress through Act 1 is the better hero (behaviour evidence, real gear and history, no quest-board risk) and cheaper per rebuild once it exists (one nightly row, no prep), but not cheaper today: it needs a new `sorceress.earned-act2` row, about 8 h wall per attempt, and the bot does not yet clear Act 1 reliably in the lab. Build K2 (created) only for `bot.cubeJobs` mechanics; switch to K2L when an earned Sorceress save exists.

## 5. Build steps

`herokit.py plan <kit>` prints these with the real values and the resource check; `herokit.py build <kit> --dry-run` adds the container name.

1. Resource check (section 8). Refused over the sandbox cap.
2. played-clone: `herokit.py build <kit> --apply --date YYYYMMDD --port P` on the worker host. It lists the source's `state/savebackups/`, takes the newest set whose `.d2s` passes the savesafe rule (never the live save), reads each state file twice 2 s apart with `docker exec cat` and keeps it only when equal, stages it in a temp dir, and calls the ops repo's `tools/play-sandbox/new.sh ... --seed-save <stage>/save --seed-state <stage>/state`. The source is only read (`ls`, `cat`; V unit test).
3. lab-played: run the scenario on a lab slot, check `writes after start: 0` and that the ledger line says EARNED with no `SETUP-EQUIPPED`, `gear-tier` or `gear_tier=` tag (a save that went through a gear verb is `setup-equipped`, never lab-played; `LoadHeroSet` refuses it), put the producing run id and its setup tag into the set (`run`, `run_setup: EARNED`, `run_setup_tags`), take the exported save with its manifest, `d2bot ops save check`, then `new.sh --seed-save <export dir>`. Printed, not run by the tool.
4. created: the printed lab-slot recipe, every write through the logged verbs with its reason, `SaveExit`, `ops save check`, then `new.sh --seed-save`. The sandbox image has no lab verbs, so `writes after start: 0` holds by construction. Printed, not run.
5. `new.sh --seed-save DIR` refuses unless `DIR/<hero>.d2s` passes the savesafe rule and DIR holds only `<hero>.*` files; it puts the set into the save folder and as a backup set (so the startup repair has a fallback). `--seed-state DIR` refuses a vault or currency path and any invalid `.d2s` (V `tools/play-sandbox/test_new.sh` in the ops repo; `--seed` of card pal19 stays as an alias of `--seed-state`).
6. Capture: the `save_sha256` of the seeded save (the tool prints the instance record), `GET /api/inventory` as `gear_snapshot.items` (U: the exact shape of that answer), stats and skill levels as `spec_snapshot`. Commit the record into the template.

### Rebuild (card herorebuild)

`herokit.py rebuild <kit> [--date YYYYMMDD] [--port P]` is a read-only dry run (V unit tests `Rebuild`). It checks every input of the spec that exists in the repo or the ops checkout (plan table, `tools/flip/sandboxes.json`, `docs/probes/test-characters.md`, the ops `new.sh` via `D2_OPS_DIR`, the tuning and source containers as registered aliases, the Proving Ground scenario of a lab-played kit, recipe, seed and writes of a created kit). A missing one prints `input MISSING <what>: <why>` and the exit code is 1 with no steps; the remote ones (source backup set, state files) are listed as `input remote` and checked by `build --apply` on the worker host. With all inputs present it prints the `plan` steps plus the legit audit (`d2bot ops save check --legit`) and the provenance row to add. Blocked kits print a NOTE but are still planned; the command never runs anything.

## 6. Verification and plausibility

After the start: `d2bot ops save check` says `valid`; the first `zone entry` line shows the expected clvl; `ops quest status` matches the template's location. `herokit.py validate` also checks plausibility from `data/heroes/rules.json`: clvl within the act and difficulty band (U guard values), carried gold up to 10,000 per clvl and stash gold up to the cap (S), stat total up to class base + 5 per level + quest points, skill points up to 1 per level + quest points, no worn item above the hero's level. A created hero that fails is tagged IMPOSSIBLE (mechanics only, as CHEATED); one that passes with no IMPOSSIBLE finding and no validation error also gets the tag `CHEATED constrained` (`herokit.py validate` prints `CHEATED,CHEATED constrained`; the built save still gets `d2bot ops save check --legit` before a long-lived sandbox, E6), which is a generated hero (owner 2027-01-01): evidence for what its scenario measures on a clean run, never for a quantity its setup handed over; until the lane-lab card changes `herokit.py`, cards still write `mechanics only` plus the scope sentence (E1); a played one that fails is a validation error.

## 7. Naming and registration

- Container `d2play-<YYYYMMDD>-<short>`, volume `<container>-data`, alias `<short>`; the character name is the one inside the save (a clone keeps its source's name; container isolation makes that harmless).
- Register: a row in `tools/flip/sandboxes.json`; a row in `docs/probes/test-characters.md` naming the provenance class, the source (backup `<unix>` or run id), the writes (0 or the list) and CHEATED/IMPOSSIBLE where it applies; optionally the container in `AD_FOLLOWERS` of the autodeploy unit (coordinator).
- New hero request card: `herokit.py request <kit>` prints the `new_task.py` command (owns the template, the provenance log and the alias file; four criteria).

## 8. Budget

At most 7 sandboxes at once (a machine guard, not a load policy, owner Q16; `data/heroes/rules.json` `sandbox_cap`; the tool counts running `d2play-*` containers, else the registered aliases). A sandbox costs about 0.3 to 0.45 core, 0.7 to 1.3 GiB and 0.1 to 0.25 GB (S hero-kit plan section 2), capped at 2 cores and 3 GiB by `new.sh`. Also on the worker host: idle + nice at least 25 percent and 10 GB free disk.

## 9. Evidence lines and lifecycle

- A card `result:`/`evidence:` line or a dark-launch ledger string that names a mechanics-only hero (kit id, alias, container, or a non-clone hero name) must say `mechanics only` and must not claim `behaviour evidence`; for a hero that is mechanics only for combat, the same holds when the line is about combat (`combat.`, dodge, death, survival, kills). `tools/ci/check.sh` runs `herokit.py evidence-check` in its hygiene part.
- Every soak or gate record on a test hero carries its provenance: `hero: <kit> <provenance> (backup <unix> | run <id> | CHEATED), writes after start: N`.
- Lifecycle: `expires` follows the consumer rows; on expiry or when the rows close, stop the container (owner's call to delete the volume), set `status: retired`, drop the alias. Rebuild from the same backup set gives the same `save_sha256` (same state); a rebuild from a newer set is a new instance record. Snapshot before any flip window you may want to replay: the savesafe backup sets are the snapshots.

## 10. Review checklist (for the card that builds a hero)

- [ ] the consumer rows need a state no running hero has (section 1)
- [ ] provenance class right; created heroes list every write with a reason; clones name a valid backup and zero writes; lab-played names the run and `writes after start: 0`
- [ ] `herokit.py validate` ok, tags (CHEATED, IMPOSSIBLE) and the evidence class read and accepted (class: played, generated or impossible)
- [ ] build spec filled: plan id matches the class, gear tier with its SME reference, merc and aura
- [ ] resource check yes; the source container only read
- [ ] instance record with `save_sha256`, gear snapshot and spec snapshot
- [ ] sandboxes.json and test-characters.md rows; expiry date set
- [ ] every evidence line that cites the hero names its provenance
