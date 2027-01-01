# d.idle 0.1.8 release plan

> status: history. 0.1.7 and 0.1.8 were cut; the current cut list is cut-0.1.11-checklist.md. Original: plan, written 2026-12-10, refreshed 2026-12-10 (notes018b) from card results (S: read from the cards and `git log`, not re-run). Nothing is tagged. Notes draft: [../releases/0.1.8-draft.md](../releases/0.1.8-draft.md). Scratch source for the held branches: docs/process/prep-0.1.8-held-branches.md on branch agent/prep018 (not merged). Tags: V = run seen, S = card or log read, U = not checked.
> scope update 2026-12-10 (notes018c): 0.1.8 = hash-stable Go-only Group 1; skill-cap reorders, opener1 and the clvl 31-45 continuation are 0.1.9 (owner decision). Player wording: ../releases/0.1.8-draft.md.

## 1. What ships (player-facing)

In main now (merged):
- **Parked hint names the next quest** (parkhint, S): the "checked in" row reads "Next: <quest>. <blurb> Tap Start on it, or give any order". Cap logic unchanged.
- **Stat tooltips for time-of-day properties** (stat35, S): the 35 by-time-of-day stats no longer show "Unknown property".
- **Board resist wording** (resistown, S): the board reads the resist floor from the code gate: "have a weak resist (fire resist 15 after the Nightmare penalty, need 20)". Thresholds change: Nightmare flags below 60 read, Hell below 125, Normal never.
- **Displaced and stowed items land on a tab** (placerwire, S): an Equip's displaced piece and a stowed charm go to a vault tab, not the shelf.
- Internal, no player change: Andariel boss notes (andyfix, comments), gate wiring in the release launch path (gatelaunch, gateown), parked-hero soak and macsoak binding (parkstuck, soakbind), recert rows (andyrecert), synthetic Baal-unlock test (g7synth).

Merged since the first version (card results read, S; effcfg `--app` hash `bfaf8094fdc6` unchanged per each card):
- **Act 3 to 4 hop starts by itself after the first Mephisto kill, never while farming** (act34auto, autoStart policy `firstKill`; owner decision 2026-12-10 in docs/decisions.md, exception to the player-owned Start). Quest-board goldens regenerated. Not verified live (U).
- **Hardcore overlay wiring** (hcwire, TASK-29801): boss rows and class safety blocks read through the overlay, `SetHardcore` forwarded through the fighter adapter (wiring test). No values yet, so no player change.
- **Internal, no player change:** Summoner script comments (summfix), Forgotten Tower guard two-class mana-kit test (towerguard; the mid-route verdict itself already shipped), Windows smoke of 0.1.6 (winpsfix: G4 MET, four script bugs fixed; the lingering didle.exe is the by-design tray helper), config scope review (cfgscope: do not widen the hash; see section 2), decomp60 to decomp62 research docs (below).

Queued in the merge queue at the time of writing (`tools/mergeq.sh list`, S; check again):
- **act3town** (TASK-30512 family): a hero killed or in town after the kill walks back to Durance 3 before taking the red portal. Not verified live.
- **trayfix** (comments and player docs: the tray helper outlives Stop until Quit d.idle), **hopreview** (tests and a drill row `drill.act1.kill-to-sail`; its finding that the Act 3 portal idles after a town trip is what act3town fixes), **decomp61c, decomp63, decomp64** (research docs, below), **glossprop**.
- Branches finished but not in the queue list: **cfgorder2** (see section 2), **shipdigest** (section 2).

Staged, not committed: **act3portal** (TASK-31622, worktree of agent/act3portal, S). The portal persists after the first kill (decomp62: it is NOT lost on leaving the game, V run offline), so the hop reads the first kill from the quest word and a restarted hero takes the portal with no second Mephisto fight. This corrects the earlier draft line "the portal is gone after a restart". U until committed and merged.

