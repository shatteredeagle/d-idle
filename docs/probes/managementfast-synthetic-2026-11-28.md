# ui.managementFast synthetic proof (2026-11-28)

> status: current. Ledger row `ui.managementFast`; user policy 2026-11-28: synthetic proof replaces a human click. Target: sandbox container pal19 (played clone of the canary Paladin, `ui.managementFast=1`, item verbs advertised). Tags: V = observed in this run, U = not observed.
> Setup writes: none. Everything went through the viewer API (answer listener, bearer token from the clone's own data dir, never printed) and a headless Chrome (CDP, cookie auth, origin the clone allows). Not a measured run; the character is a throwaway clone.

## Results

| Action | Via | Result | Evidence |
|---|---|---|---|
| Unequip head (Cap) | API and real button ("Take off") | PASS | answer `how:fast`, `state:done`; worn slot empty, Cap in pack (state read before and after); button run: `recent[0]=unequip:done:fast` within the 2.5 s wait |
| Equip (Cap from pack) | API and real button ("Equip") | PASS | `how:fast`, Cap worn again, pack empty, queue empty |
| Drop (Antidote Potion) | API, `confirm` needed | PASS | without `confirm`: `code:confirm`; with it `how:fast`, `done`, item gone from the pack (counts 2 to 1) |
| Identify | API | PASS (refusal only) | clone has no unidentified item: `code:identified` "it is identified already" (clean refusal); identify itself U |
| Stash / take / gold, hero in the field | API and real button ("Move to stash") | PASS (fallback) | `how:queue`, `wait:town`, reason "waits until the hero is in town"; lane flags `stash/take/gold:false`; the page lists it in Item actions |
| Stash / take / gold, hero in town | API | PARTIAL | the lane did not run it: `how:queue`, `wait:safe` (hero not at the chest, `far` falls to the queue). The queued orders then completed within about 7 s with `how=verb` (stash, take, deposit 200, deposit 100 all `done`). Fast lane for these three: U |
| Recall now | API `POST /api/recall` | PASS | hero in the field: state `waiting` then `arrived` within 5 s, `in_town` true, goal resumed (state back to idle); queued town work ran on arrival; twice, plus once more as a lane-open trigger. Hero was already in town on the first call (state still `waiting` then `arrived`, no walk) |
| Recall button on the Vault sheet | real button | NOT RUN (U) | the sheet's "Equip..." menu did not open reliably under scripted clicks, and the Claude-in-Chrome extension was not connected, so the sheet path was not completed. The button and its status line are covered offline only (`internal/bot/recall_test.go`) |
| Fallback reason on the page | API and DOM | PASS for two cases | `instant.why` names "the backend does not offer the item verbs" and "an action is running"; field stash named "waits until the hero is in town". Measured-run and lane-refused cases not induced (U) |

Offline: `go test -p 1 -count=1 ./internal/watch ./cmd/d2bot ./internal/invdesk` all ok; `go test -p 1 ./internal/bot -run RecallNow` ok. The scenarios `manage.equip-immediate`, `manage.identify-immediate`, `manage.recall-now` and `vault.equip-*` were NOT run: they are `pending` (runner cannot substitute item ids or seed a vault record, management-fast-path.md section 3) (U).

## Bugs and findings (not fixed)

1. Capability read flaps. `instant` went to `enabled:true, equip:false, why:"the backend does not offer the item verbs"` for about 40 s after a town visit, then back to true with no change. `internal/invdesk/instant.go` (about line 366) treats an empty `caps` as "no verbs" and the cached value is used until the next refresh. Effect: right after a recall, the lane refuses and requests fall to the queue (they still completed, `how=verb`). Suggest: do not cache an empty read; keep the last non-empty set for one more refresh, and say "reading what the backend offers". (V)
2. Stash/take/gold never took the lane in town: `wait:safe` queue every time (2 tries, hero away from the chest). The doc says "lane in town at the chest"; the lane is only open while the hero stands there, which is seconds. Not a safety issue; the queue answer arrives in about 7 s. (V)
3. Page needs an allowed origin: the POST goes to the answer listener, which allows only the configured origins; opened as localhost the buttons show "Failed to fetch" (expected CORS, not a bug; note for testers). (V)

## Verdict

Equip, unequip and drop answer through the lane in a few seconds and fall back with a named reason; recall works. Not shown: identify with an unidentified item, lane use for stash/take/gold, the Vault "Do it now" button, the scenarios, the Sorceress, the RED knob-0 comparison, a determinism pair. Verdict: NOT enough to delete the knob. Enough to keep it on in the canary; graduate after fixing finding 1 and one live pass of identify and the Vault recall button.
