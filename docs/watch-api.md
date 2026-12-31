# Watch API for native clients: query, kinds, codes, formatting

> status: current, 2026-12-11 (cards A2, A6, A8, A11 of `docs/research/flutter-client-api-gaps-2026-12-10.md`). Additive reference for `docs/watch.md`; nothing here changes a reply. Each table is checked by a test in `internal/watch/apidocs_test.go`, which fails when code and doc drift. Tags: V = read in code this session (file named), U = not traced.

## Vault list query (A2, G1)

`GET /api/vault` takes these parameters (V `vaultapi.go` `parseVaultQuery`). An unknown parameter is ignored; a bad value is 400 with a sentence. Shapes of the replies are fixed by `internal/watch/testdata/contract/*.shape` (a reply may add paths, never lose one).

| Parameter | Meaning | Default and range |
|---|---|---|
| `offset` | rows to skip | 0, 0 to 1073741824 |
| `limit` | rows per page | 60 (`vaultPageLimit`), at most 200 (`vaultMaxLimit`) |
| `ilvlMin`, `ilvlMax` | item level bounds | none, 0 to 200 |
| `sockets` | exact socket count | none, 0 to 6 |
| `eth`, `identified`, `pinned` | flag filters | none; `1`/`true` or `0`/`false` |
| `facets` | `1` adds the type facet counts | off |
| `tab` | a vault tab id (tabs knob on) | none, at most 16 characters |
| `q` | name contains | none, at most 64 characters |
| `type` | item type | none, at most 16 characters |
| `quality` | comma list of quality words | none |
| `kind` | one of the `kinds` the reply lists | none; unknown is 400 |
| `state` | comma list of record states | none |
| `sort` | `new`, `old`, `value`, `ilvl`, `quality`, `name` | `new` |

## Needs-you kinds (A6, G6)

`needs[].kind` of `GET /api/glance` is one of these strings. A client treats an unknown kind as plain text with its `actions` (the actions are posted verbatim, never composed by the client).

| Kind | Producer | Meaning |
|---|---|---|
| `question` | `glance_questions.go` | an open question or confirmation (`thought:N`) |
| `info` | `cmd/d2bot` training hold, pause notes | information, usually no action |
| `stuck` | `cmd/d2bot/glancewire_reset.go` | the hero looks stuck; action: reset |
| `journey_blocked` | `cmd/d2bot/glancewire_blocked.go` | a quest step is blocked |
| `merc_hire` | `cmd/d2bot/mercrows.go` | the free Rogue is claimable and not yet claimed; the bot claims her by itself after Blood Raven (owner 2026-12-14, ADR 0039 proposed), so the row is a short window; action: Take her (`POST /api/merc/claim`) claims earlier. Paid hire has no row (V `cmd/d2bot/mercrows.go`: no hire route exists) |
| `merc_revive` | `cmd/d2bot/mercrows.go` | the mercenary is dead; action: Revive (`POST /api/merc/revive`) when affordable |
| `playcap` | `cmd/d2bot/playcapwire.go` | the play cap parked or will check in |
| `points` | `cmd/d2bot/pointswire.go` | unspent points |
| `respec` | `cmd/d2bot/respecwire.go` | a respec waits for the player |
| `farm_reset_off` | `cmd/d2bot/glancewire_farmoff.go` | the farm reset is off |
| `vault_keep` | `cmd/d2bot/vaultkeep.go` | a Keep waits |
| `vault_sell` | `cmd/d2bot/vaultkeep.go` | a sell prompt waits |
| `gear` | `cmd/d2bot` repair wiring | gear is worn down |
| `quest_auto` | `internal/questboard` | an auto-start countdown |
| `quest_away` | `internal/questboard` | the while-you-were-away card |
| `quest_blocked` | `internal/questboard` | a quest chunk is blocked |
| `quest_choice` | `internal/questboard` | an item choice waits |
| `quest_gaveup` | `internal/questboard` | the bot gave up on an optional quest (spend cap) |
| `quest_handin` | `internal/questboard` | a hand-in waits for the tap |
| `quest_handin_failed` | `internal/questboard` | a hand-in failed |
| `quest_offer` | `internal/questboard` | a quest is on offer |

## Refusal codes (A8, G8)

A write refused by a gate or a desk answers `{ok:false, code, error}`; the HTTP status is in the table. Branch on `code`, show `error`.

Gate (every POST route, V `http_answer.go`, `policysheet.go` `policyGate`):

| Code | Status | Meaning |
|---|---|---|
| `method` | 405 | not POST |
| `origin` | 403 | a foreign `Origin` header (a native client sends none) |
| `token` | 401 | missing or wrong bearer token |
| `route` | 404 | no such POST route |
| `content-type` | 415 | not `application/json` |
| `body` | 400 | not one small JSON object with known fields |

Answer routes (V `http_answer.go`):

