# Reveal overlay (card revealoverlay, TASK-1215)

> status: current (2026-11-29). Card 13 of `docs/design/vault-tabs-2026-11-28.md` (section 10, decision B4). Framework: `docs/unlock-ladder.md`. Tags: V verified by the offline test named, U unverified.

## What it is

Some unlock entries are presented as one CARD drawn over the dashboard's game picture (the video panel), not in the game. The bot keeps playing: the card has no pause, order or game call (V `TestRevealOverlayJS`: the script posts only `/api/reveals/ack`, never calls `focus()`; V `TestVaultRevealRoutes`: no reveal request reaches the bot's answer handler). The card stays until acknowledged; the acknowledgement is persisted per hero, so a dashboard opened later still shows an unread card (V `TestRevealAckPersisted`, reload of `unlocks-<profile>.json`).

## The vault reveal (first user of it)

| row | opens when | what it opens |
|---|---|---|
| `vaultshop` | seen `vault_nowhere` (the first drop with nowhere to go, card tabwire), or the first Andariel kill on any difficulty (`boss_kill`) | the tab shop (card 11 draws it) |
| `vaultaffinity` | same | the affinity editor (card 11) |
| `lootfilter` | same | `/api/lootfilter` (card filterscope; `Fun.BindLootFilter` reads `Allowed("lootfilter")`) |

Word of mouth (the overlay's `how`, shown on the card): "It unlocks the first time your vault has no room for a drop, or when you kill Andariel." The lead line follows the trigger that opened the rows ("No room. ..." or "Andariel is dead. ..."). Stub text; the animation of the item bouncing off the hero comes later in the empty `.reveal-anim` slot. Teaser `???` while locked. V `TestVaultRevealOpensTogether` (both triggers), `TestVaultRevealRoutes` (Paladin rig, the filter unlocks). The rows are inert until `loot.vaultTabs` emits the seen event; the Andariel kill opens them on any hero (U: whether that is wanted before the shop UI exists; the rows only reveal text and the filter route).

## Pieces

- `data/unlocks/ladder.json`: `reveal.overlay` names an entry of the new top-level `overlays` list (`id`, `title`, `lead` per trigger kind, `how`, `show`). `unlock.Parse` rejects an overlay without a title, a `how` that is not exactly one sentence, a `show` outside `/watch`, an overlay no entry names, an entry naming an unknown overlay, and a trigger kind of a member entry without a lead.
- `internal/unlock/reveal.go`: `Engine.Overlays()` (each overlay with an open entry: lead, how, the entries' titles and texts, `acked`), `Engine.Ack(id)` (marks every open entry of it; `ErrUnknownOverlay`, `ErrNotOpen`). The file gains `acked` and each opened record `via` (the trigger kind), both additive at version 1. An entry opened by a migration (`Adopt`) counts as acknowledged.
- `internal/watch/revealapi.go`: `GET /api/reveals` (viewer) `{schema: watch.reveals/1, pending[], seen[]}`; `POST /api/reveals/ack {id}` (answer listener, same gate as `/api/unlocks/buy`): 200 `{ok, id, marked}`, 404 unknown, 409 nothing open.
- `internal/watch/web/panels/video/reveal.js`: polls every 15 s (60 s while the route is absent), draws the first pending card as a layer of the picture (`role=region`, `aria-live=polite`, below the page's sheets and toasts), buttons "Show me" (ack, then the vault page with `?shop=1`) and "Later" (ack). The `[?]` control in the video toolbar shows every card again afterwards: the explanation stays findable, and the rows stay in the unlocks list (`Unlocks.View`).

## The animation (card revealanim)

`internal/watch/web/panels/video/reveal-anim.js` plays before the card of an overlay with `anim: true`, and `reveal.js` drives it; the contract is `docs/contracts/vault-tabs.md` (requirement "The reveal animation and the miss payload"). Wireframe: https://claude.ai/artifact/D1dQaUmguirRfQnuFzExdS (approved 2026-11-29). Timeline in `T`/`TR`/`OUT` of the module; `introState` and `outState` are pure functions of the elapsed time, so the tests (`internal/watch/testdata/reveal_anim.mjs`, node, fake clock) step them without sleeping. The layer is fixed on the page, above the toolbar, `pointer-events: none` (only its Skip button takes input), below the sheets and toasts.

- Data: `ladder.json` `overlays[].anim` and `.target` (selector of the control Show me flies to); every row has its own overlay (`reveal.overlay`) and may name a grouped one (`reveal.overlay_group`); the top-level `group_reveals` (default false, shipped false) picks the grouped mode. `unlock.Ladder.Regroup(bool)` switches both ways (tests).
- Miss payload: `unlock.Miss` rides on the seen event (`Event.Miss`, stored in `Opened.Miss`, shown as `miss` on `OverlayView`); `loot.VaultWiring.SeenMiss` sends it from `tabNowhere`, `cmd/d2bot/tabwire.go` connects it to `Unlocks.SeenMiss`.
- Show me: after the flight the controls marked `data-reveal-target="<entry id>"` on THIS page are outlined; none there (the dashboard), the vault page opens as before. U: no page control carries that attribute yet, so Show me opens the vault page.
- U: the projection of the ground spot to the picture (16 by 8 pixels per subtile of an 800 by 600 view, hero at the centre) is a guess from the 160 by 80 floor tile; a wrong guess only moves where the lift-off starts. Live check: pick a drop with nowhere to go and watch the item start near where it lay.
- Pictures: `tools/uishots/revealshots.sh` (stages freeze, hang, card, fly at 1200 and 390 px; the page `/__reveal` of the fixture viewer).

## Rollback

Code and data only. An older build ignores `acked` and `via` on read and drops them on its next save, so after a rollback and a roll forward an already read card can show once more; nothing else changes.

## Not done

- The card is drawn only where the video panel is (no game picture configured: the panel hides and the card waits). U: whether another panel should host it then.
- The shop and affinity UI (card 11) and the `?shop=1` handling of the vault page.
- Headless picture: one run of headless Chrome on the worker host against a stub page with the real panel CSS and `reveal.js` (800 px and 360 px wide); not part of `tools/uishots.sh` yet (that file belongs to the UI regression cards).
