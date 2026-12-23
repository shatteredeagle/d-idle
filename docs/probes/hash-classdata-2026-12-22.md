# Config hash and classdata: proposal (CFG, proposal only)

> status: PROPOSAL (card hashclassdata). CFG by nature: no code, no hash change, no `release/gates.json` edit until the coordinator approves. Tags: V = run this session (command given), S = read in a doc, U = not checked.

## 1. Finding (V)

`go run ./cmd/effcfg --app` hashes the knob table, the engine pin, the plan source text and `tables_hash`, and `tables_hash` walks `plandata.FS` only (`internal/effcfg/effcfg.go:89` field, `:136-140` use, `:410-436` `tablesHash`; `plandata.FS` is `internal/plandata/plandata.go:8-9`, 96 JSON files). Anything else that shapes play is outside it.

Proof (V, `git archive` of both commits into temp dirs, `go run ./cmd/effcfg --app` and `--digest --short` in each):

| commit | `--app` hash | `--digest --short` |
|---|---|---|
| `f9879ed55b^` (before necroband) | `39f8bed6fe65` | `8ee5d2aa465f` |
| `f9879ed55b` (necroband, edits `internal/combat/classdata/profiles.json`, a Necromancer attack band) | `39f8bed6fe65` | `7b96af92a75a` |

So a play-changing data edit moved the ship digest and left the config hash alone. Every pin that compares `config_hash` (below) stays green over it.

## 2. What is covered and what is not

Covered by `config_hash` (S/V: `docs/process/effective-config.md`, `Config.hash()` at `effcfg.go:437`): schema, mode, overlay flag, engine pin and argv, every knob value and its layer, six env names, plan source text, `tables_hash` (plandata), the three automation rows.

Not covered but read at runtime (V: `go run ./cmd/effcfg --digest` file list, kind `data`, minus `internal/plandata`; 315 files; the embed lines are from `grep -rn go:embed internal cmd`). All of it is `//go:embed`, none of it is read from disk at run time (V: no `os.ReadFile` of `data/` in `cmd/d2bot` or `internal/bot`), so the embedded set is the whole set:

| group | files | embed site (file:line) |
|---|---|---|
| `internal/combat/classdata/*.json` (skills, profiles, basic, earlyrules, standers, staticboss) | 6 | `internal/combat/classdata.go:25` |
| other `internal/combat` (dangerhit, bandhealth) | 2 | `dangerhit.go:11`, `bandhealth.go:12` |
| `internal/danger` (overrides, bosses, unblockable, areaunits) | 4 | `overrides.go:13`, `bosses.go:12`, `unblockable.go:8`, `areaunits.go:11` |
| `internal/decide` (rules, preview, firsts, proposezone, policy, champmods, catalogue) | 7 | `rulefile.go:10`, `preview.go:17`, `firsts.go:21`, `proposezone.go:64`, `policy.go:18`, `champmods.go:13`, `catalogue.go:11` |
| `internal/boss` (encounters, scriptlines) | 2 | `encounter.go:13`, `lines.go:23` |
| `internal/nav/transitions/*.json` | 5 | `internal/nav/transition.go:79` |
| `internal/loot` (potionfloor, goldfloor, pickit_starter), `lootrules`, `gear`, `gearscore`, `merc`, `charms`, `repair`, `tidy`, `supply` (2), `currency` (2), `resource`, `town/belt`, `loadout` | about 20 | see `go:embed` grep |
| `internal/survival/params.json`, `readiness/checks.json`, `diffready`, `appetite`, `power` (2), `senses`, `reach`, `levelplan`, `charsel` (2), `splits`, `d2`, `advisor`, `bot` (shrinerules, fieldstallrungs), `scenario/bossquests.json` | about 17 | see grep |
| `data/` embedded: questboard (9), questspec (6), vault (5), gearTiers (5), loadout (4), quests (3), unlocks (2), and one each of alerts, atlas, bestiary, bulkid, campaign, chronicle, modevars, onboarding, pacts, playcap, questitems, voice; capabilities (2) | about 55 | data package embeds |
| `data/overlay/didle-v1` (3), `release/features.json`, `release/fork-pins.json` | 5 | ship-digest extras (`internal/effcfg/shipdigest.go:22`); fork-pins is already read by effcfg, features.json is checked by `--check` |
| UI and watch pages: `internal/watch` (175, wording and assets), `cmd/d2dview/web`, `web`, `web/live` | about 200 | not play; noise if hashed |

