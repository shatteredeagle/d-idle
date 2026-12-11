# Native client API inventory (card apiinv, TASK-48800)

> status: research, 2026-12-10. Consumer: the toolkit bake-off in [ui-toolkit-landscape-2026-12-10.md](ui-toolkit-landscape-2026-12-10.md) section 4 (the three server changes). Docs only; nothing here is a repo schema file. Source tree: origin/main `6089f56d7`. Tags: V = read in that tree this session (file:line), S = secondary, U = unverified or estimate.

## 0. Summary

1. The "API" a native client would use is the watch viewer plus the separate answer listener in `internal/watch` (V `serve.go:46-205`). It is about 106 mux registrations in Go (V grep of `HandleFunc|Handle(` in `internal/watch`, `cmd/d2dview`, `cmd/d2view`) and the web UI has 29 panel manifests (about 15 distinct endpoints) plus about 75 `fetch`/poll call sites in the page scripts (V `web/panels/*/panel.json`, `web/*.js`).
2. Change (2), the client credential, is smaller than the landscape report says. A request without an `Origin` header already passes the answer listener's origin check (V `http_answer.go:93`), and `Authorization: Bearer <token>` is already accepted on both listeners in token mode (V `http_answer.go:123-134`, `serve.go:237-238`). The real gap is the passcode mode (cookie only, no bearer path, V `gate.go:62-95`) and that there is no scoped or revocable client token (section 3).
3. Change (3), view models, is the big one: for the first slice about 1,350 lines of JS decision logic (section 2 rows 1 to 7, 9 to 11) would become about 700 lines of Go (U).
4. Change (1), schemas and fixtures, is mostly a capture job: the repo has `schema` strings in replies (`watch.hero/1`, `watch.quests/1`, `watch.vault/1`) and golden fixtures for glance, quests, tally, itemtip, but no JSON Schema file anywhere (V `find -name '*.schema.json'` empty) and no checked-in golden of `GET /api/vault` (V: only `vault_tabs_off.golden.json` and inline fixtures in `testdata/vault_*.mjs`).
5. Correction to the brief: server-only code is config-hash-neutral but NOT ship-digest-neutral. `internal/watch` is in `go list -deps` of `cmd/d2bot`, so any edit moves the digest (V `docs/process/ship-digest.md` lines 7-8). The digest is report-only in 0.1.8 and flips to blocking for 0.1.9 (V same file, gate check section), so the server work should land in 0.1.8 (section 7).
6. The brief says Tidy is now a single press. On `6089f56d7` it is still preview then confirm: `vault.js:1334-1368` posts `/api/vault/tidy {}` for a plan and `{ver, confirm:true}` to run it, and the server enforces the two steps (V `vaultapi_tidy.go:11,45,62,83-97`). If a single-press change exists, it is not on main yet (U).

## 1. Endpoints by screen (a)

### 1.0 Transport facts that apply to every row

| Fact | Evidence |
|---|---|
| Two listeners. Viewer: GET and HEAD only, default `127.0.0.1:8891`. Answer: every write, default `127.0.0.1:8892`, separate port | V `serve.go:46-48,100-205`, `cmd/d2bot/ladder.go:144-145` |
| The page finds the answer port from `GET /api/config` (`answerBase`, `answerPort`) and sends `POST/PUT` there with `credentials: include` | V `views.go:464-467`, `web/shell.js:449-451`, `web/vault.js:2076` |
| Writes: JSON only (`Content-Type: application/json`, else 415), body at most 4096 bytes (`maxBody`; layout and some PUTs have their own limits), unknown fields refused (400) | V `http_answer.go:25,100-117`, `policysheet.go:916-923` |
| Reply envelope of a write: `{ok, code, error, ...}`; stable `code` strings (`not-found`, `already-answered`, `faded`, `bad-choice`, `charter-needed` 402, `order-state` 409, `internal`); some screens use `policyReply{code,error}` | V `http_answer.go:42-52,146-168`, `policysheet.go:897` |
| Reads: `Cache-Control: no-store`, JSON with a `schema` field on most replies (`watch.<name>/<n>`) | V `http_view.go:30-36`, `hero.go:22` |
| The shell polls with a 250 ms tick, one request per URL at a time, panels due together share one reply, hidden tab pauses non-status panels, failures back off to 30 s, 404 or 401 stops a panel | V `shell.js:240-300` |

### 1.1 SSE: the one event stream

| Item | Detail |
|---|---|
| Path | `GET /api/events` on the viewer (V `http_view.go:138,178-204`) |
| Events | `hello` (once, `retry: 2000`) then `change` per Hub change, each with `id: <seq>`; body is exactly `{"schema":"watch.event/1","seq":N}`; comment line `: keepalive` every 15 s (`SSEKeepAlive`) |
| Payload | None. The event carries only a sequence number. Clients treat it as "something changed, re-poll" (V `shell.js:293-297` sets a `changed` flag; panels with `poll: 0` refetch on it) |
| Not on it | Vault, quests, glance, hero changes. The Hub's `Changed()` is the thoughts/orders hub; other desks poll (U: I did not trace every `Changed()` producer) |
| Other streams | `/stream` and `/shot.jpg` (MJPEG and still), `/stream.pfeed` + `/api/palfeed` (lossless picture feed, polled for capability) (V `serve.go:121-130`, `palfeed.go`) |

The other server, `internal/api` (the older goals dashboard, prefix `/api/v1`, port 8420, own SSE named events) is NOT used by the watch UI (V `internal/api/api.go:21-27`, `stream.go:37`). The v1 name below must not collide with its `/api/v1/` prefix (section 4.1).

### 1.2 Live (cockpit)

Panels load these by manifest (V `web/panels/*/panel.json`, column `poll` in seconds; `0` = on `change` events only or once):

