# Engine and bot launch flags vs the packaged app (audit 2026-12-08)

> status: research, read-only audit (card engflags). Answers "any other setup flags we missed?" after the packaged app was found to start d2d with `--item-verbs --vault-verbs` and no `--vault-pay`. Nothing was run; no Go changed.
> Tags: **V** = read in the file named (path:line), **U** = unverified or from memory/docs only. Target: classic 1.14d through the d2d fork, not D2R. Line numbers of the fork are at the pinned engine commit unless a branch is named.

## 1. Short answer

The packaged app passes `--item-verbs --vault-verbs` and nothing else (V `cmd/didlebundle/plan.go:219`; `--lockstep` only for the lab clock, `plan.go:199`). Missing, in order of user-visible damage:

| Missing engine flag | What the app loses | In the pinned engine? |
|---|---|---|
| `--vault-pay` | `vault.paygold` and `vault.creditgold`: every gold-paid vault action (gold Reveal / Identify all, vault tab shop, instant vault Sell and Sell all, paid loadout words), and the paid respec (needs it too) | yes |
| `--read-combat` | `read.minions`, `read.skillstate`, `read.combat-events`: Necromancer and Druid summon census falls back to the snapshot census, combat reads for the summon rows | yes |
| `--respec-gold` (+ `--vault-pay`) | `hero.respecgold`: the paid respec the Plan page offers | NO (branch `didle/respec-gold-20261208` only; the pin needs a bump first) |
| `--overlay-dir`, `--ladder-runewords` | the d.idle overlay: Marks bank, currencies, ladder runewords | yes, but the overlay data is not shipped and the mode is a product decision |

Not missing on purpose: `--lab-verbs`, `--lockstep`, `--no-save`, `--time-scale`, `--seed`, `--respec-verb` (lab only, section 6).

## 2. Engine side: every flag of the fork

Parsing: the pinned engine (tag `didle-line-20261203`, commit cbd04ef7bb, the one in `release/fork-pins.json`, V `release/fork-pins.json:2-4`) declares the flags in `apps/d2d/main.cpp:2216-2297` and applies them at `main.cpp:2310-2337` (V `git show cbd04ef7bb:apps/d2d/main.cpp`). Newer lines (`didle/rebase-20261208`) moved the declarations into `apps/d2d/options.cpp:24-86` (V `git show didle/rebase-20261208:apps/d2d/options.cpp`); the set is the same plus `--respec-gold` on `didle/respec-gold-20261208` (V options.cpp:35 there). Gates live in `apps/d2d/devctl/debug.cpp:36-55,75-79` and the `caps` reply in `apps/d2d/devctl/verbs.hpp:415-421` (pin) (V).

### 2.1 Capability flags (devctl verbs)

| Flag | Enables | `caps` names | Measured/lockstep run | Default |
|---|---|---|---|---|
| `--lab-verbs` | the setup/cheat `debug` verbs (clearinv, give, stat, goto, spawn, ...), the save-fault hook; implies `--item-verbs` and `--read-combat` (V debug.cpp:47,55; main.cpp:2310-2311) | everything `--item-verbs` and `--read-combat` give | the cheat verbs are lab tooling, never for a measured run (AGENTS.md CRUTCH RULE) | off |
| `--item-verbs` | `labels`, `item merc-equip/merc-unequip`, `gold deposit/withdraw`, the older item verbs; also makes `item equipdirect/unequipdirect/wearset` answer (V verbs.hpp:405-423,435) | `ui.labels, item.equip, item.unequip, item.move, item.identify, item.drop, gold.stash, item.merc-equip, item.merc-unequip` and with the next two `item.equipdirect, item.unequipdirect, item.wearset` | `equipdirect/unequipdirect/wearset` answer `err measured run` (V verbs.hpp:436) | off |
| `--vault-verbs` | `ground full/take`, `item full/create/vault/decode/price`, `vault stats` (V verbs.hpp:443,510,574) | `ground.full, ground.take, item.full, item.create, item.vault, item.decode, item.price, vault.stats` (+ direct equip trio) | not refused by the verbs themselves (the bot refuses creates by its own rules) | off, not implied by `--lab-verbs` |
| `--vault-pay` | `debug paygold <amount> <orderid>` and `debug creditgold` (V debug.cpp:77-78; debug_hero.cpp:147,171) | `vault.paygold, vault.creditgold` | both refused (`err measured run`) when `--lockstep`, or `D2BOT_RUN` / `D2D_MEASURED_RUN` is set in d2d's environment (V main.cpp:2320) | off, not implied by `--lab-verbs` |
| `--read-combat` | `debug minions / skillstate / combatlog` and the combat journal (V debug.cpp:75-76; main.cpp:2322) | `read.minions, read.skillstate, read.combat-events` | reads only, allowed | off; implied by `--lab-verbs` |
| `--respec-gold` | `debug respecgold <orderid>`: Akara reset for gold already paid by `paygold`, no free token (V `didle/respec-gold-20261208` options.cpp:35, debug.cpp:82-83) | `hero.respecgold` | refused in a measured run (docs/respec-driver.md:39, U not re-read in the fork) | off; branch only, NOT in the pin (V `git grep respec_gold cbd04ef7bb` is empty) |
| `--respec-verb` | `debug respec` (V branch `didle/respec-verb` verbs.hpp:420) | `hero.respec` | n/a | off; implied by `--lab-verbs` per its commit message; not in the pin (U, V that the pin has no `respec` flag) |
| always on | `cube.make` (read-only dry transmute), the `input.*` set: `input.select/repair/menu-choose/item-*/gold-stash/buy/sell/waypoint/portal/pickup/use-item/cast-*` (V verbs.hpp:412,421) | those names | n/a | no flag |