| Code | Status | Meaning |
|---|---|---|
| `bad-request` | 400 | a required field is missing |
| `not-found` | 404 | no such thought |
| `already-answered` | 409 | answered before |
| `faded` | 410 | the question faded after `fadeSec` |
| `bad-choice` | 400 | the answer is not one of the offered |
| `wrong-kind` | 400 | the thought is not of that kind |
| `bad-order` | 400 | the order body is not valid |
| `charter-needed` | 402 | the order needs the charter payment |
| `insufficient` | 402 | not enough ether |
| `order-state` | 409 | the order is not in a state that allows it |
| `internal` | 500 | an unexpected failure |

Characters (V `internal/charsel`, shape `{code, error}` through `charReply`):

| Code | Status | Meaning |
|---|---|---|
| `bad_archive`, `bad_class`, `bad_name`, `bad_plan` | 400 | a field is not valid |
| `confirm_mismatch` | 400 | the confirm text is not the hero name |
| `not_found` | 404 | no such hero |
| `active`, `already_active` | 409 | the hero is the one playing |
| `corrupt`, `damaged` | 409 | the save cannot be read or is damaged |
| `dead_hardcore` | 409 | a dead hardcore hero cannot be played |
| `exists` | 409 | the name is taken |
| `hardcore_unbuilt` | 409 | hardcore is not built into this run |
| `measured_run` | 409 | a measured run allows no change |
| `no_plan_store`, `no_supervisor` | 409 | the backend cannot do it |
| `save_failed` | 409 | the save could not be written |
| `switch_in_progress`, `switch_unready` | 409 | a switch is under way or not yet possible |
| `delete_failed`, `intent_failed`, `list_failed`, `plan_failed`, `restore_failed` | 500 | a step failed |
| `unsupported` | 501 | not supported on this backend |
| `no_save_dir` | 503 | no save folder |

Other route families (vault, quests, orders) carry their own codes documented next to the route (`docs/questboard.md`, `docs/vault.md`); they are not in this table (U: not walked).

## Engine restart (A10)

While a switch or create has left the game and the supervisor starts the next hero, `GET /api/characters` and `GET /api/config` carry `engine: {state:"restarting", reason:"switch"|"create", to, since}` (`since` is RFC 3339). The block is absent while the engine runs. A client shows "switching to <to>" and keeps retrying; the viewer drops for a moment when the process restarts. U: how long the gap lasts.

## Update status (contract 1.5)

`GET /api/update/status` is the `selfupdate.Status` body (snake_case keys: `state`, `running`, `last_check`, `check_enabled`, `kind`, ...). Contract 1.5 adds `channel`: `"stable"` or `"rc"`, the bundle updater's release channel (V `TestAdapterStatusChannel`); absent for the container updater. No data-directory field exists on purpose: it would put a home path on a LAN-reachable endpoint.

## Notify toggles and vaultFull (card notifyapi, additive)

`GET /api/notify` (viewer) and `POST /api/notify` (answer listener, token) read and write the three desktop-notification events: `hero-died`, `needs-attention`, `vault-full`. Reply: `{ok, events:[{id, label, on}]}` in that order. **Defaults: ALL THREE ON** (owner decision 2026-12-22, card notifydefaults); a kind the store has no value for reads as ON. `POST {kind, on}` needs both fields and a kind from the three (anything else, a missing `on` or an extra field is 400 `body`); it replies with the whole list after the write. A save failure is 500 `save`. Without a bound desk both methods answer 503 `off` (the labels route pattern). The desk (`watch.NotifyDesk`: `Events()` and `SetEvent(kind, on)`) persists the values; it is bound by the launcher side (card notifyship), which also sends the vault-full notice. V `TestNotifyDefaultsReadWriteAndGates`, golden `app-notify.shape`.

`GET /api/glance` gains `vaultFull` (bool, `omitempty`: absent while the vault has room). It is true when the vault capacity meter of `GET /api/vault` reads `full` or `over` (`VaultAPI.Full`, the same `capacityOf` test, no second threshold) and is wired from `Fun.Vault`. V `TestGlanceVaultFull` (Sorceress and Paladin hubs). Not verified live.

## Hero build plan id (card apibuildcur, additive)

`GET /api/hero/build` `state` gains `planId` and `planName`. `planId` is the plan table the hero follows (the name
`POST /api/hero/build` takes, the same id the plan list uses); `planName` is its name in words (`road.plan`). Both are
empty strings when the hero has no plan or the app picked the class default for it (`state.source` is `default`). Every
other path is unchanged. V `TestBuildStatePlanID`; shape goldens `app-hero-build-<class>.shape` (`TestContractShapesHeroBuild`).
The id comes from the stored choice (`state.build`), so no bot change is needed.

## Hero stamina and attack rating (card herostatapi, additive)

`GET /api/hero` `stats` gains three optional ints: `stamina`, `maxStamina` (stats 10 and 11, whole points; both only when the bot read the maximum) and `attackRating` (stat 19). Each is omitted (`omitempty`, a pointer in `watch.HeroStats`), never zero, when the bot did not read it. `attackRating` is the raw stat 19 without the dexterity share, so it can differ from the character screen (U). The second Damage and second Attack Rating rows are not served (U, empty). V `TestHeroStatsSheetFields` (Sorceress and Paladin rigs), shape goldens `hero-<class>.shape` (`TestContractShapes`). The bot side is `HeroSheet` (herostatbot); the mapping lives in `cmd/d2bot/readywire.go`.