| Endpoint | Poll | Used by | Reply schema / shape |
|---|---|---|---|
| `GET /api/hero` | 2 | activity, hero-detail, hero-meters (status band), hero-vitals, why; nav header 10 s (`nav.js:291-293`); inventory 5 s | `watch.hero/1`: `known, name, class, level, difficulty, area, life, maxLife, mana, maxMana, xp, xpLevel, xpNext, xpPct, xpPerHour, gold, stashGold, state, stateLabel, activity, goal, queue, why, stats, explored?, ether?, plan?` (V `hero.go:26-59`). The 19 top-level fields frozen by `testdata/compat/hero-v1.txt` |
| `GET /api/glance` | 2 | statusline, health, counters, needs-count, needs-you, progress | `{health:{gear,life,merc,readiness,supplies:{light,word,detail?}}, needs:[{id,kind,sev,text,sub,actions:[{label,post,body?}]}], ...}` (V `testdata/glance/view-needs-paladin.json:1-60`). This is already a view model: `actions[].post` names the write route |
| `GET /api/uptime` | once | hero-status | (V `http_view.go:109`) |
| `GET /api/tally` | event | tally | `watch.tally/1`: `enabled, mode, strip, balance, recent[{ts,amount,why}], expedition, last{...}` (V `testdata/tally-paladin.json`) |
| `GET /api/currency` | event | currency | 404 when no currency (V `http_view.go:115-122`) |
| `GET /api/senses` | 0.5 | map, area-map | minimap and units (V `senses.go:354`) |
| `GET /api/orders/map?act=N` | 2 | zone-map | `OrdersMap` (V `http_view.go:111-114`; fixtures `testdata/ordersmap-*.json`) |
| `GET /api/zoneclear`, `/api/townplan`, `/api/repair` | 10, 5, 5 | zoneclear, town-plan, gear | V manifests |
| `GET /api/alerts?since=<seq>` | 5 | alerts-count, alerts feed | (V `alerts-feed.js:40`) |
| `GET /api/onboarding`, `/watch/onboarding.json`, `/watch/onboarding.js` | 3 | onboarding checklist | (V `shell.js:761`, `onboarding.js:148-162`) |
| `GET /api/palfeed`, `/stream`, `/shot.jpg` | n/a | video | game picture (V `panels/video/panel.js:214`) |
| `GET /api/whyline`, `/api/why?key=`, `/api/explain`, `/api/survival`, `/api/thoughts`, `/api/rules` | on demand | why sheet, thought cards | (V `ViewRoutes` `http_view.go:20-21`) |
| `GET /api/config` | once | everything | `{schema, answerBase, answerPort, fadeSec, frameUrl, palfeedUrl, build, currency}` (V `views.go:464-467`) |
| `GET /api/layout`, `GET /watch/layout.json`, `GET /watch/panels.json`, `GET /watch/layouts/{cockpit,stream}.json`, `GET /watch/nav.json` | once | shell | layout and panel manifests (section 1.9) |

Writes seen from Live: `POST /api/answer {thought, answer}`, `/api/confirm {thought, yes}`, `/api/revoke`, `/api/revoke-all {confirm}`, `/api/orders {kind, area, minutes, until, level, replace, approve}`, `/api/orders/cancel {id}` (V `http_answer.go:58-69`, `answerBody` lines 27-40). The `needs[].actions[]` of the glance reply say which write each button posts.

### 1.3 Vault (read) and its writes

| Endpoint | Method | Notes |
|---|---|---|
| `/api/vault?<query>` | GET | `watch.vault/1`; paged (`offset`, `limit`, default `PAGE` 60 in the page), filters and sort in the query (`toQuery` `vault-logic.js:18-42`, `parseVaultQuery`). gzip. 503 `{code:"off"}` when no desk (V `vaultapi.go:1051-1063`) |
| `/api/vault/item/<id>` | GET | one record with `tip`, `props`, and the per-record actions (`keep`, `reveal`, `sell`, `pin`...) as `{can, why}` pairs (V `vaultapi.go:1040-1046,1065-1086`) |
| `/api/vault/equip/<id>` | GET (polled while the sheet is open) | equip sheet data and order status (V `vaultapi.go:1087`) |
| `/api/vault/tabs`, `/api/vault/move`, `/api/vault/tidy` | POST | tab config, move with `ver`, tidy plan then run (V `vaultapi.go:53`, `vaultapi_tabs.go:218`, `vaultapi_tidy.go`) |
| `/api/vault/{pin,unpin,discard,keep,reveal,sell,sellquote,cancel,sellprompt,missed,equip,equip/cancel,carry,stow,revealgold,revealgold/cancel}` | POST | V `VaultPostRoutes` `vaultapi.go:53` and constants `:36-49` |
| `/api/vault/upgrade`, `/api/vault/downgrade`, `/api/ether` | POST, GET | wallet and vault tier (V `etherapi.go`, `funwire.go:1019-1020`) |
| `/api/vaultshop`, `/api/vaultcube`, `/api/vaultrecipes` | GET, POST | shop, cube, recipe pages (V `vaultshopapi.go:68`, `vaultcubeapi.go:81`, `vaultrecipesapi.go:60`) |
| `/api/inventory`, `/api/inventory/setpreview?id=`, `/api/hero/loadout`-family | GET, POST | the backpack and gear-set screens; polled every 4 s (V `inventory.js:321`) |

The `VaultView` top level (V `vaultapi.go:583-609`): `schema, mode (on|off), exists, hero, total, offset, limit, items[], capacity, upgrade, kinds[], types[], anomalies?, equip?, carry?, keep?, act?, autoTrim, missed?, marked?, tabs?`. Sub-blocks are additive and optional, so a client must tolerate absence of each.

Vault polling: `vault.js:320 poll()` (U cadence; the page also refetches after every POST).

### 1.4 Quest board / Journey