Held for 0.1.8 by owner decision (ADR 0037 item 5: config-hash-changing branches ship after the 0.1.7 cut; they ship only if released):
- **opener1 (player-facing, hash `4a71d1a0e2b3`):** Sorceress default build uses Fire Bolt (the class default plan pointed at the cold Charged Bolt table); the merc gold farm is skipped when no hire is possible (no merc owned and no hire reader; the 2026-12-09 soak farmed 43 minutes at levels 1 to 5 for nothing). Changes the config hash.
- **andyarms (hash `31f25e7f3dc8`):** three dark Andariel knobs (`boss.minionless`, `boss.thinkKite`, `boss.poisonDerive`, default 0) and five paired recert arm rows. No player change; changes the hash because it covers the knob list.
- **durielrow** (3448d9966 on agent/durielrow, S): Duriel rows record Holy Freeze 42/42/44 slow (level aip1 5/5/6, V decomp58c) and Smite stun 45/60/80 frames (V decomp59). Rows stay `enabled:false`; the script has no stun handling yet. Data text only; not a player feature.

## 2. Config hash

| Content | effcfg --app hash | Source |
|---|---|---|
| main today, no held branch (and 0.1.7) | `bfaf8094fdc6` | V per prep018 note, `release/gates.json` |
| + opener1 | `4a71d1a0e2b3` (tables_hash changes: sorceress classDefault) | card TASK-27532 |
| + andyarms | `31f25e7f3dc8` | prep018 note |
| + both | `daf961fc6551` | prep018 note (V `go run ./cmd/effcfg --app` on agent/prep018) |

Rule (release/gates.json, gatelaunch): the release build fails when the effective hash differs from `config_hash`, so the hash is bumped in the commit that changes the config. **The combined hash `daf961fc6551` must be recomputed**: more config-affecting changes may have merged since it was taken (cfgorder2 changed `internal/effcfg` dump order for config versus row knobs; cfgorder says `--app` stays `bfaf8094fdc6`, S). Procedure and branch list: docs/process/prep-0.1.8-held-branches.md on agent/prep018 (not merged). Re-compute after any further merge (the queued cards above leave it unchanged by their own statement; verify with `go run ./cmd/effcfg --app --check` on the release commit).

Choose one of three releases:
1. **Neither held branch:** hash stays `bfaf8094fdc6`. Evidence bound to that hash (0.1.7 soaks, recert) still counts for the config, but the bot commit differs, so bind by diff: list the shipped-path diff since the soaked commit (docs/process/didle-promote-rc-to-stable.md section 0).
2. **opener1 only:** hash `4a71d1a0e2b3`. Smallest player-visible gain; redo evidence below.
3. **Both:** `daf961fc6551`. Needs the recert arm rows too, but they are dark: the arms are off in the shipped app.

Recommendation (my read, not an owner decision): ship opener1 with the 0.1.8 build, keep andyarms and durielrow on hold until a night recert reads their arms; then the hash is `4a71d1a0e2b3`.

### Config layering and the digest (new, S)

- **Precedence is tested** (cfgorder, TASK-32633): one knob order table, `internal/bot/tuner_order_test.go` over two classes and two heroes, documented in docs/knobs.md section 1 and docs/process/effective-config.md. **A dashboard edit now beats an earned automation** (owner decision 2026-12-10; an intended behaviour change, `bot.NewTunerAuto`, `automationPost` in cmd/d2bot). cfgorder2 adds a test that feeds effcfg and the real d2bot path the same inputs; it found one disagreement (effcfg applied a row and `D2SCEN_KNOBS` before `--config`) and fixed it in the effcfg dump only.
- **Shipped-closure digest, report-only** (shipdigest, TASK-32632): `effcfg --digest`, a gate-check line `ship_digest` with `ship_digest_blocking=false`; also warnings are no longer hashed. rc 1767faa24 digest `96788aa88162`, main 6a3001545 `534d601f4d0d`, 21 files differ (docs/process/ship-digest.md). The hash itself is not widened (cfgscope: it covers 96 of 247 embedded data files and no Go).
- cfgscope found the app hash depends on the caller environment (`D2BOT_RUN`); run `effcfg` with a clean env when recomputing.