## Mercenary view fields (card mercfieldsapi, additive)
`GET /api/merc` (schema `watch.merc/1`) adds four optional fields after the existing ones, all omitted when `state` is `none` (V `internal/watch/mercapi_test.go` goldens `merc_view_fields_*`): `name` (string, the unit name; U live, may be empty), `level` (int, omitted when 0), `lifePct` (int 0 to 100; a dead merc sends 0, an unread or alive-reading-0 merc omits it) and `kind` (string: `Rogue`, `Desert Mercenary`, `Iron Wolf`; omitted when the item tables are absent). Existing paths do not move; the POST reply shapes are unchanged. Source of the values: `merc.PlayerView` (`internal/merc/playerrevive.go`), lifted by `mercViewWire` in `internal/watch/mercapi.go`.

## Skill tree tab name (card skilltabapi, additive)

`GET /api/skills` `trees[].name` (string, omitempty) is the game's tab name ("Fire Skills"), read from charstats `StrSkillTab1..3` and the string table (`skilltree.Tree.Name`). It is served for every class page the tables or the override data can name: a `skilltree` tab override row (class, page, name; today Paladin page 1, "Combat Skills", owner decision 2026-12-16, in-game wording U) wins over the table text, which gives the other pages. It is absent only when neither names the page. Clients fall back to their own label. Shape goldens: `internal/watch/testdata/skills_*.json` (fake tables, V `TestSkillsViewGolden`). The real bot sets the keys in `cmd/d2bot/skillswire.go` (`skilltree.TabKeysOf(db.Classes)` + `skilltree.CheckTabs`; on a failed check the tab names are left off and the rest is served).

## Boss readiness on quest rows (card bossreadydoc, additive)