| Endpoint | Method | Notes |
|---|---|---|
| `/api/quests` | GET, poll 2 s | `watch.quests/1`: `enabled, difficulty, mode, modeActs, autoStart{available,note,delaySec}, offers[], quests[{id,title,act,state,auto,autoOk,chunks[{id,title,state,readiness?,auto,reason{code,text,remedy},action{verb,label},whyNot{},waitingFor?}]}]`, plus `next`, `hand`, `choice` blocks (V `testdata/quests/awaiting-paladin.json`, `questsapi.go`). Read by quest-board, quest-strip, quest-list, journey (V manifests) |
| `/api/quests/<quest>/{start,try,handin,cancel,retry,auto,choose,choose/cancel,choose/skip}` | POST | body `{chunk, confirm, on}`; `try` is the owner-only try-anyway start, refused in a measured run (V `questsapi.go:111-170`) |
| `/api/quests/mode` `{mode: train|idle|farm}`, `/api/quests/away/dismiss` | POST | V `questsapi.go:109-155` |
| `/api/questlog`, `/api/risk`, `/api/chronicle`, `/api/voice`, `/api/reveals`, `/api/unlocks/next` | GET | story and unlock context (V `funwire.go:743-896`) |

The page decides what happened from the NEXT GET, never from a POST reply (V comment `panels/quest-board/panel.js:3-6`). A native client must follow the same rule.

### 1.5 Orders

`GET /api/orders` (V `http_view.go:110`), `GET /api/commands` + `POST /api/commands`, `POST /api/commands/cancel` (orders panel, poll 2; V `commands.go`, `funwire.go:934,956-957`), `GET/POST /api/orderqueue`, `/api/orderloop`, `/api/difficulty/go`, `POST /api/answer|confirm|orders|orders/cancel` above. Fixtures: `testdata/orders.json`, `orderqueue-*.json`.

### 1.6 Settings, Automation, Characters, Pause, Updates

| Screen | Endpoints (V unless noted) |
|---|---|
| Settings and automation | `GET /api/automation` + `/watch/automation.json`, `POST /api/automation/...` (`automationapi.go:36-45`, `AutomationPostRoutes`); `GET/PUT /api/lootrules`, `/api/lootrules/export`, `/api/lootrules/shadow` (`lootrulesapi.go:63-72`); `GET/PUT /api/lootfilter`; `GET/POST /api/policy`, `/api/policy/preview` (`policysheet.go:844`); `GET/PUT /api/loadout` + `/api/loadout/{words,preview,advisor,survival}` (`loadoutapi.go:169-185`); `GET /api/playcap`, `POST /api/playcap/resume`; `GET/POST /api/pause`; `GET/POST /api/proposals`, `/api/pacts`, `/api/appetite`, `/api/goldfarm`, `/api/merc`; `/api/hero/points`, `/api/hero/build`, `/api/hero/autospend`, `/api/hero/respec`, `/api/plans?class=`, `/api/skills` (poll 5 s, `skills.js:335`) |
| Characters | `GET /api/characters`, `/api/characters/rules`; `POST /api/characters{,/switch,/delete,/restore}` (V `funwire.go:861-862,1024`, constants in `charactersapi.go`); `/api/setup/gamecheck` |
| Updates | `GET /api/update`, `/api/update/status` (poll 5 s `update.js:78`), `POST /api/update/settings` and the update answer routes (V `update.go:74-83`, `serve.go:134-173`) |
| Support, reset | `GET /api/support`, `POST /api/support/{bundle,send}`, `GET /api/support/{download,file}`; `GET/POST /api/reset` (V `funwire.go:830-836,1001-1005`) |
| Profiling | on-demand CPU profile routes on the answer listener (V `serve.go:185-192`, `pprofapi.go`) |

### 1.7 Layout editor

`GET /api/layout` returns `{source, body}` where `source != "default"` means a stored layout; `POST /api/layout` on the answer listener has its own gate because a layout file is larger than `maxBody` (V `http_answer.go:79-82`, `shell.js:305-318`). Presets are static files `/watch/layouts/cockpit.json`, `/watch/layouts/stream.json` (V `web/layouts/`). The editor itself is `layoutedit.js` (453 lines) and is not data.

### 1.8 Logs and timeline

`GET /api/log` (poll 3 s, `LogRoutes`, served by `LogHandler` which reads the other routes, V `serve.go:131-133`, `logtab.go:22`); `GET /api/journal?limit=&kind=` (limit 1 to 1000, default 200, V `http_view.go:101-107`); `GET /api/history`, `/api/history/export` (V `senses.go:367-375`); `GET /api/drops`; session export `sessionexport.go` (U route).

### 1.9 Manifests served as files

`/watch/panels.json` (panel list), `/watch/layout.json`, `/watch/nav.json`, `/watch/vault.json` (903 lines of UI strings with `{placeholder}` slots), `/watch/characters.json`, `/watch/onboarding.json`, `/watch/shell.json`, `/watch/automation.json` (V `web/*.json`, `vaultapi.go:1118`, `shell.js:954`). The string tables are data already and a native client can load them as is.

## 2. Logic that lives only in JavaScript (b)

Sizes are the line counts of the files or the cited range (V `wc -l`); "move" estimates are my judgement (U).

