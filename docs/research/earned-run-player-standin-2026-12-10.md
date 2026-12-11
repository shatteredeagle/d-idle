# Earned-run player stand-in: design (card standin, TASK-50200)

> status: design, 2026-12-10, docs only. Tags: V = read in this tree (origin/main `59b9dfc49`) with file:line, S = secondary (another branch's doc, cited by name), U = unverified or estimate. Context: the first honest earned Paladin runs went broke at clvl 18 (docs/probes/m4-act2-andariel-stall-2026-12-10.md, branch agent/andystall; root cause: docs/research/earned-hero-broke-2026-12-10.md on agent/brokehero, not read, still running). This design does not wait for that diagnosis and does not assume it.

## 0. Summary

1. ADR 0036 item 7 already decides the policy: lab, soak, verification and Earned runs "put automation in the player's seat (auto-equip by the gear score, scripted taps) and never park"; the stand-in is "a median, competent player" and its pace is "neither a ceiling nor a floor" (V `docs/adr/0036-idle-vs-play-balance.md` item 7). The tapper today covers only two of the player-owned families: quest taps and playcap resume (V `cmd/d2scenario/tap.go:19-23,594-600`).
2. Player-owned families of ADR 0036 item 2: gear choices, quest Start, farm route, every vault-item action (keep, sell, identify, discard, cube), merc hire and gambling (Orders) (V ADR item 2). Gear is already covered for Earned by the bot's own scored equip (`resource.gearDecisions`, `leveler.gearScore`; V `docs/process/run-labels.md` section 1, Earned row). The uncovered families are vault actions, merc hire and shop buys.
3. The one dashboard row that is both live and plausibly the broke-hero lever: the glance need `vault:sellprompt` ("Short by N gold for repairs and supplies: sell M vault items (about G gold)?", buttons "Sell them" posting `/api/vault/sell` with `{ids, confirm:true, ack:true}` and "Not now") (V `cmd/d2bot/vaultkeep.go:255-270`). No tapper answers it. Whether it explains the clvl 18 stall is U (diagnosis pending).
4. Recommendation: add a declarative `tap` block per scenario row with three action classes (Section 3), implement the earned-neutral class first (about 10 agent-hours), and require an owner decision before any strategy-class tap (merc hire, shop buys, route choice) runs in a row that carries the Earned label.

## 1. Inventory of player-owned actions (a)

Routes are from the route table (S `internal/watch/testdata/routes.tsv` on agent/w-routetable, 255 rows, `answer` listener, token auth) and the apiinv inventory (V `docs/research/native-client-api-inventory-2026-12-10.md` sections 1.2 to 1.6, in this tree). The "needs-you row" column is the glance `needs[]` entry that announces it; I could only find these needs producers in `cmd/d2bot` (V grep `GlanceNeed{ID` in `cmd/d2bot/*.go`): `farmreset:off`, `journey:blocked`, `paused-for`, `playcap:parked|soon`, `stuck`, `vault:keep`, `vault:sellprompt`, `points`, and the generic `thought:N` question rows (`internal/watch/glance_questions.go:38`). A row marked "none" means I found no needs entry, so the player discovers it by opening the screen (U: not every producer traced).

| # | Action (ADR 0036 item) | Route and body | Needs-you row that announces it | Tapper today |
|---|---|---|---|---|
| 1 | Quest Start (2) | `POST /api/quests/<quest>/start {chunk}` (V `tap.go:232-248`, `questsapi.go:111-170` per apiinv 1.4) | board offer; `journey:blocked` (V `glancewire_blocked.go:38`) when stuck | yes (`Step`) |
| 2 | Quest hand-in (2) | `POST /api/quests/<quest>/handin {chunk}` | board `awaiting` | yes |
| 3 | Quest Stop and Try again (parked chunk) | `/api/quests/<quest>/cancel`, `/retry`, `/try {confirm}` | `journey:blocked` | yes (`stopParked`, `retryEvery`, `try`; V `tap.go:193-208`) |
| 4 | Playcap Resume (6) | `POST /api/playcap/resume` | `playcap:parked` "Parked: waiting for you" (V `playcapwire.go:106-115`) | yes (`Resume`, `RunResume`; V `tap.go:594-639`, env `D2SCEN_PLAYCAP_RESUME_S`, default 600 s) |
| 5 | Vault sell on a short-gold prompt (2, 8) | `POST /api/vault/sell {ids, confirm:true, ack:true}` or `POST /api/vault/sellprompt {dismiss:true}` (V `vaultkeep.go:262-269`, `vaultapi.go:35,41`) | `vault:sellprompt` (V as above) | NO |
| 6 | Vault keep of queued items (2) | none to tap: the `vault:keep` row is information ("items stay queued ... arrive at the next town visit once there is room"); keep itself is `POST /api/vault/keep {ids}` (V `vaultkeep.go:255-257`, `vaultapi.go:33`) | `vault:keep` | NO |
| 7 | Vault sell by choice, sell-all, `sellquote` (2) | `POST /api/vault/sell`, `/api/vault/sellquote` (read-only quote) (V `vaultapi.go:35,42`) | none (player-initiated) | NO |
| 8 | Identify, reveal (2) | `POST /api/vault/reveal`, `/api/vault/revealgold`, `/api/inventory/identify`, `/api/inventory/buyid` (S routes.tsv; V apiinv 1.3) | none | NO |
| 9 | Discard, pin, unpin, tidy, move (2) | `/api/vault/{discard,pin,unpin,tidy,move}` (V `vaultapi.go:33-37`; tidy is plan then `{ver, confirm}` per apiinv section 0 item 6) | none | NO |
| 10 | Equip, unequip, gear sets (2) | `/api/vault/equip`, `/api/inventory/{equip,unequip,sets/apply}` (V `vaultapi.go:38`; S routes.tsv) | none | NO; Earned relies on the bot's scored equip instead (V run-labels.md section 1) |
| 11 | Cube (2) | `/api/vaultcube` POST (V apiinv 1.3; shape U) | none | NO |
| 12 | Merc hire (2: "A paid merc hire ... Orders") | an Order: `POST /api/orders {kind,...}` or `/api/commands` (V apiinv 1.5 lists the routes; whether a hire kind exists is U, I found no hire route in routes.tsv: only `/api/merc/cancel`, `/api/merc/revive`) | the `Merc` health light (V `glance.go:110`, `glancewire.go:83-85`: alive, dead, none); `journey:blocked` text "no mercenary yet" appears in a test (V `glancewire_blocked_test.go:12`) | NO |
| 13 | Merc revive | `POST /api/merc/revive` (S routes.tsv) | merc light "dead" | NO |
| 14 | Gamble, shop buys (2) | `/api/vaultshop` POST, `/api/inventory/buyid` (V apiinv 1.3; body U) | none | NO |
| 15 | Farm route / Order "grind zone X" (2, 3, 4) | `POST /api/orders`, `/api/orderqueue`, `/api/orderloop`, `/api/difficulty/go` (V apiinv 1.5) | none | NO |
| 16 | Stat and skill points | automatic per ADR item 1 (autospend default On); `points` need is informational (V `pointswire.go:223`) | `points` | n/a (bot) |
| 17 | Repair request, recall, pause | `/api/repair/request`, `/api/recall`, `/api/pause` (S routes.tsv) | `paused-for` | n/a: not in ADR item 2 (upkeep is automatic) |
| 18 | Free-form questions (`thought:N`) | `POST /api/answer {thought, answer}`, `/api/confirm {thought, yes}` (V apiinv 1.2, `http_answer.go:58-69`) | `thought:N` kind `question` | NO (lab runs answer questions through other means: U) |

Open: the exact need row for a missing merc, and whether any hire route exists, must be read from `cmd/d2bot` merc wiring before the hire card starts (U).

## 2. Legal stand-in policy per action in a MEASURED earned run (b)

Rules that bind (V): AGENTS.md CRUTCH RULE (in a measured run "the bot acts only through the real input channel and nothing writes gameplay state ... after the run starts"; setup writes only before, declared); run-labels.md section 1 (Earned = clean, fresh hero or EARNED-chain save, no premade item set, items only from play, scored equip on; `writes after start: 0` observed); ADR 0036 item 7 (scripted taps are the sanctioned stand-in).

**A dashboard POST is not a memory write.** The tapper authenticates with the watch token and calls the same answer routes a human's browser calls (V `tap.go:232-248`, header `Authorization: Bearer`). It writes no game memory, so `d2cheat ledger --since-run` stays at `writes after start: 0` and the label computation (`RunLabelOf`) is untouched. That is how the existing quest and Resume taps already coexist with an Earned label (V run-labels.md; the `earnedrows_test.go` file in `cmd/d2scenario` exists, content not read, U).

Classification, using the user's two words:

| Class | Meaning | Actions | Policy for an Earned row |
|---|---|---|---|
| earned-neutral | Accepts exactly what the bot or the board already offered. The stand-in chooses nothing and spends nothing the bot did not propose. | #1 to #4 (today), #5 "Sell them" on `vault:sellprompt` (the offer lists ids and gold; the player's only decision is yes), `vault:sellprompt` "Not now", #13 merc revive if the bot's own revive desk offers it, #18 yes on a confirm question the bot asks | Allowed with no owner decision beyond ADR 0036 item 7. Each tap is logged (Section 3). |
| earned-neutral with a guard | Same, but the amount can hurt the hero | #5 when the offer would sell an item the bot's kit or loadout still wants; #4 is bounded by the playcap value | Allowed only with the safety rules of Section 3.3. |
| strategy | The stand-in picks what to buy, hire, keep, identify or where to farm | #6 to #11 (player-chosen vault work), #12 merc hire (which merc, when), #14 shop and gamble buys, #15 farm route and orders | NOT allowed in an Earned-labelled row until the owner decides; a run that uses them is reported as "Earned, scripted strategy: <list>" (never silently). Without an owner decision they run only in rows labelled Verified from gate or Unverified exploratory. |

Owner decisions needed (strategy ones), each a yes/no with a default of no:
- D1: may the stand-in hire a merc in an Earned row, and by what rule (first affordable merc of the act, at what hero level)? Without a merc the Paladin earned runs may be handicapped; with one, the stand-in made a strategy choice. (U on whether the broke diagnosis involves the merc.)
- D2: may it buy consumables or gamble? Default no; potions and repairs are already automatic (ADR item 1).
- D3: may it choose farm routes or orders? Default no: "Zones follow the started quest" (ADR item 3), so the quest board already supplies the route.
- D4: may it keep, identify or sell vault items on its own judgement (not on a prompt)? Default no; the bot's own policy sheet and `loot.vaultAutoTrim` (default off, V `vaultapi.go:72`) are the automation, earned later per ADR item 5.

Comparability of the label: neutral taps do not change what the hero could do unassisted by a player who only says yes to the app's own prompts. They do change gold flow (a sell the bot would have otherwise left parked). So a run with `vault:sellprompt` taps is the same label with a different, declared stand-in, which Section 5 handles.

## 3. Tapper design (c)

### 3.1 Per-row config

Today the row carries `trigger.driver = board_taps` plus `tap_chunks`, `tap_try`, `tap_retry_min` (V `internal/scenario/scenario.go:335-340`, `cmd/d2scenario/run.go:980-993`), and the Resume cadence is a global env (V `tap.go:594-600`). Proposal: one optional block on the scenario row, parsed beside those fields, with strict unknown-key refusal like the rest of the row schema (U: confirm the decoder is strict):

```json
"tap": {
  "kinds": ["quest", "handin", "playcap", "vault_sellprompt"],
  "every_s": 30,
  "playcap_resume_s": 600,
  "reserve_gold": 0,
  "protect": ["equipped", "kit", "pinned"],
  "sell_max_per_tap": 20,
  "log": "tap"
}
```

- `kinds` is a closed enum list. `quest`, `handin`, `playcap`, `vault_sellprompt`, `vault_sellprompt_dismiss`, `merc_revive` are earned-neutral; `merc_hire`, `shop`, `route` are strategy kinds and the loader REFUSES them in a row with `pre.hero_profile` earned unless the row also sets `"owner_decision": "D1-2026-12-xx"` naming the decision (so a strategy tap cannot slip in unnoticed). A row with no `tap` block behaves exactly as today (quest taps from the existing driver fields), so every old row and golden stays byte-identical.
- Env override `D2SCEN_TAPS=<kind,kind>` for lab experiments, resolved like `D2SCEN_KNOBS` (V `run.go:901,1489`); an env-selected kind is written to the run record's setup line so the run is not mislabelled (see 3.3).
- Cadence is in virtual seconds at the lockstep clock, the same unit as `tapEveryVirtual` and `RunVirtual` (V `tap.go:162-193`); with the 99x clock a 30 s virtual tap period is about 0.3 wall seconds (U: the multiplier is the owner's 99x brief, not read in code). Each kind has its own period so a prompt is answered within one period of appearing; the glance poll is one request (`GET /api/glance`, V apiinv 1.2) not one per kind.

### 3.2 Loop

Generalise `tapper`: keep `Step` for quests, and add a `needs` pass that polls `/api/glance`, and for each `needs[]` row whose `kind` is enabled and whose `actions[]` carries the wanted label, posts the action's own `post` and `body` verbatim (the glance rows already name the write route and body, V apiinv 1.2 and `vaultkeep.go:262-269`). Taps are keyed by `needs[].id` plus the body hash, so one offer is answered once; a new id (a new offer) is answered again. This design lets a future need kind be added by name without new route code, as long as it has an Action.

### 3.3 Safety rules (enforced in the tapper, before posting)

1. Never sell what the kit or worn set needs. For `vault_sellprompt`, fetch `GET /api/vault/item/<id>` for each offered id (V `vaultapi.go:1040-1086`) and drop ids whose record says equipped, in the declared `pre.gear_tier` kit, pinned, or whose `sell` action is `{can:false}`; post the reduced id list, or dismiss if none are left. The server already limits the offer to "unpinned items below rare" (V `vaultkeep.go:263`), so this is a second guard.
2. Never spend below a reserve: `reserve_gold` is the purse plus stash that must remain after a tap; sells only add gold, so this guards the strategy kinds (hire, shop) and is checked from `GET /api/hero` `gold` and `stashGold` (V apiinv 1.2).
3. At most `sell_max_per_tap` ids per post (the answer body cap is 4096 bytes, about 150 ids, V `vaultapi.go:48`, apiinv 1.0).
4. Stop on 409 `order-state` or 402 `charter-needed` (V apiinv 1.0 reply codes): log, back off one period, never retry in a tight loop.
5. A tap never fires while `GET /api/pause` says paused (U route shape) and never while the hero is dead or in a loading screen (the board already reports state; U for the glance light).
6. Taps use only the token and the answer listener; no game memory path exists in the tapper (V `tap.go:19-23`, the type comment says so).

### 3.4 Ledger

One line per tap in the existing `<run>.taps.log` (V `run.go:974-978`) and in the result JSON `taps` list (V `tap.go:28-29` `Taps`, `TapsAt`): `tapN virtual=<s> kind=<k> class=<neutral|strategy> need=<id> route=<path> body_hash=<h> reply=HTTP <code> gold_before=<n>`. The run record's setup block gains `stand_in=<kinds>` and `stand_in_class=neutral|strategy`. The LABEL stays whatever `RunLabelOf` computes: Earned remains Earned for neutral taps (no change to `internal/scenario/runlabel.go`); a strategy tap in an Earned row is refused at load unless the owner decision is named (3.1). Report text per labels-and-claims.md should print "Earned (stand-in: quest, handin, playcap, vault_sellprompt)".

## 4. Tests (d)

All offline, no game, package `cmd/d2scenario`, `-p 1` on a small box (AGENTS.md).

1. Fake dashboard: an `httptest.Server` serving `GET /api/glance`, `GET /api/vault/item/<id>`, `GET /api/hero`, `GET /api/quests`, and recording every `POST` with headers (extending the fake used by `tap_test.go`, V file exists, content not read, U).
2. Cases, each a table row run against two class fixtures (the build-flexibility rule, AGENTS.md; Sorceress and Paladin heros differ only in the kit ids):
   - `vault:sellprompt` offered, no protected ids: one POST to `/api/vault/sell` with the same ids, `confirm:true`, `ack:true`; second poll with the same id: no second POST.
   - Offer includes a worn item and a pinned item: they are dropped from the body; all protected: `sellprompt {dismiss:true}` posted instead.
   - Kind not in `kinds`: no POST.
   - 409 `order-state`: one log line, no retry within the period.
   - `merc_hire` in an Earned row without `owner_decision`: row load error naming the kind.
   - No `tap` block: the existing quest tapper behaviour and its current golden logs unchanged (regression of `tap_test.go`).
   - Cadence: the fake virtual clock advances 1000 s; assert tap counts per kind from `every_s`, no wall-clock sleeps (docs/process/timing-tests.md rule).
3. Label test: a result with neutral taps and `writes after start: 0` still computes Earned (`RunLabelOf`, existing test file `internal/scenario/labelrows_test.go` pattern, V per run-labels.md section 5).
4. Proving Ground setup golden files only change if a row adopts the `tap` block (V AGENTS.md preflight note); the card keeps rows unchanged and adds the block to one new row.

## 5. Effort, cards, evidence effect (e)

Effort (U, estimate): earned-neutral set (`tap` block parse, needs pass, sellprompt kind, protect list, ledger fields, tests) 10 agent-hours; strategy kinds (merc hire, shop, route) another 8 hours but only after owner decisions D1 to D4 and a read of the merc and shop wiring; docs 1 hour.

Cards (hand-written; ids checked free across `ls ~/code/d2lod-wt/*/backlog/tasks`, grep for `task-50200` returned 0):
- TASK-50200 `standin`: this design. owns `docs/research/earned-run-player-standin-2026-12-10.md`. Acceptance: inventory of player-owned actions with routes and needs rows; policy classes with the owner-decision list; tapper config, safety, ledger, tests, effort; evidence effect. Result: design only, nothing verified live.
- Proposed follow-up `standin-tap` (id to be assigned): owns `cmd/d2scenario/tap.go`, new `cmd/d2scenario/tapneeds.go`, `cmd/d2scenario/tapneeds_test.go`, `internal/scenario/scenario.go` (the `tap` block; coordinator to confirm ownership, since the row schema is shared), `docs/probes/` run record. Acceptance: (1) `tap` block parsed with refusal of unknown keys and of strategy kinds in an Earned row without a named decision; (2) `vault_sellprompt` kind tests of Section 4 pass on two classes; (3) rows without the block unchanged (golden); (4) a lockstep run at the declared cadence logs one `taps.log` line per tap and `writes after start: 0`; (5) `tools/preflight-local.sh` clean.
- Proposed `standin-strategy` (blocked on owner decisions D1 to D4).

Effect on evidence labels:
- No label code changes; Earned rests on clean, scored equip, no premade items, `writes after start: 0` (V run-labels.md). Neutral taps change none of those.
- Past Earned runs ran with quest taps and Resume only. They are still valid Earned results but with a narrower stand-in: they never answered `vault:sellprompt`. If the diagnosis shows the clvl 18 stall depended on that prompt going unanswered, those runs measure "a player who ignores the sell prompt", not the median competent player of ADR item 7. They stay comparable with each other. They are NOT comparable with later runs that tap the prompt on gold flow, clvl pace and stall counts; report both under distinct `stand_in=` values and do not pool them in one confidence interval (labels-and-claims.md rule, S: Earned results are reported with confidence intervals, V run-labels.md section 4).
- Do not relabel history. Add the `stand_in` field to new runs only; absent means "quest, handin, playcap" by convention (U: confirm against the ledger writer before claiming).

## 6. Open questions

1. Does the clvl 18 stall involve unanswered `vault:sellprompt` or a missing merc? Needs the brokehero doc.
2. Is there any merc hire route or Order kind? None found in routes.tsv; read the merc wiring in `cmd/d2bot` first.
3. Does `GET /api/glance` carry `kind` and `actions` unchanged in lab runs (the tapper runs with `--watch` per V `run.go:970-972`)? Likely, not exercised here.
4. Where scripted taps (`D2SCEN_SCRIPTED_TAPS=1`, bot-side tapping on the stepping goroutine, V `run.go:980`) fit: the needs pass should mirror there or be refused in that mode.