`input.item-service` and `input.quest-talk` are defined in the bot (V `internal/d2dctl/item_service.go:17`, `quest_verbs.go:17`) but appear in no `caps` list of the pin or of `didle/rebase-20261208` (V grep of both: no match) and no non-test bot code reads them (V grep). Dead names today (U whether another fork branch lists them).

### 2.2 Mode and run-shape flags

| Flag | Effect | Refused in measured run? | Default |
|---|---|---|---|
| `--lockstep` | game time moves only by `step <n>`; sets `measured_run` (V main.cpp:2320,2336) | is the measured marker | off (real time) |
| `--time-scale N` | virtual time N times faster (V main.cpp:2239) | not a measured marker (U) | 1 |
| `--no-save` | never writes saves (V options.cpp:69) | n/a | off |
| `--overlay-dir DIR` | d.idle mode: merge `DIR/excel/*.txt` rows into the tables; a malformed fragment stops startup (V options.cpp:26-27) | n/a | off = vanilla tables |
| `--ladder-runewords` | accept ladder-only runewords (Spirit, Insight, ...) when socketing (V options.cpp:28-29) | n/a | off |
| `--toggle name=on|off,...` | deviations: trans_roof, autoloot, autoparty, pad_controls, click_keys, coop_lobby, light_grid, splash_centre, unit_slide, hwcursor, direct_casts, dismiss_effects, touch_classic_hud; `scalemode=` (V options.cpp:75) | n/a | all on |
| `--headless`, `--devctl PATH`, `--data DIR`, `--no-video`, `--seed`, `--start-screen/-class/-name` | run shape; set by the bot's launcher (section 3) | n/a | off |
| `--direct`, `--scale`, `--view-width`, `--widescreen`, `--fps-cap`, `--log-level`, `--join`, `--connect`, `--host`, `--game-exe`, `--start-hardcore`, `--start-classic`, `--start-cam-*`, `--send-crash-reports`, `--enable-crash-test`, `--touch-controls` | upstream or UI options; not used by the bot | n/a | n/a |

Env twins the engine reads: `D2BOT_RUN`, `D2D_MEASURED_RUN` (measured), `D2D_USER_DIR` (V main.cpp:2320; `plan.go:168`), `D2D_SAVE_FAIL_AFTER` (lab, only with `--lab-verbs`, V main.cpp:2263 on the rebase line).

## 3. Bot side: how the flags reach d2d