| # | Logic | Where | Lines | What a native client would have to rebuild | Plan |
|---|---|---|---|---|---|
| 1 | Item tooltip: coloured lines. Builds `{cls, title, lines:[{k,t}], badges}` from item fields: name colour class by quality (grey for ethereal/socketed plain), base damage and defense lines, durability and requirement lines, socket and ethereal notes, item level, sell price with exact-versus-floor wording, SELL/KEEP badges. The server already sends a game `tip[]` (title first) for items the bot read from the game and falls back otherwise | `web/inventory-tip.js:14-77` (`nameClass`, `build`), `121-200` (requirement rows, compare to worn item), `153-192` (`parseLine`, `compare`, `signed`) | 345 file, about 180 logic | Everything in `build` is a pure function of the item JSON | Go: `ItemTip{cls, title, lines[{kind,text}], badges[]}` on `/api/vault/item` and `/api/inventory` items. Colour is a role (`q-unique`, `k-prop`), the client maps role to colour from the shared tokens. Size M, 8 h |
| 2 | Vault tip view and quote glue: `toTipView` turns vault records into the tip's input; `needsQuote`, `quoteGold`, `mergeQuotes` decide when to ask the engine for a sell quote | `vault-logic.js:181-206,272-292` | about 60 | per-record rule "which records need `sellquote`" | Go: the item reply carries `quote{state: exact|floor|checking, gold}`. S, 3 h |
| 3 | Vault filters, query, sort, selection: `defaultFilters`, `toQuery`, `fromQuery`, `matches`, `sortItems` (new/old/quality/ilvl/value/name), `createSelection`, `activeCount` | `vault-logic.js:6-153` | 150 | The server already filters and pages from the query (V `parseVaultQuery`), so the client needs only `toQuery`. `matches` and `sortItems` are the client-side copy for the loaded page | Keep `toQuery` in the client spec (documented list of parameters); drop client sort by returning rows sorted by the requested `sort`. S, 2 h plus doc |
| 4 | Capacity banner and tab usage words: `capacityView`, `fullBanner`, `tabTitle`, `tabUsage`, `pickTab`, `when` (relative time) | `vault-logic.js:147-181,556-585` | about 110 | thresholds and phrasing | Go: `capacity.view{level, text}`, `tabs[].title/usage` strings; the page keeps only localisation through `vault.json` |
| 5 | Sell, reveal, identify-all, sell-all plans: which selected ids are eligible, what the confirm sheet says, the gold arithmetic (`revealPlan`, `sellPlan`, `sellWhy`, `sellLabel`, `identifyAllPlan`, `sellAllPlan`, `sellAllConfirm`, `sellAllChip`, `revealBarModel`, `shortWhy`, `grp`) | `vault-logic.js:225-306,336-444` | about 330 | The rules "an identified item has no reveal", "gold short by N", "exact price only for plain items" | Go: the server already returns per-record `{can, why}` for sell and reveal (V `vaultapi.go:1040-1046`). Add the aggregate plans `/api/vault/sellquote` already prices; return `plan{n, gold, label, confirmText, blockers[]}`. M, 12 h |
| 6 | Tidy preview wording: turns the server plan into lines "N items go to tab X" and the left-behind list. The server computes the plan and the version; the page only phrases it and asks a confirm | `vault-logic.js:362-380` (`tidyPlan`), `vault.js:1334-1368` (`openTidy`, `tidyGo`) | about 50 | the phrasing, and the `ver` round trip (`stale` code handling) | Go: reply carries `lines[]` and `leftNote`; the `ver` protocol stays. If Tidy becomes a single press (section 0 item 6) the preview code is deleted instead. S, 3 h |
| 7 | Equip, compare and merc-compare planning: `equipPlan`, `equipOneTap`, `equipTaps`, `comparePlan`, `equipWornWords`, `nextCompare` | `vault-logic.js:445-553` | about 110 | which slot the item goes to, how many taps, the compare rows | Go: part of `/api/vault/equip/<id>` reply (`sheet.slots[]` already there; add `taps`, `compare[]`). M, 6 h |
| 8 | Tab grid geometry: `cellAt`, `fitAt`, `moveBody`, `moveWhy`, `neighbour`, `reorder` | `vault-logic.js:586-653` | 70 | hit-testing and drop validity of the footprint grid; the server re-validates every move (`ver`, typed refusals) | Client-side by nature (pointer maths). Specify in the contract text, keep as client code. 0 server hours |
| 9 | Orders strip model: `ordersModel`, `orderModel`, `ordersAgo`, `orderWhy` | `vault-logic.js:311-323,654-686` | about 50 | the labels and relative times of the vault's order rows | Go: rows carry `label`, `ageText` or an `at` timestamp. S, 2 h |
| 10 | Quest board and Journey: all state words, the button each state offers, hand-in read-back, caption, strip model, "no quest" text, boss line, board model, settle logic, pay and award text, levels and minutes phrases | `panels/quest-board/panel.js:19-317` (317), `panels/journey/panel.js` (283), `panels/quest-strip/panel.js` (121), glue to `choice.js` | about 720 total, about 450 logic | The state machine over `quests[].state` and `chunks[].state`, `humanize`, `stepText`, `levelsText`, `secondsText`, `timeText`, `minutesText`, `paysText`, `awardText`, `modeLine`, `captionOf`, `stripModel`, `settle`, `boardModel`, `bossLine`; plus the local "handing" state across polls | Go `QuestBoardView` next to `QuestsView`: `strip{text, tone}`, `board[]{act, quests[]{title, state, word, buttons[{verb,label,enabled,why}], chunks[]}}`, `caption`, `boss`. The hand-in read-back (`shared.handing`, 6 min stale rule `panel.js:15`) stays client state but its rules move to the contract. L, 12 h |
| 11 | Item choice (imbue, socket quest services): titles, button words, hints, candidate sort, the pick/confirm/skip flow | `panels/quest-board/choice.js:31-309` | 309 | text tables `TITLE`, `BUTTON`, `lineOf`, `hintText`, `statusLine`, `sortCands` | Go: `choice{title, button, line, status, candidates[sorted]}`. M, 5 h (inside card of row 10 or its own) |
| 12 | Number and time formatting: thousands separators (`grp`, three copies), `toLocaleString('en-US')` in 8 places, `toLocaleTimeString`, relative times (`when`, `ago`), `{placeholder}` substitution (`f2`/`fmt`, five copies) | `vault-logic.js:306-307`, `vault.js:17`, `vault-shop.js:10`, `hero-*/panel.js`, `panels/log/panel.js:10-11`, `loadoutpanels.js:147`, `settings.js:168` | about 40 spread | Format rules for numbers, gold, durations, clock times | Contract: numbers are JSON numbers, times are RFC 3339 UTC (already `found`, `ts`), durations are seconds; each client formats. Server sends display strings only where a rule is phrasing (rows 4, 5, 10). U: add a one-page "formatting" section; 0 server hours |
| 13 | Layout and panel manifests: placement planner, breakpoints, fit, panel scheduler (above); layout editor | `shell.js:240-460` (scheduler, layout selection), `layout.js` 376, `layoutedit.js` 453, `nav.js` 319 | 1,500 | The layout file is data (`watch.layout/1`) and a native shell reads it directly. The planner (`layout.js`) is the layout engine itself and is a client concern | Keep as is: serve the files, promise additive changes (section 5). 0 server hours; native shell work is client scope |
| 14 | Settings, characters, points/skills/loadout, lootrules pages: option words, validation hints, what each knob shows | `settings.js` 253, `characters.js` 782, `loadout*.js`, `points.js`, `skills.js` 336, `lootrulesui.js` 320 | about 2,300 | Mostly forms over JSON that already carries labels (`/api/automation`, `/api/policy`, `/api/loadout/words`); `characters.js` has the class table and name rule fetched from `/api/characters/rules` (V `funwire.go:862`) | Not in the first slice. Audit when a screen is scheduled; most need little server work (`/api/loadout/words`, `/api/characters/rules` are already the server-side string tables) |

