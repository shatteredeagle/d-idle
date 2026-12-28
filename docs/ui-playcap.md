# UI: the play-time cap card (card uiplaycap, TASK-75999)

Where: the Live page, under the Pause bar (`ui/lib/panels/live.dart`, parameter `playcap`). Files: `ui/lib/state/playcap_model.dart`,
`ui/lib/panels/playcap_card.dart`.

- Read: GET /api/playcap `{schema, enabled, minutes, remainingSec, parked, parkedSince?}` (V: internal/watch/playcapapi.go, internal/playcap/playcap.go View). Polled every 30 s. 503 `off`, 404 or `enabled:false` draw nothing.
- States: running (`No player action for E of CAP, R left`, E = minutes*60 - remainingSec), soon (remaining <= 10 min, the bot's own `playCapSoonSec`, S: cmd/d2bot/playcapwire.go), parked (since `parkedSince`, why = the cap was reached, hint, Resume button).
- The cap length is only ever read from `minutes` (ADR 0041: A/B of 60 min against 8-12 h) and written with `PlayCapView.span` ("1 h", "10 h", "8 h 30 min").
- Hint: the `sub` of the glance needs row `playcap:parked` (cmd/d2bot/playcapwire.go); a generic line when absent.
- Resume: POST /api/playcap/resume `{}` through `ActionApi.send` (answer listener). A reply that carries `enabled` updates the card, then the card re-reads. Refusals use `ActionReply.line`.
- Wiring (hot file `ui/lib/app.dart`, not touched here): the integrator adds `playcap: PlayCapModel(() => api.getJson('/api/playcap'), liveApi)` next to `pause:` (line ~97), `playcap?.run()` / `playcap?.dispose()` next to the pause calls, and `playcap: sv.playcap` at the `LivePanel(` call (~393). Until then the card is not shown.
- API gaps (api lane): no shape golden for /api/playcap; docs/watch-api.md does not list the route; the resume reply body is not specified (the UI tolerates any `ok` reply).
- Tests: `test/playcap_test.dart` (60 min and 10 h caps, fixtures in `test/fixtures/playcap/`), goldens `test/playcap_golden_test.dart` (Linux only; macOS goldens need the lab Mac, not run).

- Away card (card capresume, TASK-76008): `AwayPanel(playcap:, hint:)` draws `PlayCapCard(parkedOnly: true)` above the digest, even when the digest is empty; app.dart passes `sv.playcap` and the `playcap:parked` Sub. Test: `test/away_playcap_test.dart` (30 min and 10 h), Linux golden `away_playcap_parked.png` (Mac goldens not run).