A row of `GET /api/quests` `quests[]` for a quest the board starts by itself behind an act gate (`boss` is set, `autoStart` "ready") may carry `bossReady`, an object of seven ints (`omitempty` pointer, `questboard.BossReady`): `level` (the hero's clvl), `recommended` and `recommendedMerc` (the level a careful player has, without and with a living merc), `floor` and `floorMerc` (the lowest level the campaign starts the gate at, same split), `gap` and `gapMerc` (levels still to go to `recommended` and `recommendedMerc`; 0 once reached, never negative). The values come from `plandata.BossLevels(boss, class)` and the hero's clvl. There is no resist floor and none is served.

The field is absent, never guessed, when `boss` is empty or the class or clvl is unknown (clvl 0), or the boss has no level table. Today only Andariel has a table (`plandata.GateAndariel`, all seven classes). The field is built from the hero's current level whatever the row's `state`, so a finished (done) boss row can still carry it: clients show readiness only for rows that are not done. Not verified live. V `internal/questboard/bossready.go`, `desk.go` (`QuestRow.BossReady`); contract `docs/contracts/backend-contract.md` (card bossready-api).

## Debug routes (card pprofroutes, additive)

Mounted on the answer listener only when `D2BOT_PPROF_HTTP=1`; same Origin rule and token gate as the other write routes (401 without a token, 403 for a foreign Origin), `Cache-Control: no-store`. They never appear in the shape goldens.

| Route | Answer |
|---|---|
| `POST /api/debug/cpuprofile?secs=N` | start a CPU profile (N 1..60, default 30); 409 while one runs |
| `POST /api/debug/cpuprofile/stop` | stop early, keep the file |
| `GET /api/debug/cpuprofile` | status JSON (`running`, `file`, `leftSecs`) |
| `GET /api/debug/cpuprofile/file` | newest finished profile (`go tool pprof -top FILE`); 409 while running, 404 before the first |
| `GET /api/debug/pprof/goroutine` | goroutine snapshot; `?debug=N` 0 (binary, `application/octet-stream`), 1 (default, text), 2 (full stack dump) |
| `GET /api/debug/pprof/heap` | heap profile, same `debug` values |
| `GET /api/debug/pprof/allocs` | allocation profile, same `debug` values |

The pprof routes are GET only (405 otherwise); a `debug` value that is not 0, 1 or 2 gives 400. V `TestProfilerPprofRoutes`, `TestProfilerRoutes`.

## Onboarding (card onboardgolden)

`GET /api/onboarding` (viewer) is `OnboardingView` (schema `watch.onboarding/1`), the welcome card, first-30-minutes checklist and reconnect data of `docs/onboarding.md`. State is per hero name. Source `internal/watch/onboarding.go` (`Onboarding.View`); texts are `data/onboarding/en.json`. Shape golden `internal/watch/testdata/contract/app-onboarding.shape` (`TestContractShapeOnboarding`).

```
{schema, boot,                                  // boot changes when the bot process restarts
 hero,                                          // "" while the hero is unknown
 showWelcome, showList, collapsed, allDone, done,
 steps:[{id,label,hint?,href?,tickOnOpen?,done}],
 away:{absent,seconds},
 art?{state,done,total},                        // only while the item pictures are being prepared
 chickens,                                      // chicken exits in the recent window, 0 when none or no source
 texts:{schema,welcome,help,checklist,steps,reconnect,art}}   // data/onboarding/en.json as it is
```

`POST /api/onboarding` (answer listener, usual gates) takes `{action, step?}` with `action` one of `dismiss_welcome`, `show_welcome`, `collapse`, `expand`, `show_list`, `tick` (needs a known `step`); `200 {ok:true}`, `400 {code:"body"}` for an unknown action or step. U: written from the code, not run live; the POST reply is not pinned by a golden.

## Unlock tree (card unlocktreeapi, additive)

`GET /api/automation/tree` (viewer, `Cache-Control: no-store`; 503 `off` without an automation gate) is the tech tree of `docs/ui-unlock-tree.md`. Schema `watch.automation-tree/1`. `GET /api/automation` and `GET /api/playcap` keep their bytes. Source: `internal/watch/unlocktreeapi.go` (`TreeAPI.View`); the catalog is `data/unlocks/automations.json`, the cap table `data/playcap/playcap.json`.

```
{schema, branches:[{id,title}],            // tabs: automation, cap, view (in that order; view has no nodes yet)
 nodes:[{id,title,branch,kind,pos?{col,row},prereq:[ids],state,text?,teaser?,
         price?{currency,amount,scope}, prices?[same], pricesNote?, canBuy, why?,
         feat{text,have,need}, scope?, capMinutes?}],
 cap:{baseMinutes,minutes,current?,nextStep?}, dev?}
```

- `kind`: `grant` (its feat turns it on), `buy` (its feat only opens it), `teaser` (a planned node of `Catalog.Planned`: no engine, `text` absent, `teaser` set).
- `state`: `locked`, `available` (a buy row whose feat is done and that this hero does not own; `canBuy` true), `owned` (on), `off` (owned, switched off; `POST /api/automation/switch` flips it), `planned` (every teaser). `scope` (`hero`, `account`, `dev`) says how an owned or off node is held. `why` is set on a buy row that is not buyable yet: the bot's sentence ("Not open yet: do the feat first."); show it verbatim.
- `price` is the gold price when the row has one, else the first; `prices` lists every way to pay (gold per hero, Ether per account). The client never computes a price. `pricesNote` says PLACEHOLDER while the owner has not set a price. Grant rows have no price.
- `feat.have` and `feat.need` are the account points of the feat (hardcore hero counts double) and N (3 today): "have of need". A hero that has the feat itself owns a grant row whatever `have` says. `feat.text` is generated ("Kill Andariel on Normal").
- `pos` is absent when the data names no cell (the view auto-flows). Edges are `prereq` -> node.
- Cap branch: one node per step of `data/playcap/playcap.json`, `kind` grant, `capMinutes` the cap the step gives, `pos` {col: step index, row: 0} and `prereq` the previous step (both derived here, not data; U). `state` is `owned` once the hero or the account holds the feat, else `locked`; there is no purchase. `cap.minutes` is the cap the hero has now, `cap.current` the id of the highest step held (absent at the base), `cap.nextStep` the first step not held. The live clock (remaining seconds, parked) stays on `GET /api/playcap`.
- Not built (U): view-branch nodes (the Vault ladder rows) and a per-node icon.

`POST /api/automation/buy {id, currency?}` (answer listener; origin list, bearer token, `application/json`, small body, unknown fields refused: the rules of every other answer write). `currency` is `gold` (this hero) or `ether` (the account). A row with two prices and no `currency` answers `200 {ok:false, needsConfirm:true, why}` and pays nothing: ask the player which. Success: `200 {ok:true, bought:{id,currency,scope,amount}, node}` where `node` is the tree node after the buy. It calls `automation.Gate.Buy`, so the payment is the ADR 0029 path once per order key (`automation/<id>/hero/<hero>` or `/account`), the purchases ledger gets a line and a retry pays once. Failures carry `{code, error, why}` (`why` repeats `error`, the player's words):

| Status | `code` | When |
|---|---|---|
| 400 | `body` / `no-price` | no id, a currency other than gold/ether, or no price in that currency |
| 401 / 403 | `token` / `origin` | the usual gates |
| 404 | `not-found` | no such row |
| 409 | `locked` | not open yet, already owned (an Ether buy counts for every hero), earned not bought, dev mode |
| 402 | `insufficient` | the payer refused with nothing paid (pot, stash or reserve short, a measured run): `why` is its sentence |
| 503 | `buy-off` / `off` | no payer wired, no hero in play, no gate |

The payer comes from `ServeOptions.AutomationPayer` (a func read at each buy; `cmd/d2bot` sets it from `activeBuyPayer`). V `TestTreeBuyGatesAndRefusals`, `TestTreeBuyNoPayerAndOtherHero`, `TestTreeBuyOtherClassHeroGoldIsPerHero` (gold is per hero), goldens `app-automation-tree.shape`, `app-automation-buy.shape`. Not verified live.

## Play-time cap (card playcap, read from the code for card unlocktreeapi)

`GET /api/playcap` (viewer, `no-store`) is `playcap.View` (schema `watch.playcap/1`): `{schema, enabled, minutes, remainingSec, parked, parkedSince?}` (`parkedSince` is RFC 3339, omitted while not parked). `minutes` is the current cap (base 30, raised by boss feats, `GET /api/automation/tree` `cap`); 0 turns the cap off. 503 `off` when no desk is bound (a measured run). `POST /api/playcap/resume` (answer listener, empty JSON object `{}`, usual gates) is the Resume button: `200 {ok:true, playcap:<View>}`, 503 `off` without a desk. Every other accepted player POST on the answer listener (status under 400) restarts the clock, except `/api/onboarding`, the policy preview and the reveals ack (`PlayCapAPI.Observe`). Source `internal/watch/playcapapi.go`, `internal/playcap`. V read from the code, not run live. U: whether the resume click itself restarts the clock (it passes through `Observe` like any POST).

## Read routes pinned by shape goldens (card wiregoldens, written from the code, not run live)

Each route below has a golden `internal/watch/testdata/contract/app-<name>.shape` (test `TestContractShape<Route>` in `internal/watch/wiregoldens_contract_test.go`; the idle rig is the floor, optional fields come from a loaded rig, the union is pinned). U: every field list is read from the handler and its tests, not checked against a live bot. Failure replies are `{code, error}` unless noted.

- `GET /api/automation` (viewer; golden `app-automation`): `{automations:[{id, title, text, unlockText, kind?, branch?, open?, unlocked, scope?, on, have, need, active}], dev?}`. `dev` is true when a dev-scope row exists. The tree (`/api/automation/tree`) is the richer read; this one keeps its bytes. Source `internal/watch/automationapi.go`.
- `POST /api/automation/switch` (answer listener; golden `app-automation-switch`): body `{id, on}` (both required, unknown fields refused). `200 {ok:true, automations:[...as above]}`; `409 locked` for a locked or unknown id; `500 save`. Same gates as the other answer writes.
- `GET /api/playcap` and `POST /api/playcap/resume` (goldens `app-playcap`, `app-playcap-resume`): described under "Play-time cap" above; the golden pins the running clock and the parked one (`parkedSince`).
- `GET /api/plans?class=<name>` (viewer, `no-store`; golden `app-plans`): schema `watch.setup.plans/1`, `{schema, class, default, plans:[...], community:[...]}`. Vetted plans come first in catalogue order, the first has `default` true; community orders are listed apart. `400 class` without `?class=`, `400 bad_class` for an unknown class (no fallback class), `503 off`. Source `setupapi.go` (`plansFor`).
- `GET /api/orders` (viewer; golden `app-orders`): schema `watch.orders/1`, `{schema, seq, now, orders:[...], areas:[string], kinds:[string], maxMinutes}`; `orders` is `[]` when idle. Source `views.go` (`Hub.OrdersView`). The map read `/api/orders/map` is not in this batch.
- `GET /api/thoughts` (viewer; golden `app-thoughts`): schema `watch.thoughts/1`, `{schema, seq, now, fadeSec, speed, thoughts:[...], feed:[...]}`. On the bot's own listener a poll counts as a look at the live screen (Visit, for the return screen). Source `views.go`.
- `GET /api/whyline` (viewer, GET and HEAD; golden `app-whyline`): schema `whyline/1`, `{schema, text, since, history:[...], code?}`; the line changes at most once a second. Source `whyline.go`.
- `GET /api/explain` (viewer, GET and HEAD; golden `app-explain`): `{enabled:false}` until the bot sets a source, then `{enabled:true, explain:<bot.ExplainView>}`. The golden pins only `.explain:object`; the inside belongs to the bot (U: not pinned).
- `GET /api/return[?hours=N | ?since=<seconds back>]` (viewer; golden `app-return`): schema `watch.return/1`, the "while you were away" digest: `{schema, since, now, headline, class, areas, levelsGained, stats, moments, drops, decided, deaths, deathRecords, trips, quests, gaps, waiting, sections}`. It never counts as a look. `deathNotes` and `questNames` are null when empty and are left out of the golden. Source `returnscreen.go`.
- `GET /api/skills` (viewer, `no-store`; golden `app-skills`): schema `watch.skills/1`, `{schema, class, level, spent, unspent, available, allocate, trees:[...]}` (see also "Skill tree tab name"). `503 off` until the hero is known. `allocate` is false while `POST /api/skills/allocate` answers 501. The golden is built from the fake tables of `skillsFixture`.
- `GET /api/merc` (viewer, `no-store`; golden `app-merc`): schema `watch.merc/1`, `{schema, state, gold, level?, price, need, lifePct?, name?, kind?, button:{action, label, enabled, reason}}`; `503 off` until a desk is bound. `POST /api/merc/revive` (answer listener; golden `app-merc-revive`, body `{}`): `200 {ok:true, request:{state, at}}`; a refusal is `409 {code, error}` (`queued`, short of gold and so on).
- `GET /api/unlocks/next` (viewer; golden `app-unlocks-next`): schema `watch.unlocks.next/1`, `{schema, next:{id, group, title, teaser, open}|null}`: the first locked ladder entry, teaser only (never its text). `next` is null when every entry is open; the golden pins the object form.
- `GET /api/hello?n=<nonce, 8 to 128 chars>` (token-less, `no-store`; golden `app-hello`): `{hello:"didle", proof}` with `proof` = hex HMAC-SHA256(token, "hello:"+nonce). `400` for a bad nonce. Only mounted when a token is set. Source `rebind.go`.
- Not covered: `GET /api/away` is not a registered route (the nocards test asks for it and ignores the 404). `GET /api/unlocks` is not registered either; only `/api/unlocks/next` and `POST /api/unlocks/buy` are.

### Shape goldens, batch 3 (card wiregoldens3)

Test `internal/watch/wiregoldens3_contract_test.go`; goldens `internal/watch/testdata/contract/`. Reply fields read from the handler code (V `invapi.go`, `vaultapi.go`, `questsapi.go`, `update.go`).
- `POST /api/inventory/{equip,trash,stash,take,gold,identify,buyid,cain,unequip,sets/save,sets/apply,sellnow}` (answer listener; goldens `app-inventory-equip`, `-trash`, `-stash`, `-gold`, `-sets-save`): `200 {ok:true, request:<object>}`; the `request` object is the desk's own type and its paths are not pinned (U). `mark`, `unpin`, `cancel`, `sets/rename`, `sets/delete` and `sets/cancel` answer `{ok:true, request:null}` and have no golden. A refusal is `409 {code, error}` (golden `app-inventory-refusal`). `GET /api/inventory` has golden `app-inventory` (`internal/watch/wiregoldens7_contract_test.go`): built by the real `invdesk.Desk` view (ViewSchema 10) with a fixture of magic/normal/stash/worn/belt items, a sell mark, a pin and a queued equip request. Not reached (U): `merc`, `identify`, `stashOps`, `instant`, `cube`, item `req`/`usable`/`noWear*`/`noIdentify` and `advice`/`tidy`/`why`; they need town, leveler and merc services only a live bot wires.
- `POST /api/vault/pin` (golden `app-vault-pin`, union of a clean and a partly failed batch): `{ok, done:[id], failed:[{id, code, error}]?}`; `failed` appears only when an id was refused, and a batch where nothing worked is `409`. `POST /api/vault/discard` (golden `app-vault-discard`, needs `confirm:true`): `{ok, done:[id]}`. `unpin` has the same reply as `pin`.
- `POST /api/quests/<id>/start` (golden `app-quests-start`): `{ok, quest, chunk, state, reason?, changed:[{quest, chunk, state}]}`; `POST /api/quests/mode` (golden `app-quests-mode`, body `{"mode":"farm"}`): `{ok, mode, reason}`. Other quest verbs (`try`, `handin`, `cancel`, `retry`, `auto`, `choose`) share the `questboard.Reply` type and are covered by the text goldens under `testdata/` only.
- `POST /api/update/apply` (golden `app-update-apply`, body `{"confirm":"<version>"}`) and `download`, `cancel`, `rollback`, `inbox`, `seen` (golden `app-update-action`, body `{}`): `200 {ok:true, status:{state, running, available?, progress?, check_enabled?, last_check?}}`. `download` runs on past the reply; the page polls the status. A refusal is `409 {code, error, status}` (golden `app-update-refusal`; codes `not-safe`, `state`, `offline`, `refused`, `update`). The status fields in the goldens come from a fake status filled to the maximum (the real one leaves empty fields out).

## Shape goldens, batch 4 (card wiregoldens4): characters, hero points, quest verbs, pacts and loot rules

Test `internal/watch/wiregoldens4_contract_test.go`; goldens `internal/watch/testdata/contract/app-<name>.shape`. U: the fields are read from the handlers and the rigs of their own tests, not checked against a live bot. The answer-listener gates are the usual ones (token, origin list, JSON body with known fields).
- `GET /api/characters/rules` (viewer, `no-store`, answers with no desk bound; golden `app-characters-rules`): `{schema, classes:[{id, name}], hardcore, name:{min, max, foldCase, separators}}`. Source `charactersapi.go`, `charsel.Rules`.
- `POST /api/characters/{switch,delete,restore}` (golden `app-characters-post`, union): `200 {schema, action, name?, archive?, switch?:{from, to, since}}`. A refusal is `{ok:false, code, error}` with the status of the refusal (golden `app-characters-refusal`, a delete of the active hero is `409`); a field that does not belong to the verb is `400 body`. `POST /api/characters` (create) answers the same type and has no extra golden; the list `GET /api/characters` is `app-characters`.
- `POST /api/hero/points/{stat,skill,autopilot}` (golden `app-points-post`, union): `200 {ok, tier?, before?, after?, left?, ...}` (`points.Reply`; empty fields are left out). A refusal is the same type with `ok:false, code, reason` (golden `app-points-refusal`, an unknown skill is `400 unknown_skill`).
- `POST /api/quests/<id>/{auto,handin,try,...}` (golden `app-quests-verb`, union of auto, a repeated auto and a hand-in): `{ok, quest, chunk?, state?, reason?, already?, pending?}`; a hand-in answers `202` while it runs. `POST /api/quests/<id>/cancel` (golden `app-quests-cancel`): adds `changed:[{quest, chunk, state}]`. A refusal is `{ok:false, code, quest, reason}` (golden `app-quests-refusal`, `auto_never` is `409`). `try` shares the type; its `override` field is not pinned (U).
- `POST /api/pacts/{consent,revoke,select,hardcore}` (golden `app-pacts-post`): `200 {ok:true}` (the pact desk is a fake in the rig; `GET /api/pacts` and `/api/pacts/offer` come from the desk and are not pinned, U). A refusal is `{ok:false, code, error}` (golden `app-pacts-refusal`, `501 inactive` for a hardcore activate; other refusals are `400 refused`).
- `GET /api/lootrules` (golden `app-lootrules`), `GET /api/lootrules/export` (golden `app-lootrules-export`, the rule set as a download), `PUT /api/lootrules` (golden `app-lootrules-put`: `{ok, seq}`), `POST /api/lootrules/undo` (golden `app-lootrules-undo`: `{ok, seq}`) and the stale-seq refusal (golden `app-lootrules-conflict`: `409 {ok:false, code, error, seq}`). Source `lootrulesapi.go`.
- Not covered (leftovers): `POST /api/quests/<id>/retry` and `/choose[/cancel|skip]` (no rig state reaches a failed or choosing chunk without the choice rig), `POST /api/lootrules/preview` and `/import`, `GET /api/lootrules/shadow` (desk-built values are fakes in the rigs), `/api/loadout/{advisor,survival,preview,undo,words}`, `GET /api/hero/points` (has `app-points-*`), and the `POST /api/hero/build*` routes.

## Shape goldens, batch 5 (card wiregoldens5): loadout panels, loot rules tools, quest choose and hero build POSTs

Test `internal/watch/wiregoldens5_contract_test.go`; goldens `internal/watch/testdata/contract/app-<name>.shape`. U: the fields are read from the handlers and the fake desks of their own tests, not from a live bot; paths a fake leaves null are not pinned.
- `GET /api/loadout/preview` (golden `app-loadout-preview-situations`): `{schema, intro, tweaks, presets}`. `POST /api/loadout/preview` (viewer, read-only; golden `app-loadout-preview`, body `{loadout, preset, tweaks?}`): `{schema, preset, tweaks, lanes, cast, aura}`. Source `loadoutpanels.go`.
- `GET /api/loadout/advisor` (golden `app-loadout-advisor`) and `PUT /api/loadout/advisor` (answer listener; golden `app-loadout-advisor-put`, body `{show}` or `{dismiss}`): `200 {ok, view}`. `GET /api/loadout/survival` (golden `app-loadout-survival`) and `PUT` (golden `app-loadout-survival-put`, body `{rev, dial, base?, stops?}`): `200 {ok, view:{schema, rev, choice, table}}`.
- `PUT /api/loadout` (golden `app-loadout-put`) and `POST /api/loadout/undo` (golden `app-loadout-undo`): `200 {ok, rev, view}`; a refusal is `{ok:false, code, error, rev?, problems?}` (golden `app-loadout-refusal`, `409 no-undo`).
- `GET /api/loadout/words` (golden `app-loadout-words`, the real account with a fake payer) and `POST /api/loadout/words` (golden `app-loadout-words-post`, body `{word, key, price?}`; refusal golden `app-loadout-words-refusal`, `403 locked`).
- `POST /api/lootrules/preview` (golden `app-lootrules-preview`; the reply is the fake desk's `PreviewDoc`, U) and `POST /api/lootrules/import?seq=N` (golden `app-lootrules-import`: `{ok, seq}`); a missing `seq` is `400 invalid` (golden `app-lootrules-tools-refusal`).
- `POST /api/quests/<id>/choose`, `/choose/cancel`, `/choose/skip` (golden `app-quests-choose`, union; `choose` answers `202` with `pending`, skip and cancel `200`): the `questboard.Reply`. A second pick while one is recorded is `409 choice_taken` (golden `app-quests-choose-refusal`).
- `POST /api/hero/build` and `POST /api/hero/build/autospend` (golden `app-hero-build-post`, union of a lock and a pause): `{ok, rev, tier}` plus the desk's own fields; a missing `rev` is `400 body` (golden `app-hero-build-refusal`).
- Not covered (leftovers): `POST /api/quests/<id>/retry` (no rig reaches a parked chunk), `GET /api/lootrules/shadow` (the bound report is a fake map in its test; real type is built in `internal/loot`), `GET /api/hero/points`.

## Shape goldens, batch 6 (card wiregoldens6): quests retry and loot rules shadow

Test `internal/watch/wiregoldens6_contract_test.go`; goldens `internal/watch/testdata/contract/app-<name>.shape`. U: fields are read from the handlers, not from a live bot.
- `POST /api/quests/<id>/retry` (golden `app-quests-retry`): the `questboard.Reply` of a parked chunk, `{ok, quest, chunk, state, reason, changed:[{quest, chunk, state}]}`. The rig parks a real chunk: it starts `den_of_evil`, takes the next decision and reports a step with `CodeOwnExitBudget`, which parks it as `gave_up`. The "not stuck" answer (`already:true`, no `changed`) is not pinned.
- `GET /api/lootrules/shadow` (golden `app-lootrules-shadow`): the real `loot.ShadowReport` of a fresh `loot.NewShadow(lootrules.Starter())`: `{schema, enabled, preset, decisions, disagreements, unique, errors, scopes, last, avgMicros, maxMicros}` (`topRules` is a list of `loot.ShadowRule`). U: a fed shadow needs a looter with data tables (`loot` internals), so `topRules` is null here and left out of the golden, `scopes` is empty and `last` is `[]`; their row shapes are not pinned.
- Not covered (leftovers): `GET /api/hero/points`.

## Formatting conventions (A11)

- Counts and gold are JSON integers; hero `gold` and `stashGold` are `int` or `null` when unknown (V `hero.go:43-44`).
- Times that name a moment on the clock of a run are seconds as JSON numbers on the Hub's clock (`t`, V `views.go`, `unlockalerts.go`), and ages are `ago` in seconds (V `logtab.go`, `dropsfeed.go`).
- Wall-clock times are RFC 3339 strings (V `vaultapi.go` `found`, `charsel.Intent.At`, `questboard` `since`).
- Durations are seconds (`remainingSec`, `fadeSec`).
- Pre-formatted strings are sentences meant to be shown (`text`, `sub`, `words.*`, `tip`); a client never parses them.

## Vault shop, cube, recipes, support and update POST replies pinned by shape goldens (card wiregoldens2, written from the code, not run live)

Goldens `internal/watch/testdata/contract/app-<name>.shape`, tests in `internal/watch/wiregoldens2_contract_test.go` (U: field lists read from the handlers and the fakes of their own tests, not checked against a live bot; optional fields come from a second, loaded rig and the union is pinned). Failure replies are `{code, error}`.

- `GET /api/vault/shop` (viewer, `no-store`; golden `app-vault-shop`): `{locked, stash, offers:[{buy, code?, currency?, ok, price, stashAfter, tab?, tier?, why?}]}`; `offers` is empty while locked. `503 off` until a desk is bound. `POST /api/vault/shop` (golden `app-vault-shop-buy`, body `{buy, key, tab?, currency?}`): `200 {ok, order:{buy, key, kind, payId, price, stashAfter, state, tab?, at, ended}, already?}`; refusals are `403 locked`, `409 reserve|broke|kind`, `404 unknown_tab`, `400 key|body`. Source `vaultshopapi.go`.
- `GET /api/vault/cube` (viewer; golden `app-vault-cube`): `vaultcube.View` `{owned, code?, why?, maxInputs, order?, cols, rows, cver, slots:[{id, code, name, q, x, y, w, h}]}`; the golden unions a no-cube reply and an owned one with a last order. `POST /api/vault/cube` (golden `app-vault-cube-combine`, body `{ids, key}`): `200 {ok, order:{key, id, inputs, raws, state, at, ...}}`; typed refusals (`off`, `nocube`, `input`, `cannot_yet`) are in `vaultcubeapi_test.go`. Source `vaultcubeapi.go`.
- `GET /api/vault/recipes` (viewer; golden `app-vault-recipes`): `cuberecipes.View` `{ok, mark, hide_name, count, total, unlock:{id, open, caption, how}, groups:[{name, recipes:[{id, name, discovered, ingredients}]}]}`; ingredients of an undiscovered recipe are never sent. `409 tabs_off|nohero`, `503 off`. No POST. Source `vaultrecipesapi.go`.
- `GET /api/support` (viewer; golden `app-support`): `{schema, configured}`. `POST /api/support/bundle` (golden `app-support-bundle`, body is `support.Options`): the preview `{schema, id, files:[{name, size, lines, excerpt}], logPreview, findings, dropped?, zipSize, canSend, canSave, configured, options:{includeSave, includeScreenshot}}`. `GET /api/support/file?id&name&page` (golden `app-support-file`): `{schema, name, page, more, text}`; `404 gone|file`. `POST /api/support/send` (golden `app-support-send`, body `{id}`): `{schema, code}` of the upload; `404` for an unknown or already sent id, `409` for a blocked bundle. `GET /api/support/download` is a zip, no shape. Source `supportapi.go`.
- `POST /api/update/check` and `POST /api/update/setting` (answer listener; goldens `app-update-check`, `app-update-setting`): `200 {ok, status:{state, running, progress, check_enabled, last_check, ...}}` (the status shape is `app-update-status`). Source `update.go`.
- Not covered: the `/api/inventory/*` POST `request` object paths (the desk's own type); the other `/api/vault/*` POSTs; the `/api/quests/*` POST replies (U, not read for this batch); `/api/update/apply|download|cancel|rollback|inbox|seen` (U: the same `{ok, status}` reply as `check` by the code, not pinned). `/api/quests` and the update GETs already had goldens.