Total decision logic that should move for the first slice (rows 1 to 7, 9 to 11): about 1,350 JS lines becoming about 700 lines of Go plus tests (U, estimate at 0.5 Go line per JS line from the existing `glance` port, V precedent `glance.go`).

The JS tests that guard this logic run under node: `testdata/vault_tip.mjs`, `vault_logic.mjs`, `vault_tidy.mjs`, `vault_sell*.mjs`, `questui/`, `itemtip/tip_dom.js` (V directory listing). Each moved rule gets its test ported to a Go table test using the same fixtures, so the JS and Go outputs can be diffed during the migration.

## 3. Auth and token model today (c)

| Question | Answer | Evidence |
|---|---|---|
| How does the owner log in? | The bot prints or the setup wizard shows `/watch?t=<token>` (`d2bot play`, `d2dsetup`). The first request with `?t=` or `?token=` sets the `d2dview` cookie (HttpOnly, SameSite=Lax, 30 days) and a page load is redirected to the clean URL so the token leaves the address bar and the Referer | V `serve.go:207-285` (tokenGate), `cmd/didlebundle/plan.go:264-271`, `cmd/d2dsetup/main.go:90` |
| Cookie or query? | Both. Query on the first load, cookie afterwards. A wrong query token never becomes a cookie | V `serve.go:224-228,246-249` |
| Header? | Yes on the viewer: `Authorization: Bearer <token>` is read before the cookie. Yes on the answer listener: `tokenOK` reads Bearer, then the cookie | V `serve.go:237-238`, `http_answer.go:123-134` |
| Passcode mode | When the wizard chose a passcode (`access.json`), the viewer needs a session cookie from a `/login` form POST; there is no bearer path and no JSON login; unauthenticated API calls get 401 text, page loads redirect to `/login`. The answer listener needs the same cookie. In passcode mode a bare Bearer token is ignored on the viewer (`token` is only consulted when the record kind is not passcode) | V `gate.go:35-95` |
| Login CSRF | `/login` POST goes through `access.SameOrigin` (Sec-Fetch-Site, then Origin, then Referer; no headers at all passes, "curl, native clients") | V `gate.go:133`, `docs/watch-origin.md` |
| CORS and Origin | Answer listener only. A request with an `Origin` outside the allowed list (default: the viewer's port on `localhost` and `127.0.0.1`, or `--watch-origin`) is refused 403; a request with no `Origin` passes. The viewer sets no CORS headers (GET, same origin) | V `http_answer.go:72-93`, `serve.go:27-44` |
| How does a non-browser client authenticate today? | Token mode: `Authorization: Bearer <token>` on both listeners, no Origin. Works now (U: not exercised by me against a live bot; read from code). Passcode mode: cannot, without scraping the login form | V as above |
| Loopback bind | Default `127.0.0.1:8891` (viewer) and `:8892` (answer). Without a token or passcode record a non-loopback bind is refused at startup | V `ladder.go:144-145,179`, `serve.go:75-78` |
| Does remote access exist? | Yes, as an owner choice, not a product: bind a non-loopback address with a token or passcode and open the same page from a phone or another PC; the stream view (`/stream`, `/shot.jpg`, `/stream.pfeed`) is on the same viewer. There is no relay, TLS or account system in the bot: transport security is whatever the operator puts in front (U: `docs/watch.md` names the worker-host case; I did not find a TLS option in `ServeOptions`) | V `serve.go:50-62`, `docs/watch.md:4-6` |
| Rate limiting | Passcode login has a failed-login limiter keyed by peer address, proxy headers not trusted. Token mode has none (a 256-bit random token needs none) | V `gate.go:17-30` (Limiter), U strength of token (the file token is "random", length not checked) |

What the native client needs (change 2, sharpened):
1. Make the existing Bearer path work in passcode mode too: either a client token minted by the wizard next to the passcode or `POST /api/session` taking the passcode and returning a bearer token. Today passcode mode locks native clients out (V `gate.go:62-70`).
2. A per-client, revocable token with scope `read` or `read+write`, stored beside `access.json`, so a leaked client does not equal the owner login. Today there is exactly one token (V `ServeOptions.Token`).
3. Document the token handoff for a launcher that spawns the client: pass the address and token through an environment variable or inherited descriptor, never argv, as the standalone plan already states (V `standalone-native-ui-plan` section on login, line 127).
4. Keep rejecting browser cross-origin writes; the "no Origin passes" rule stays because native clients send none. This means a bearer token must never be accepted from `Cookie` alone for a cross-site browser: it is not, because the cookie check sits behind the Origin check (V `http_answer.go:93`).

## 4. Proposed v1 contract for the first native slice (d)

Slice: Live (hero, glance, orders read, event stream), Vault read (list, item, capacity), Quest board (read plus the verbs). Writes are listed because the slice needs them, but the schemas below are for the reads.

### 4.1 Versioning and naming

- Keep the existing per-reply `schema` string as the version marker (`watch.hero/1`). It is what the compat promise already names (V `docs/ui-design-system.md` section 0, rule 5). A native-only reshaping gets a new name, for example `watch.vault.view/1`, on a new route, never an edit of the old one.
- Do not use `/api/v1/...`: that prefix belongs to `internal/api` (V `internal/api/api.go:21`). Proposal: mirror existing routes under a client prefix only when the shape differs, `GET /api/c1/<name>` ("client contract 1"), and serve the unchanged routes as they are for everything that is already stable. First slice routes:

| Route | Status | Schema |
|---|---|---|
| `GET /api/config` | exists, add `contract: "watch.contract/1"` field | `watch.config/1` |
| `GET /api/events` | exists; extend (section 4.4) | `watch.event/1` |
| `GET /api/hero` | exists | `watch.hero/1` |
| `GET /api/glance` | exists | `watch.glance/1` (U: the schema string is not yet in the reply; add) |
| `GET /api/vault` | exists | `watch.vault/1` plus `view` blocks below |
| `GET /api/vault/item/<id>` | exists, add `tipView` | `watch.vault.item/1` |
| `GET /api/quests` | exists, add `board` view model | `watch.quests/1` |
| `POST /api/quests/<quest>/<verb>`, `POST /api/quests/mode` | exist | `watch.reply/1` |
| `POST /api/vault/{keep,sell,reveal,tidy,...}` | exist | `watch.reply/1` |
| `POST /api/session` | new (section 3) | `watch.session/1` |

### 4.2 JSON Schemas (text only, draft 2020-12, additive-friendly)

Rule for all: `additionalProperties: true` on every object (clients ignore unknown fields; this is the compat rule 2), `required` lists only what exists today.

`watch.event/1` (extended, section 4.4):

```json
{ "$id": "watch.event/1", "type": "object",
  "required": ["schema", "seq"],
  "properties": {
    "schema": { "const": "watch.event/1" },
    "seq": { "type": "integer", "minimum": 0 },
    "topics": { "type": "array", "items": { "enum": ["hero","glance","quests","vault","orders","alerts","layout"] } }
  } }
```

`watch.hero/1` (fields from `hero.go:26-59`; the first 19 are frozen by `compat/hero-v1.txt`):

```json
{ "$id": "watch.hero/1", "type": "object",
  "required": ["schema","known","life","maxLife","mana","maxMana","xp","xpLevel","xpNext","xpPct","gold","stashGold","state","stateLabel","activity","goal","queue","why","stats"],
  "properties": {
    "schema": { "const": "watch.hero/1" },
    "known": { "type": "boolean" },
    "name": { "type": "string" }, "class": { "type": "string" },
    "level": { "type": "integer" }, "difficulty": { "type": "string" }, "area": { "type": "string" },
    "life": { "type": "integer" }, "maxLife": { "type": "integer" },
    "mana": { "type": "integer" }, "maxMana": { "type": "integer" },
    "xp": { "type": "integer" }, "xpLevel": { "type": "integer" }, "xpNext": { "type": "integer" },
    "xpPct": { "type": ["number","null"] }, "xpPerHour": { "type": ["number","null"] },
    "gold": { "type": ["integer","null"] }, "stashGold": { "type": ["integer","null"] },
    "state": { "type": "string" }, "stateLabel": { "type": "string" }, "activity": { "type": "string" },
    "goal": { "type": ["object","null"] }, "queue": { "type": ["array","null"], "items": { "type": "string" } },
    "why": { "type": "object" }, "stats": { "type": ["object","null"] },
    "explored": { "type": "object" }, "ether": { "type": "string" }, "plan": { "type": "object" }
  } }
```

`watch.glance/1` (the needs list with its write buttons; shape from `testdata/glance/view-needs-paladin.json`):

```json
{ "$id": "watch.glance/1", "type": "object", "required": ["health","needs"],
  "properties": {
    "health": { "type": "object",
      "additionalProperties": { "type": "object", "required": ["light","word"],
        "properties": { "light": { "enum": ["ok","warn","danger","unknown"] }, "word": {"type":"string"}, "detail": {"type":"string"} } } },
    "needs": { "type": "array", "items": { "type": "object", "required": ["id","kind","sev","text"],
      "properties": { "id": {"type":"string"}, "kind": {"type":"string"}, "sev": {"enum":["info","warn","danger"]},
        "text": {"type":"string"}, "sub": {"type":"string"},
        "actions": { "type":"array", "items": { "type":"object", "required":["label","post"],
          "properties": { "label":{"type":"string"}, "post":{"type":"string"}, "body":{"type":"object"} } } } } } } } }
```

(`sev` values: `danger` in the fixture, `info` set at `glance.go:433`, `warn` from the statusline fixture names; U: confirm the full enum against `glance.go` when the card is built.)

`watch.vault/1` (list; the first slice reads these, the remaining blocks are optional):

```json
{ "$id": "watch.vault/1", "type": "object",
  "required": ["schema","mode","exists","total","offset","limit","items","capacity","upgrade","autoTrim"],
  "properties": {
    "schema": { "const": "watch.vault/1" },
    "mode": { "enum": ["on","off"] }, "exists": {"type":"boolean"}, "hero": {"type":"string"},
    "total": {"type":"integer"}, "offset": {"type":"integer"}, "limit": {"type":"integer"},
    "items": { "type":"array", "items": { "$ref": "#/$defs/vaultItem" } },
    "capacity": { "type":"object", "properties": { "count":{"type":"integer"}, "capacity":{"type":"integer"}, "level":{"enum":["ok","warn","full"]}, "view": {"$ref":"#/$defs/textTone"} } },
    "tabs": { "type":"object" }, "act": {"type":"object"}, "keep": {"type":"object"},
    "missed": {"type":"object"}, "marked": {"type":"object"}, "autoTrim": {"type":"boolean"}
  },
  "$defs": {
    "textTone": { "type":"object", "required":["text"], "properties": { "text":{"type":"string"}, "tone":{"enum":["info","good","warn","bad"]} } },
    "vaultItem": { "type":"object", "required":["id"],
      "properties": { "id":{"type":"string"}, "name":{"type":"string"}, "quality":{"type":"string"},
        "identified":{"type":"boolean"}, "ilvl":{"type":"integer"}, "found":{"type":"string","format":"date-time"},
        "state":{"type":"string"}, "tipView": { "$ref":"#/$defs/tipView" } } },
    "tipView": { "type":"object", "required":["title","cls","lines"],
      "properties": { "title":{"type":"string"}, "cls":{"type":"string"},
        "lines": { "type":"array", "items": { "type":"object", "required":["k","t"],
          "properties": { "k": {"enum":["type","base","req","prop","eth","sock","meta","note","bad"]}, "t":{"type":"string"} } } },
        "badges": { "type":"array", "items":{"type":"string"} } } }
  } }
```

The `tipView` kinds come straight from `inventory-tip.js:27-77`. Field names of `vaultItem` beyond `id` are U until the card diffs them against `VaultItem` (`vaultapi.go`, not fully read); the schema is to be generated from the Go struct, not typed by hand (section 4.3).

`watch.quests/1` (read from `testdata/quests/awaiting-paladin.json`):

```json
{ "$id": "watch.quests/1", "type": "object", "required": ["schema","enabled","mode","quests"],
  "properties": {
    "schema": { "const": "watch.quests/1" }, "enabled": {"type":"boolean"},
    "difficulty": {"type":"string"}, "mode": {"enum":["train","idle","farm"]}, "modeActs": {"type":"boolean"},
    "autoStart": { "type":"object", "properties": { "available":{"type":"boolean"}, "note":{"type":"string"}, "delaySec":{"type":"integer"} } },
    "offers": { "type":"array", "items": { "type":"object", "required":["quest","chunk","startable"],
      "properties": { "quest":{"type":"string"}, "chunk":{"type":"string"}, "title":{"type":"string"}, "act":{"type":"integer"},
        "risk":{"type":"string"}, "readiness":{"enum":["safe","risky","too_hard"]}, "startable":{"type":"boolean"}, "why":{"type":"string"} } } },
    "quests": { "type":"array", "items": { "type":"object", "required":["id","title","act","state","chunks"],
      "properties": { "id":{"type":"string"}, "title":{"type":"string"}, "act":{"type":"integer"},
        "state":{"enum":["available","ready","accepted","in_progress","awaiting_handin","blocked","done"]},
        "chunks": { "type":"array", "items": { "type":"object", "required":["id","state"],
          "properties": { "id":{"type":"string"}, "title":{"type":"string"}, "state":{"type":"string"},
            "reason": { "type":"object", "properties": { "code":{"type":"string"}, "text":{"type":"string"}, "remedy":{"enum":["player","wait","bot"]} } },
            "action": { "type":"object", "properties": { "verb":{"type":"string"}, "label":{"type":"string"} } } } } } } } },
    "board": { "$ref": "#/$defs/questBoard" }
  } }
```

`state` values are the ones seen in the fixture and the page's `NOW` map (`panel.js:16`: accepted, in_progress, awaiting_handin, blocked) plus available, ready; `done` and the `remedy` values are U until diffed against `internal/questboard` (not read).

`questBoard` (new, section 2 row 10): `{strip:{text,tone}, caption:string, boss:{text}|null, acts:[{act:int, name:string, quests:[{id,title,word,buttons:[{verb,label,enabled,why?}],chunks:[...]}]}]}`; designed in its own card.

### 4.3 Fixtures plan (existing goldens)

- Reuse, do not re-record: `testdata/glance/view-*.json` (12 files, both classes), `testdata/quests/*.json`, `tally-*.json`, `orders.json`, `orderqueue-*.json`, `ordersmap-*.json`, `itemtip/tip_view.json`, `merc_view_*.json`, `thoughts.json`, `uptime.json`, `skills_*.json`, `testdata/compat/hero-v1.txt` (V directory listing). Add `contract/` fixtures only where none exists: `/api/vault` (list, with tabs on and off), `/api/vault/item/<id>`, `/api/hero` (V: no checked-in JSON of the full reply, only the field list), `/api/config`, `/api/events` transcript.
- Capture by a Go test, not by hand: a `TestContractFixtures` that builds the real handlers over the existing test desks, GETs each route, and writes or compares `testdata/contract/<route>-<class>.json` (golden with an `-update` flag like `golden_test.go`, V `golden_test.go:80` shows the pattern).
- Generate the JSON Schemas from the Go types (one tiny generator, stdlib `reflect`, U effort in card C1), commit them under `docs/contracts/watch-api/` when the card is built; a test validates every fixture against its schema and fails when a schema drops a required field (the compat rule "fields are only added").
- Native clients consume the same `testdata/contract` directory as their offline fixtures; this is the toolkit-independent part and the thing both a Flutter and a Gio client can test against before a bot runs.
- Run the 12 node tests listed in section 2 against the new Go view models by feeding both the same fixtures during migration (diff the produced lines).

### 4.4 SSE: add topics and, optionally, payloads

Today a `change` carries only `seq` (section 1.1). A native client polls every URL on every change, like the browser. Proposal, additive: a `topics` array on `change` (which desks moved), keep `seq`; payload push stays out of v1. Old clients ignore `topics` (compat). Cost: one place per desk that bumps the Hub sequence (U: needs the producer trace not done here).

## 5. Compatibility with the UI compat promise (e)

The promise (V `docs/ui-design-system.md` section 0): layout manifest `watch.layout/N`, panel manifest `watch.panel/N`, endpoints versioned by their `schema` field, token names. Rule 5: no endpoint shape change without a schema bump, fields only added.

| Proposal | Compatible? |
|---|---|
| Add `tipView`, `board`, `quote`, `capacity.view` fields to existing replies | Yes: additive fields. The web UI ignores them and keeps its own logic until it is switched over |
| Switch the web UI to the Go view models | Allowed (compat is about shapes, not about who computes), but it is the risky step: both UIs then share one implementation and the node tests become integration tests. Do it per panel, behind the same fixtures |
| New `/api/session` | New route, no conflict |
| New `contract` field in `/api/config`, `topics` in `change` | Additive |
| Native client reading `watch.layout/1` and `watch.panel/1` | The landscape and standalone plans already say layout JSON maps to native, with a registry from panel id to renderer and a placeholder for unknown ids (V standalone plan section 3.4). Panel manifests also name `panel.js`/`panel.css` implicitly; those stay web-only |
| Rename or remove anything | No. Nothing here needs it |
| One gap | Rule 5 names `schema` strings but `/api/glance` and several answers carry none (U: glance schema string not found in the fixture). Adding one is additive; do it in the first card |

The promise needs one new row for the native client (proposal for the coordinator, not edited here, `docs/ui-design-system.md` is not in `owns`): "the `testdata/contract` fixtures and the schemas generated from them are the contract; a PR that changes a fixture other than by adding fields fails CI".

## 6. Effort, server side (f)

Agent-hours (U, estimates; one agent = about 60 to 90 minutes of work per PR per `rules-short.md`, so most rows are 2 to 6 PRs). All cards own paths under `internal/watch` unless noted and are hash-neutral for the config hash, not for the ship digest.

| Card | Title | Owns | Acceptance | Hours |
|---|---|---|---|---|
| C1 | `contractfix`: contract fixtures and schema generator | `internal/watch/contract_test.go`, `internal/watch/testdata/contract/`, `docs/contracts/watch-api/` | every first-slice route has a golden per class; schemas generated from Go types; a test validates fixtures; `watch.glance/1` and `watch.config/1` schema strings added | 14 |
| C2 | `clienttoken`: client credential and passcode bearer path | `internal/watch/gate.go`, `internal/watch/session.go` (new), `internal/access/` | bearer works in passcode mode; per-client token with scope and revoke; `POST /api/session`; tests for no-Origin write, cross-origin refusal, wrong scope; docs line in `docs/watch.md` (named in `owns`) | 8 |
| C3 | `vmtip`: item tooltip view model | `internal/watch/tipview.go`, `vaultapi.go` (edit), `invapi.go` (edit), `internal/watch/web/inventory-tip.js` (optional switch) | `tipView` on vault and inventory items; port of `testdata/vault_tip.mjs` and `itemtip/*` cases to Go; JS unchanged or switched with node tests green | 10 |
| C4 | `vmvault`: vault view models (capacity words, sell and reveal plans, tidy lines, equip taps, order rows, quote state) | `internal/watch/vaultview.go`, `vaultapi*.go` | rows 2, 4, 5, 6, 7, 9 of section 2 on the wire; node tests for the same cases ported; no change to existing fields | 22 |
| C5 | `vmquests`: quest board view model and choice words | `internal/watch/questsview.go`, `questsapi.go`, `internal/questboard` only if its owner allows (U: check `owns`) | `board` and `choice` blocks; fixtures `testdata/quests/*` extended; strip and boss line match `panel.js` outputs on every fixture | 14 |
| C6 | `eventtopics`: SSE topics | `internal/watch/http_view.go`, producer call sites | `change` carries `topics`; old clients unaffected; test of the stream transcript | 4 |
| C7 | `fmtcontract`: formatting and time conventions section in the API doc | `docs/contracts/watch-api/formatting.md` | numbers, gold, durations, RFC 3339 times, locale rules written and cited | 2 |

Server total: about 74 agent-hours for the first slice (U), plus later slices (Orders, Settings, Characters, Logs) of roughly 8 to 16 hours each. The landscape report's 3 to 5 agent-weeks for the whole port is consistent with this (V landscape section 4; its weeks are not defined, so I do not convert them).

The web UI can switch to each view model afterward at about 2 to 4 hours per panel (U), deleting the JS copies. That step is optional for the bake-off and is where the "improves the web UI too" claim is cashed.

## 7. What can be done before the toolkit decision, and when (g)

All of C1 to C7 is toolkit-independent: no client code, no new dependency, standard library only (V `go.mod` has no `require`, per the landscape report). They can start now.

Identity and gates (V `docs/process/ship-digest.md`):
- Config hash (`effcfg --app`): unchanged, because no knob or plan table moves. Safe to merge at any time.
- Ship digest: changes with every one of these cards, because `internal/watch` is in the digest roots. The digest is report-only in 0.1.8 and flips to blocking for 0.1.9 (owner decision recorded in that doc). So: land C1 to C6 in 0.1.8 while it only warns; after the flip, each such merge invalidates the digest-matched soak evidence and costs a re-soak.
- The digest lines `release/gates.json` records are per release; a view-model PR is a normal "shipped path changed" entry in `--digest-diff`, not a hazard in itself.

Order (each item independent of the toolkit):
1. C1 first: it fixes the contract the others fill in, and the fixtures also let the bake-off spikes (Flutter, Slint, Gio) run against recorded replies without a bot (this is the fastest unblocker for the bake-off, 14 h).
2. C2 in parallel (separate files from C1; a spike client needs a token path in passcode mode only if the owner uses a passcode).
3. C3 then C4 (vault) and C5 (quests), one agent each, no overlap in files except `vaultapi.go` between C3 and C4: run C3 before C4 or give both to one agent (rule 2 of `rules-short.md`, one owner per shared file per wave).
4. C6 and C7 last; small.

Risks to name:
- Moving decision logic is a behaviour change of what the owner sees in the web UI if the JS is switched over. Keep the JS until the Go output matches on every fixture, then delete.
- A single-press Tidy (brief) would delete part of row 6; coordinate with whoever owns that change before C4.
- `docs/ui-design-system.md` and `docs/contracts/` additions need `allow-adr`-style owners; this doc names a new directory `docs/contracts/watch-api/` only as a proposal.

## 8. Open questions

1. Is the Tidy single-press change on a branch? The doc and `vaultapi_tidy.go` on main still have two steps (section 0 item 6).
2. Should native clients get push payloads on SSE (section 4.4) or is poll-on-change fine? The browser works that way today and the cost is request fan-out on loopback.
3. Is a per-client token wanted at all, or does the launcher hand the owner token to its trusted child (standalone plan)? C2 can be reduced to "bearer in passcode mode" (about 3 hours) if the second.
4. Did the doc miss routes? The inventory is from the Go mux registrations and the web fetch calls (V), but 8 files with `m.Handle` over route slices (`HeroRoute`-style constants in `funwire.go`) were listed by name, not by reading each handler; confirm against a generated route table when C1 builds one (a `go test` that walks the mux is the right source, U).