Not data at all and equally outside the hash: all Go code constants (a changed range, a changed threshold). The ship digest (`docs/process/ship-digest.md`) already covers code, the embedded data above and the extras; it is report-only (`ship_digest_blocking: false`, `release/gates.json`).

## 3. Prior decision that this proposal reopens (S)

`docs/research/config-scope-2026-12-10.md` item 1 considered widening `tables_hash` and chose not to: it still misses Go code, it orphans every record bound to the old hash, and 175 `internal/watch` files would make a typo bump the "which knobs" identity. It built the ship digest instead. Today shows the cost of that split: the digest moves, but nothing blocks on it and the earned-run pins, which are what people read, look at `config_hash`. The coordinator should decide whether to supersede that item (option B) or to promote the digest (option C).

## 4. Options

A. Do nothing: classdata edits stay invisible to `config_hash`; rely on the digest report line. Cheapest, but the earned-run pins keep lying for combat data.

B. (the brief) Add classdata, and any other found data that shapes play, to `tables_hash` (or a new `data_hash` field of `Plan`; a new field is clearer and leaves `tables_hash` comparable). Scope: classdata + the 40-odd play-shaping embedded JSON groups above, NOT `internal/watch`, `web*`, `cmd/d2dview/web`, `dbusmini`, `didleupdate/pubkeys`, `cmd/didlebundle` wizard files. Still misses Go code (U: how many play changes are code-only; the 12-10 doc names hcwire, placerwire, stat35).

C. Make the ship digest the earned-run identity: record `ship_digest` beside `config_hash` in pins, flip `ship_digest_blocking` to true (the owner already scheduled this for 0.1.9). Covers code and data, no config-hash churn, but every bot merge moves it (the 12-10 doc, "what could go wrong (a)").

Recommendation: B for the data now (one-time churn, matches the brief and the knob mental model "config = knobs + data tables"), with a narrow allowlist, and C stays the code-level identity. Both can coexist; they answer different questions.

## 5. Design for B (V where a command is named)

1. `internal/effcfg`: a second walker over an explicit list of embedded filesystems (classdata needs an exported accessor in `internal/combat`, since `classFS` is unexported; every other group needs the same one-line export or a registry like `plandata.FS`). Preferred: a small registry package `internal/shipdata` (or the existing `shipdigest.go` file list filtered by an allowlist) so a new embedded table is hashed by default and an exclusion is the explicit act. Fail the build test if a `go:embed` json exists in neither the hashed nor the excluded list (this is what keeps the next table from falling out again).
2. `Plan.DataHash` (new field, name U) feeds `Config.hash()`. `Schema` bumps (`effcfg.go`, `Schema` const) so old dumps are not mistaken for new ones.
3. One commit moves everything: effcfg code, new hash printed, `release/gates.json` `config_hash`, `tools/night-precheck.sh` default `PC_CFG` (currently `4e9695111314`, stale against `39f8bed6fe65` already: V `tools/night-precheck.sh:12` vs `release/gates.json:3`), `docs/process/effective-config.md` and `docs/process/ship-digest.md` wording, and every test fixture holding the old hash (V: `git grep 39f8bed6fe65` outside docs and backlog finds only `release/gates.json`; `internal/effcfg/testdata` should be checked, U).

## 6. Who reads the hash and what each needs (V: `git grep config_hash|cfgpin|ship_digest`)