## 3. Evidence that must be redone on a changed hash

Any hash change invalidates evidence bound to the old hash (soak records bind it since soakbind; release/gates.json gates G1 to G8):
- **G1 Andariel table, both classes.** opener1 changes the Sorceress default plan, so the Sorceress rows must be re-run (10 seeds, 8 of 10, shipping engine); the Paladin rows follow the hash too. With andyarms the control and arm rows are rerun on the same seeds.
- **G2 Linux 8 h soak** on the shipped config (the 0.1.7 soak is bound to `bfaf8094fdc6`).
- **G3 Mac 8 h soak** on the final signed bundle.
- **G4 Windows 30 minute smoke** of the exact bundle.
- **G5 update drill** on a real client: 0.1.7 to 0.1.8, the first drill between two published releases (U: never run; 0.1.5 to 0.1.6 was offline).
- **G6** offline release-file tests (rerun, cheap). **G7** Baal-unlock detection: still synthetic (g7synth, V synthetic); a real kill stays U. **G8** `docs/releases/0.1.8.md` replacing the draft.
- Recert: `andyrecert` rows rerun on the new hash, golden updated.
- `release/gates.json`: bump `config_hash` and `soaked_version` to 0.1.8 in the release commit.
Without a hash change (option 1) only G5, G8 and the version bump are needed, plus the bind-by-diff note.

## 4. What 0.1.8 must re-evidence beyond the gates (all U today)

- Hop behaviour live: the Act 3 to 4 hop after a first Mephisto kill, from town and from the field (act34auto, act3town).
- The parked hint text on a real parked hero; stat35 and resistown wording on a real hero; placerwire on a live Equip.
- Merc gold farm skip: log shows no "merc: gold farm on" without a hire reader (opener1, only if shipped).
- Act 3 portal after a restart (act3portal, once merged): a restarted hero takes it with no second fight.
- Dashboard edit beats an earned automation (cfgorder): check on a hero with an earned automation.
- Hardcore wiring: no player test until hardcore rows exist.
- Supported classes stay Paladin and Sorceress; Duriel is not in the shipped feature set.

### Open measured-change candidates from the decomp series (all research docs, offline, none shipped, S)

None changes the shipped config; each would need a measured run on the shipped engine before a gate cites it.
- **Andariel B2 to B4 arms** (andyarms rows, held; docs/research/ decomp series andy*).
- **Summoner B2/B3** (decomp60, decomp66 B1 to B6: bot hops pad class 192 only; Summoner reachable on foot in 35 of 40 seeds, pads of all classes reach him 5 of 5 where 192-only reaches 0 of 5).
- **Radament B1/B3** (decomp63: bot level floors below his spawn level 19/52/86, wrong comment; d2d deviates in three search rules, no PR candidate).
- **Duriel B2/B3/B6** (decomp64: stats equal d2d 66 of 66; bot findings B1 to B6 include no resists, ColdAura radius, Tyrael in the lair; the Holy Freeze PR candidate was refuted, decomp58c, owner 2026-12-10).
- Sand Raider Fire Hit (decomp61, 61b, 61c, 61d): fork fix `didle/sandraider-firehit` verified with changes, upstream PR draft only, nothing posted.
- Boss text corrections (Andariel, Summoner, Radament, Duriel) are comments only.

## 5. Order of work

1. Merge the queued cards (act3town, act3portal once committed); owner decides hold or release for opener1, andyarms, durielrow.
2. Release commit: version, update sequence, `release/release.json`, `config_hash`, notes (draft to `0.1.8.md`).
3. Run G1 to G5 on that exact commit; fill each GATE line; `tools/didle-gate-check.sh` for stable must show no MISSING.
4. Promote rc to stable per docs/process/didle-promote-rc-to-stable.md.