- The packaged launcher builds `d2bot --backend d2d --managed ... --toggle autoloot=off,autoparty=off --d2d-class N --goals G --d2d-args "<D2DArgs>"` (V `plan.go:193-202`). `D2DArgs = "--item-verbs --vault-verbs"` (V `plan.go:219`); `--lockstep ` is put in front only when `Realtime` is false, and the real launcher always sets `Realtime: true` (V `cmd/didlebundle/main.go:415`).
- `d2bot` assembles the final d2d argv in `d2dConfig` (V `cmd/d2bot/d2dbackend.go:183-196`): `--toggle` from `--toggle`; `--overlay-dir` only if `--overlay-dir` or env `D2_OVERLAY_DIR` is set; `--ladder-runewords` only if the knob `items.ladderRunewords` is non-zero (default 0, V docs/knobs.md:633); then the words of `--d2d-args`.
- The managed spawn adds `--data`, `--headless --devctl <sock> --no-video`, `--seed`, `--no-save`, `--start-screen ingame|charselect --start-class --start-name` (V `internal/d2dinput/lifecycle.go:86-104`).
- Final engine argv of a packaged start therefore is: `--data G --headless --devctl S --no-video --start-screen ... --toggle autoloot=off,autoparty=off --item-verbs --vault-verbs` (V by reading the three sites; U not captured from a live run: take it from `didle --dry-run --json`, `bot.args`).
- The sandbox container (the lab's reference profile) passes `--d2d-args "--item-verbs --vault-verbs --vault-pay"` (V `d2lod-ops/tools/play-sandbox/new.sh:134`), so the sandbox has the gold features and the packaged app does not. `--read-combat` is in neither (V same line; `docs/live-checks.md:109` says the necro drill needs it).
- Existing tests that PIN the current set and must change with it: `cmd/didlebundle/drift_test.go:233` (`D2DArgs` must equal the two verbs) and `cmd/didlebundle/planjson_test.go:44` (fails if `vault-pay` appears) (V). `docs/standalone-bundle.md:61` states the user decision of 2026-12-01 "never `--vault-pay`" (V).
- Environment: the plan starts from `in.BaseEnv` (the inherited environment) and does not clear `D2BOT_RUN` or `D2D_MEASURED_RUN` (V plan.go:163, grep of `cmd/didlebundle`: no match). A user shell that exports either would make the engine refuse every `paygold`, `creditgold` and direct-equip verb silently (U not tried; follows from main.cpp:2320).

## 4. Capability to feature table (what degrades when a flag is missing)

"Packaged?" is whether the packaged app today gets the cap. Reads of the cap are by `HasCap`/`caps` in the files cited.

| Capability | Flag | Packaged? | Reader and what the player sees without it |
|---|---|---|---|
| `item.equip/unequip/move/identify/drop`, `gold.stash`, `item.merc-*`, `ui.labels` | `--item-verbs` | yes | n/a (the plain `input.*` forms need no flag, verbs.hpp:455-461) |
| `item.equipdirect/unequipdirect/wearset` | `--item-verbs` or `--vault-verbs` | yes (not in lockstep) | `internal/d2dctl/direct_equip.go:119` (all three required). In the lab clock the vault equip order falls back to the ordinary path (U, not traced) |
| `ground.full/take`, `item.full/create/vault`, `vault.stats`, `item.decode`, `item.price` | `--vault-verbs` | yes | `internal/d2dctl/vault_verbs.go:61-62`. Without them the vault is "inert" (plan.go:196-197) |
| `vault.paygold` | `--vault-pay` | NO | Gold option of the Reveal bar: `GoldFacts` sets `Why = ReasonGoldNoFlag` "this d2d build cannot take the gold (start it with --vault-pay)" (V `internal/vaultkeep/gold.go:533-535`, text `gold.go:90`; the bar shows it as the reason the Gold option is not choosable, V `internal/bulkid/bar.go:162-163`). Identify all with gold: same facts. A gold order that reaches the engine ends `ErrPayOff` with the same sentence (V gold.go:398). Knob gate too: `loot.vaultRevealGold` is 0 by default (V docs/knobs.md:231), so the option is also hidden until the knob is set |
| `vault.paygold` | `--vault-pay` | NO | Vault tab shop: no pre-check; the order starts and ends `ShopFailed`/`ErrShopPayOff` "this d2d build cannot take the gold (start it with --vault-pay)" (V `internal/vaultkeep/shop.go:624-625`). A failed order after the player pressed buy, not a disabled button (U how the page words it) |
| `vault.paygold` | `--vault-pay` | NO | Paid loadout words: `ErrPayOff` "...needs --vault-pay" (V `internal/loadoutwords/buy.go:194-195`, `watch/loadoutwordsapi.go:101`) |
| `vault.creditgold` + `item.price` | `--vault-pay` + `--vault-verbs` | creditgold NO | Instant vault Sell and Sell all: `SaleFacts` turns the sale off with `ReasonSaleNoFlag` "this d2d build cannot credit gold or read prices (start it with --vault-pay and --vault-verbs...)" (V `internal/vaultkeep/sale.go:155-157,173-174`, text sale.go:44). Fallback: the old town-visit queue (V docs/knobs.md:233, `loot.vaultSellInstant` default 1). So today the packaged app sells only at the vendor in town visits: slower, a silent feature gap, not a crash |
| `hero.respecgold` | `--respec-gold` + `--vault-pay` | NO (and not in the pin) | `GoldReady` is true only with both caps (V `cmd/d2bot/switchwire.go:33-35`); false gives the Plan page the sentence "Your free respec is used. The paid respec is not available yet, so nothing was spent." (V `internal/points/switch.go:93-94`). The whole switch is also behind `respec.planSwitch` default 0 (V docs/knobs.md:641) |
| `hero.respec` | `--respec-verb` | NO | `cmd/d2bot/respecd2d.go:310` prefers the verb, else the live Akara dialog path (V). No visible loss, the dialog path is the product path |
| `read.minions` | `--read-combat` | NO | `internal/combat/minionread.go:14-25`: a failed read falls back to the snapshot census (V); `internal/d2dcombat/rig.go:183` says "the fork must run with --read-combat or the read fails and the fighter keeps the snapshot census" (V). Silent: a log line (`noteReadFail`), no player-facing text. Affects the Necromancer and Druid summon upkeep, accuracy of the fallback is U |
| `read.skillstate`, `read.combat-events` | `--read-combat` | NO | scenario and rig reads only (`cmd/d2scenario/run.go:1281-1291`, `validate.go:264`); no player feature (V grep: no use in `internal/bot`) |
| `cube.make` | none | yes | read-only dry transmute, always listed |
| quest verbs | `debug quest list/words/show` are in the read-only allow-list (V debug.cpp:69 on the rebase line); writes need `--lab-verbs` | read yes | no packaged feature needs a quest write (U) |
| `input.buy/sell/waypoint/portal/pickup` | none | yes | always listed (V verbs.hpp:412) |

How the bot learns it: `Client.Caps` sends `caps` and a reply without the cap just reads false (V `internal/d2dctl/item_verbs.go:52-69`). Most features check the cap or the knob and give a reason string; the shop, loadout words and the sale payment itself do not pre-check and fail on first use. That asymmetry is why the gap went unnoticed.

## 5. The d.idle overlay

- What it is: OUR OWN table rows (currency item `mrk`, one treasure-class line, one cube row, ...) merged at run time into the user's own game tables: `<dir>/excel/<Table>.txt` fragments, `data/overlay/didle-v1/excel/{CubeMain,Misc,TreasureClassEx}.txt` in this repo (V `docs/overlay.md:5-12,85-87`; `ls data/overlay/didle-v1/excel`). Both sides must load it: the fork with `--overlay-dir` and the bot with `d2bot --overlay-dir` or env `D2_OVERLAY_DIR` (V `docs/overlay.md:72-73`; `cmd/d2bot/d2dbackend.go:69,189`).
- The glance text: `internal/watch/currency.go:74-76` shows "The bank needs the d.idle overlay; Marks still count without it" when the wallet is in `events` mode (V). The wallet is in events mode whenever `overlayDir` is empty (V `cmd/d2bot/ladder.go:475-479`; `internal/currency/ledger.go:35-37`); ledger writes that need the overlay (bank, spend) return `ErrNeedsOverlay` (V `ledger.go:43,452-453`).
- Does the bundle ship or pass it? No. `plan.go` has no `--overlay-dir` and no `D2_OVERLAY_DIR`; `cmd/didlepack` contains no overlay reference (V grep: zero hits in `cmd/didlebundle/*.go` non-test and `cmd/didlepack/*.go`); the bundle layout lists no `overlay/` (V `docs/standalone-bundle.md:8-17`). The packaged app therefore runs vanilla tables and events-mode currency.
- What is lost: the Marks bank and everything priced in Marks (upgrades, charter spend), the currency chips and `/api/currency` rows (V `docs/ui-design-system.md:553`: the chips are "only in d.idle mode"), and ladder runewords (separate flag and knob, section 2.2). The tally strip still works from observed events (V currency.go:74).
- This is NOT a forgotten flag. `docs/research/standalone-app-2026-11-30.md:133` lists `--overlay-dir` and `--ladder-runewords` as "d.idle mode only", and vanilla is the baseline (memory rule: "vanilla is baseline; endgame = meta unlocks beyond vanilla"). Shipping the overlay changes the mode stamp of every save to `didle:<hash8>` (V overlay.go Mode) and needs the data dir in the bundle plus a decision whether new heroes start in d.idle mode. Proposed as a user decision, not a fix (section 7).

## 6. Per OS

- One plan, no per-OS argument: `BuildPlan` has no `GOOS` branch (V grep `plan.go`: none; the only `GOOS` use in `cmd/didlebundle` is autostart/notify/tray). The same `D2DArgs` goes to Linux, Windows and macOS.
- The engine flags are the same source for all three. Linux and Windows engines come from the pinned run `didle-line-20261203` artifacts `d2d-Linux` and `d2d-Windows` (V `release/fork-pins.json:5-10`, workflow job `build`). The macOS engine comes from the branch `didle/mac-artifact`, run 47254441117, commit prefix 85da5254ec (V `release/fork-pins.json:31-36`; `.github/workflows/didle-release.yml:73-92`). That branch is the pin plus two CI/packaging files only: `git diff --stat cbd04ef7bb didle/mac-artifact` lists `.github/workflows/didle-mac.yml` and `tools/didle/macos_bundle.py` and `git diff` of `apps/d2d/main.cpp` and `apps/d2d/devctl` is empty (V). So the Mac `d2d` accepts exactly the same flags and answers the same `caps`; there is no Mac-only cap loss.
- The release workflow assembles all three through `didlepack` and does not set any d2d args (V grep of `didle-release.yml` for `d2d-args`/`item-verbs`: none). The args exist only in `plan.go`, so one Go change fixes every OS.
- OS differences that are not flags: the frame feed (`framefeed`) is POSIX-only so Windows video uses the screenshot fallback (V docs/research/standalone-app-2026-11-30.md:132); `libcurl` is a system lib on Linux (V fork-pins `linux_abi`). Neither affects caps.
- A rebuild of the engine at a newer line (for `--respec-gold`) must be done for all three artifacts and the pin bumped (`release/fork-pins.json`: `commit`, `run_id`, `mac.*`); the Mac artifact would need the same rebase (U: whether `didle/mac-artifact` is rebuilt per pin by hand, see `d2lod-ops/docs/fork-rebase-runbook.md`, not read).

## 7. Recommendation

Safety rules applied: memory writes are allowed only for SETUP, INSTRUMENTATION, DIAGNOSIS, FIXTURE and, since ADR 0029 (2026-11-21), a player-paid vault cost on an explicit player order (AGENTS.md "The live games"; `docs/cheats.md`). Never recommended for the package: `--lab-verbs` (cheat verbs), `--lockstep` (lab clock, makes the run measured and disables paygold and direct equip), `--no-save`, `--time-scale`, `--seed`, `--respec-verb`.

| Flag | Features restored | Risk | Ship ON in the packaged app? |
|---|---|---|---|
| `--vault-pay` | `vault.paygold` and `vault.creditgold`: gold Reveal and Identify all, vault tab shop, instant Sell / Sell all, paid loadout words; half of the paid respec | One bounded write: subtract from or add to STASH gold only, once per order id, last 256 ids remembered, refused in a measured run and when the amount exceeds the stash (V docs/vault.md:268,281); the bot only calls it on a player order and writes a ledger line first (V `internal/d2dctl/paygold.go`, `internal/vaultkeep/gold.go:385`). Covered by ADR 0029, which also says it is on only with the flag. Knob defaults keep it dormant: `loot.vaultRevealGold` 0, `respec.planSwitch` 0; `loot.vaultSellInstant` 1 means Sell starts crediting engine prices at once (V docs/knobs.md:231,233,641). Residual risk: the 2026-12-01 decision "never `--vault-pay`" (V standalone-bundle.md:61) and the engine's own help text still say SPIKE | SAFE, but it reverses a recorded user decision: needs the user's go, and the ADR 0029 reading above. Recommended |
| `--read-combat` | `read.minions` (summon census for the Necromancer and Druid), skillstate, combat events | Reads only (V debug.cpp:75-76); turns on the combat journal, whose cost was measured as no tick difference in the lab (V docs/process/combat-reads.md, status line; U in a 24 h real-time run, the journal's memory bound was not checked) | SAFE. Recommended, after a short soak check of d2d RSS |
| `--respec-gold` | `hero.respecgold` (with `--vault-pay`): paid respec | Same write class as paygold plus a skill reset; refused in a measured run (U, from docs/respec-driver.md:39). Branch only: the pin does not contain it | NOT YET. Ship only after the pin moves to a line that contains `didle/respec-gold-20261208` and the knob `respec.planSwitch` (default 0, dark) is turned on by its own go |
| `--overlay-dir` + env `D2_OVERLAY_DIR`, `--ladder-runewords` | Marks bank and currency rows, ladder runewords | Changes the game tables and the save's mode stamp; a fragment error stops the engine at startup (V options.cpp:26-27) | NOT a missing-flag fix. User decision on d.idle mode in the app; needs the overlay dir in the bundle |
| `--lab-verbs`, `--lockstep`, `--no-save`, `--respec-verb`, `--time-scale` | lab, gates, drills | cheat verbs, measured-run semantics, saves not written | NEVER in the package |

Proposed `D2DArgs` after the user's go: `--item-verbs --vault-verbs --vault-pay --read-combat` (the first two are today's value). The sandbox string then differs from the app only by `--read-combat`; drift-check both.

Smaller hardening: strip `D2BOT_RUN` and `D2D_MEASURED_RUN` from the environment the launcher gives d2d (or fail with a sentence), because a stale export silently disables paygold, creditgold and direct equip (section 3). Add a start log line or a dashboard "engine features" row that prints the missing optional caps once, so the next gap is visible.

## 8. Proposed tests

1. Offline, `cmd/didlebundle` (replaces `drift_test.go:233` and the negative in `planjson_test.go:44`; written only after the user's go):
   - `TestEngineArgsAndCaps`: a table `wantFlags = {item-verbs, vault-verbs, vault-pay, read-combat}` and a map flag to caps copied from the fork source (the cap lists of section 2.1). Build the plan with `Realtime: true` for each of linux, windows, darwin (the plan is OS-free, so the table runs once and a second assertion pins that `BuildPlan` has no `GOOS` branch by running it with different `BaseEnv` only); split the `--d2d-args` word; assert the flag set equals `wantFlags` exactly (no `--lab-verbs`, `--lockstep`, `--no-save`, `--time-scale`, `--respec-verb`, `--seed`); assert `--lockstep` appears only when `Realtime` is false.
   - `TestEveryBotCapIsProvided`: collect the cap names the bot treats as product features (`vault.paygold`, `vault.creditgold`, `item.price`, `item.decode`, `item.create`, `item.vault`, `ground.full`, `item.equipdirect`, `item.wearset`, `item.unequipdirect`, `item.merc-equip`, `read.minions`) and assert each is in the set provided by `wantFlags` through the flag to caps map; the map is the single place a new cap must be added, which turns the next missing flag into a red test.
   - `TestMeasuredEnvStripped` (if the hardening is taken): a plan built with `BaseEnv` holding `D2BOT_RUN=x` yields an env without it for d2d.
2. Live check on the Linux soak bundle (needs the user's game folder; run on the worker host, hidden instance, no character changes): start the bundle as the soak does (`tools/soak`), then ask the control socket for the caps once: `printf 'caps\n' | nc -U "$RUNDIR/d2d.sock.ctl"` (the tap's full-access socket, V `plan.go:140-141`) or through `d2bot` logs. Pass when the reply contains `vault.paygold,vault.creditgold`, `read.minions,read.skillstate,read.combat-events`, `item.equipdirect,item.unequipdirect,item.wearset`, `ground.full,item.create,item.price,vault.stats` and does NOT contain `hero.respec`, `hero.respecgold` (the pin has neither). Record the reply in the soak log next to `writes after start: 0`. Repeat once on the macOS bundle (same sentences; the Mac engine is the same source, section 6). U: not run in this audit.
3. Drift test between the sandbox and the app: extend `TestEntrypointDriftFlags` to read `d2lod-ops/tools/play-sandbox/new.sh` d2d args when the ops checkout exists and report the symmetric difference; expected difference after the change: none.

## 9. Open questions for the coordinator

1. Reverse the 2026-12-01 "never `--vault-pay`" decision under ADR 0029? (The ADR's own text allows it on an explicit player order.) Needs the user.
2. Add `--read-combat` too? It was never discussed in the bundle docs; only the sandbox and lab runs use it (V live-checks.md:109 lists the drill as open).
3. Pin bump for `--respec-gold`: which fork line and when; the Mac artifact needs its own rebuild.
4. The d.idle overlay in the app: product decision, with the save-stamp consequence.
5. U: the exact UI wording of a failed shop order and whether `loot.vaultSellInstant` 1 plus no flag shows the reason on the Sell button (the facts are in `SaleFacts.Why`; the page code was not read).