| reader | what it does | change needed |
|---|---|---|
| `tools/ci/cfgpin_check.sh` (run by `tools/ci/check.sh:99`) | compares `release/gates.json` `config_hash` with `effcfg --app`; FAIL on main, FAIL on a branch that touches `internal/`, `data/`, `cmd/effcfg/`, `release/` | none in code; the bump commit satisfies it. After the change it also FAILs for a classdata-only branch until the author bumps the pin: intended |
| `tools/ci/check.sh:161` | `effcfg --app --check` | none |
| `.github/workflows/didle-release.yml:485-489` | release build compares `config_hash` | none; pin must be bumped before the next tag |
| `tools/didle-gate-check.sh` | prints `ship digest:` (WARN on mismatch), reads gates.json | none for B; for C flip `ship_digest_blocking` |
| `tools/night-precheck.sh:12,46` | NO-GO when `effcfg --app --check` output lacks `PC_CFG` | update the default (already stale) |
| `internal/scenario/result.go:61`, `cmd/d2scenario/run.go:1527-1542` | stores the row's `config_hash` in every result and writes `.effcfg.json` | none; new runs carry the new hash |
| `tools/labdriver` (`core.py:118`, `hosts.py:104,164`, `compare.py:88`) | compares the hash a run reported with the one it expected, shows it in compare | none; a run launched from an older tree reports its own old hash and is flagged as a mismatch by design |
| andyrecert / night / morning (`tools/provingground/andyrecert.*`, `tools/night.sh`, `tools/morning.sh`) | no hash pin of their own found (U: not read in full) | check the ledger writers for a hard-coded hash |
| docs holding `39f8bed6fe65` as evidence (probe docs, task cards) | historical | leave; they name the old hash and stay true for that tree |

## 7. Risks and rollout

- Rebase churn: every open branch that changes config or classdata moves the pin; after the change a classdata edit needs a `config_hash` bump in the same commit (the cfgpin message says so). Branches already carrying a stale `39f8bed6fe65` rebase onto a moved main and must take the new value, not merge both. Land when few branches are open, announce it in the coordinator channel (S: `docs/process/coordinator-runbook.md`).
- Old earned runs: they keep the hash of their own tree in `config_hash` of their result (V `result.go:61`) and in their `.effcfg.json`; nothing rewrites them. The run label (`docs/process/run-labels.md`) is about git state (clean, on main, register hash, `writes after start`), not the config hash, so an old run does not become Unverified because the pin moved; it is simply bound to the old hash, and a comparison across the boundary reads "different config" (correct, since classdata may differ). U: whether any gate evidence file checks hash equality against the current pin rather than the soaked commit.
- Hidden-edit window: from now until the change lands, classdata edits (the necroband band included) are only visible in the ship digest. Evidence recorded on `39f8bed6fe65` today cannot tell the two necroband states apart; flag any earned-run claim that spans `f9879ed55b` (S: the Necromancer band cards).
- Over-hashing: if the allowlist is too wide (watch wording, UI), typos bump the identity. Hence the allowlist and the exclusion test above.
- Scope creep: Go constants remain unhashed under B; do not claim "the hash covers all behaviour".

Rollout order: (1) coordinator decides A/B/C and the allowlist; (2) one worker branch: registry or accessors, `Plan.DataHash`, schema bump, tests, then the pin bump commit in the same branch; (3) coordinator merges when no other pin-moving branch is mid-queue and rebases the others; (4) update `docs/process/effective-config.md` (hash covers data) and the 12-10 research banner.

## 8. Questions for the owner and coordinator

1. A, B or C (or B now and C at 0.1.9)? Option B supersedes item 1 of the 12-10 research.
2. Allowlist: classdata only (narrowest, matches the finding), or all play-shaping embedded data (about 100 files)? Where does `internal/watch` stand (recommend: excluded).
3. New `Plan.DataHash` field (schema bump, cleaner) or fold into `tables_hash` (no schema bump, but the field name lies)?
4. Timing: before or after the next release tag? The pin must be bumped before `didle-release.yml:485` runs.
5. Is `night-precheck.sh` `PC_CFG` meant to follow gates.json (then derive it instead of hard-coding)?
